package task

// Result is the outcome of running a task command.
type Result struct {
	ExitCode int
	Output   string
}

// Runner runs a command in a working directory and reports its result. It is an
// outbound port: the domain depends on it, an adapter implements it. A command
// that runs and exits non-zero is a Result with a non-zero ExitCode, not an
// error; an error means the command could not be executed at all.
type Runner interface {
	Run(workdir, command string) (Result, error)
}
