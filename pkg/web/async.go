package web

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg/enum"
	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rs/zerolog/log"
)

func (s *Server) StartTaskManager() {
	if s.tasksWg != nil {
		return
	}

	// Start a goroutine to periodically sync model results
	// TODO: We will likely want a full-featured task manager for managing async tasks
	// such as sending emails.
	s.stopTasks = make(chan struct{})
	s.tasksWg = &sync.WaitGroup{}
	s.tasksWg.Add(1)

	go func() {
		defer s.tasksWg.Done()

		ticker := time.NewTicker(s.conf.Tasks.TaskInterval)
		for {
			select {
			case <-ticker.C:
				if err := s.syncModelResults(); err != nil {
					log.Error().Err(err).Msg("failed to sync model results")
				}
			case <-s.stopTasks:
				log.Info().Msg("task manager shutting down")

				// Clean up async results before shutdown
				if err := s.syncModelResults(); err != nil {
					log.Error().Err(err).Msg("failed to sync model results on shutdown")
				}
				return
			}
		}
	}()
}

func (s *Server) StopTaskManager() {
	if s.stopTasks != nil && s.tasksWg != nil {
		s.stopTasks <- struct{}{}
		s.tasksWg.Wait()
		s.tasksWg = nil
		s.stopTasks = nil
	}
}

func (s *Server) ResetTaskManager() {
	if s.conf.Mode == gin.TestMode {
		if s.tasksWg == nil {
			s.StartTaskManager()
		}
	} else {
		log.Fatal().Msg("cannot reset task manager in non-test mode")
	}
}

// This method iterates over model results in the database and checks on the status of
// async tasks, updating results in the database accordingly.
func (s *Server) syncModelResults() (err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var results []*models.ModelResult
	if results, err = s.store.ListRunningModelResults(ctx); err != nil {
		return err
	}

	for _, mr := range results {
		// Attempt to get the task result
		if res, err := s.tasks.GetResult(mr.AsyncTaskID); err != nil {
			log.Error().Err(err).Str("task_id", mr.AsyncTaskID).Msg("failed to get async task result")
			mr.Status = enum.TaskStatusFailed
		} else if res == nil {
			continue
		} else if v, ok := res.(string); !ok {
			mr.Status = enum.TaskStatusFailed
		} else {
			mr.Status = enum.TaskStatusCompleted
			mr.Output = sql.NullString{
				String: v,
				Valid:  true,
			}
		}

		// Update the model result in the database
		if err = s.store.UpdateModelResult(ctx, mr); err != nil {
			if !errors.Is(err, dberr.ErrNotFound) {
				log.Error().Err(err).Str("model_result_id", mr.ID.String()).Msg("failed to update model result")
			}
		}
	}

	return nil
}
