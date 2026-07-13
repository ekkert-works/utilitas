package task_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ekkert/utilitas/internal/task"
)

func TestProjectResultStatus(t *testing.T) {
	cases := []struct {
		name   string
		result task.ProjectResult
		want   task.Status
	}{
		{"no task defined", task.ProjectResult{NoTask: true}, task.StatusNoTask},
		{"dependency failed so skipped", task.ProjectResult{Skipped: true}, task.StatusSkipped},
		{"command could not run", task.ProjectResult{Err: errors.New("boom")}, task.StatusError},
		{"replayed from cache", task.ProjectResult{Cached: true}, task.StatusCached},
		{"ran and exited non-zero", task.ProjectResult{Result: task.Result{ExitCode: 1}}, task.StatusFailed},
		{"ran and passed", task.ProjectResult{Result: task.Result{ExitCode: 0}}, task.StatusOK},
	}
	for _, c := range cases {
		assert.Equalf(t, c.want, c.result.Status(), "status of a %s result", c.name)
	}
}
