package handler_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/handler"
)

func TestJoinURI(t *testing.T) {
	tests := []struct {
		input    []string
		expected string
	}{
		{input: []string{"tasks", "123"}, expected: "tasks/123"},
		{input: []string{"tasks", "123", "456"}, expected: "tasks/123/456"},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("TC%02d", i), func(t *testing.T) {
			require.Equal(t, tc.expected, handler.JoinURI(tc.input...))
		})
	}
}
