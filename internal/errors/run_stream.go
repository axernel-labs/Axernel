package errors

const (
	CodeStreamNotReady    Code = "stream_not_ready"
	CodeStreamSourceLost  Code = "stream_source_lost"
	CodeStreamUnavailable Code = "stream_unavailable"
)

func StreamNotReady() *Error {
	return &Error{
		Code:    CodeStreamNotReady,
		Message: "Run stream is not ready. Retry later.",
	}
}

func StreamSourceLost() *Error {
	return &Error{
		Code:    CodeStreamSourceLost,
		Message: "The compute instance associated with this stream is no longer available.",
	}
}

func StreamUnavailable(cause error) *Error {
	return &Error{
		Code:    CodeStreamUnavailable,
		Message: "Run stream is temporarily unavailable. Retry later.",
		Cause:   cause,
	}
}
