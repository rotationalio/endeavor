package api_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Uses the associated Agent name when constructing the API representation.
func TestNewTaskUsesAgentAssociation(t *testing.T) {
	task := &models.Task{
		Agent: &models.Agent{Name: "Test Agent"},
	}
	out := NewTask(task)
	require.Equal(t, "Test Agent", out.Agent)
}

func TestTaskValidate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		tests := []struct {
			name   string
			msg    string
			task   *Task
			method string
		}{
			{
				name: "SimpleCreate",
				msg:  "create task with only name and description",
				task: &Task{
					Name:        "Test Task",
					Description: "Test Description",
				},
				method: http.MethodPost,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				err := tc.task.Validate(tc.method)
				require.NoError(t, err, tc.msg)
			})
		}
	})

	t.Run("Invalid", func(t *testing.T) {
		tests := []struct {
			name   string
			msg    string
			task   *Task
			method string
			fields []string
		}{
			{
				name:   "CreateMissingRequiredFields",
				msg:    "create requires name and description",
				task:   &Task{},
				method: http.MethodPost,
				fields: []string{"name", "description"},
			},
			{
				name: "UpdateRejectsDTOReadOnlyFields",
				msg:  "update rejects id/created/modified from body",
				task: &Task{
					DTO:         DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
					Name:        "Task",
					Description: "Description",
				},
				method: http.MethodPut,
				fields: []string{"id", "created", "modified"},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				errtest.RequireValidationFields(t, tc.task.Validate(tc.method), tc.fields...)
			})
		}
	})
}
