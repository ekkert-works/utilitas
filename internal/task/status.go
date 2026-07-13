package task

// Status classifies how a project's task ended. It is a property of the result,
// separate from how any adapter chooses to display it.
type Status int

const (
	// StatusOK is a task that ran and exited zero. It is the zero value, so a
	// plain successful result classifies as OK.
	StatusOK Status = iota
	// StatusCached is a result replayed from the cache rather than run.
	StatusCached
	// StatusNoTask is a project that does not define the requested task, so there
	// was nothing to run. It is not a failure.
	StatusNoTask
	// StatusSkipped is a project that did not run because a dependency failed.
	StatusSkipped
	// StatusError is a task whose command could not be executed at all.
	StatusError
	// StatusFailed is a task that ran and exited non-zero.
	StatusFailed
)

// Succeeded reports whether this status counts as the task passing: it ran and
// exited zero, was replayed from the cache, or the project had no such task.
func (s Status) Succeeded() bool {
	switch s {
	case StatusOK, StatusCached, StatusNoTask:
		return true
	default:
		return false
	}
}

// Succeeded reports whether a project's task passed.
func (r ProjectResult) Succeeded() bool {
	return r.Status().Succeeded()
}

// Status classifies the outcome of a project's task.
func (r ProjectResult) Status() Status {
	switch {
	case r.NoTask:
		return StatusNoTask
	case r.Skipped:
		return StatusSkipped
	case r.Err != nil:
		return StatusError
	case r.Cached:
		return StatusCached
	case r.Result.ExitCode != 0:
		return StatusFailed
	default:
		return StatusOK
	}
}
