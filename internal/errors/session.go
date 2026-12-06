package errors

import "fmt"

const (
	CodeSessionClosed           Code = "session_closed"
	CodeSessionHasUnfinishedRun Code = "session_has_unfinished_run"
)

func SessionClosed(sessionID string) *Error {
	return &Error{
		Code:    CodeSessionClosed,
		Message: fmt.Sprintf("Session %q is closed.", sessionID),
	}
}

func SessionHasUnfinishedRun(sessionID string) *Error {
	return &Error{
		Code: CodeSessionHasUnfinishedRun,
		Message: fmt.Sprintf(
			"Session %q has an unfinished run. Cancel it or wait for it to finish, then close the session.",
			sessionID,
		),
	}
}
