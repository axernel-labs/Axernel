package compute

import (
	"context"
	"io"
)

type CommandExecutor interface {
	Execute(ctx context.Context, reference InstanceReference, command Command) (CommandResult, error)
}

type Command struct {
	Args             []string
	WorkingDirectory string
	Environment      map[string]string
	Stdin            io.Reader
	Stdout           io.Writer
	Stderr           io.Writer
}

type CommandResult struct {
	ExitCode int
}
