package errors

import (
	"fmt"
	"time"
)

const (
	RunFailureSupervisorProtocol       = "supervisor_protocol_failed"
	RunFailureProviderLifetimeExceeded = "provider_lifetime_exceeded"
)

type TerminalRunError struct {
	Code    string
	Message string
	Cause   error
}

func (e *TerminalRunError) Error() string {
	return e.Message
}

func (e *TerminalRunError) Unwrap() error {
	return e.Cause
}

func SupervisorProtocolFailure(message string) *TerminalRunError {
	return &TerminalRunError{
		Code:    RunFailureSupervisorProtocol,
		Message: message,
	}
}

func ProviderLifetimeExceeded(
	timeoutMinutes int32,
	preparationAllowance time.Duration,
	maxLifetimeMinutes int32,
) *TerminalRunError {
	return &TerminalRunError{
		Code: RunFailureProviderLifetimeExceeded,
		Message: fmt.Sprintf(
			"Run timeout of %d minutes plus %s preparation allowance exceeds provider maximum lifetime of %d minutes.",
			timeoutMinutes, preparationAllowance, maxLifetimeMinutes,
		),
	}
}
