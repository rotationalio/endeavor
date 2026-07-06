package api_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/api/v2"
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
			err    error
		}{}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				err := tc.task.Validate(tc.create)
				require.Error(t, err, tc.msg)
				require.ErrorIs(t, tc.err, err)
			})
		}
	})
}
