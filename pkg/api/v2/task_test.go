package api_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/ulid"
)

func TestTaskValidate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		tests := []struct {
			name   string
			msg    string
			task   *Task
			create bool
		}{
			{
				name: "SimpleCreate",
				msg:  "create task with only name and description",
				task: &Task{
					Name:        "Test Task",
					Description: "Test Description",
				},
				create: true,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				err := tc.task.Validate(tc.create)
				require.NoError(t, err, tc.msg)
			})
		}
	})

	t.Run("Invalid", func(t *testing.T) {
		tests := []struct {
			name   string
			msg    string
			task   *Task
			create bool
			fields []string
		}{
			{
				name:   "CreateMissingRequiredFields",
				msg:    "create requires name and description",
				task:   &Task{},
				create: true,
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
				create: false,
				fields: []string{"id", "created", "modified"},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				errtest.RequireValidationFields(t, tc.task.Validate(tc.create), tc.fields...)
			})
		}
	})
}
