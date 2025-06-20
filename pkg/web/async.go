package web

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/tasks"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/ulid"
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

	var runs []*models.Run
	if runs, err = s.store.ListActiveRuns(ctx); err != nil {
		return err
	}

	for _, r := range runs {
		// Get model results for the run
		var page *models.ModelResultPage
		if page, err = s.store.ListModelResults(ctx, r.ID, ulid.Null, nil); err != nil {
			log.Error().Err(err).Str("run_id", r.ID.String()).Msg("failed to list model results for run")
			continue
		}

		// Keep track of updated results
		numModified := 0
		numActive := 0
		numCompleted := 0
		numFailed := 0
		for _, mr := range page.ModelResults {
			// Attempt to get the task result
			// TODO: Expire long running tasks
			if mr.Status == enum.TaskStatusRunning {
				if res, err := s.tasks.GetResult(mr.AsyncTaskID); err != nil {
					if err == tasks.ErrTaskFailed {
						mr.Status = enum.TaskStatusFailed
						numModified++
					} else {
						log.Error().Err(err).Str("task_id", mr.AsyncTaskID).Msg("failed to get async task result")
					}
				} else if res != nil {
					if v, ok := res.(string); !ok {
						log.Error().Str("task_id", mr.AsyncTaskID).Msg("could not parse async task result")
						mr.Status = enum.TaskStatusFailed
					} else {
						mr.Status = enum.TaskStatusCompleted
						mr.Output = sql.NullString{
							String: v,
							Valid:  true,
						}
					}
					numModified++
				}
			}

			switch mr.Status {
			case enum.TaskStatusCompleted:
				numCompleted++
			case enum.TaskStatusFailed:
				numFailed++
			case enum.TaskStatusRunning:
				numActive++
			}
		}

		// Update run status
		if numActive == 0 {
			r.Status = enum.TaskStatusCompleted
		}

		// Update the run and model results in the database
		if numModified > 0 {
			r.SetResults(page.ModelResults)
			if err = s.store.UpdateRun(ctx, r); err != nil {
				log.Error().Err(err).Str("run_id", r.ID.String()).Msg("failed to update model results")
				continue
			}
		}
	}

	return nil
}
