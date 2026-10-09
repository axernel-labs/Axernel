package sdk

import (
	"encoding/json"
	"fmt"
	"io"
	"iter"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/tmaxmax/go-sse"
)

const maxStreamEventBytes = 2 << 20

// Stream reads generated OpenAPI records from one SSE connection.
// Call Close when finished, including after breaking out of Events early.
type Stream[T any] struct {
	body io.ReadCloser
}

func newStream[T any](body io.ReadCloser) *Stream[T] {
	return &Stream[T]{body: body}
}

func (s *Stream[T]) Close() error {
	return s.body.Close()
}

// Events consumes the stream once. stream.end ends iteration successfully;
// transport, decoding, and stream.error failures are yielded before stopping.
func (s *Stream[T]) Events() iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		for frame, err := range sse.Read(s.body, &sse.ReadConfig{MaxEventSize: maxStreamEventBytes}) {
			if err != nil {
				yield(zero, err)
				return
			}
			switch frame.Type {
			case "stream.end":
				return
			case "stream.error":
				yield(zero, decodeStreamError(frame.Data))
				return
			}
			var event T
			if err := json.Unmarshal([]byte(frame.Data), &event); err != nil {
				yield(zero, fmt.Errorf("decode %s event: %w", frame.Type, err))
				return
			}
			if !yield(event, nil) {
				return
			}
		}
		yield(zero, io.ErrUnexpectedEOF)
	}
}

func decodeStreamError(data string) error {
	var failure api.APIError
	if err := json.Unmarshal([]byte(data), &failure); err != nil {
		return fmt.Errorf("decode stream.error: %w", err)
	}
	return &Error{Response: failure}
}
