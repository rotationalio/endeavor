package web

import (
	"context"
	"time"

	"github.com/gocelery/gocelery"
	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
)

// This method iterates over model results in the database and checks on the status of
// async tasks, updating results in the database accordingly.
func (s *Server) syncModelResults() (err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var results []*models.ModelResult
	if results, err = s.store.ListRunningModelResults(ctx); err != nil {
		return err
	}

	for _, modelResult := range results {
		// Check the status of the task
		result := &gocelery.AsyncResult{
			TaskID: modelResult.AsyncTaskID,
		}

		var status *gocelery.AsyncResult
		if status, err = s.tasks.(result.AsyncTaskID); err != nil {
			result.Status = enum.TaskStatusFailed
			continue
		}
	}

	return nil
}
