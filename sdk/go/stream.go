package sdk

import (
	"encoding/json"
	"fmt"
	"io"
	"iter"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/pkg/sse"
	gosse "github.com/tmaxmax/go-sse"
)

const maxStreamEventBytes = 2 << 20

type StreamRecord[T any] struct {
	Cursor string
	Value  T
}

type Stream[T any] struct {
	body io.ReadCloser
}

func (s *Stream[T]) Close() error {
	return s.body.Close()
}

func (s *Stream[T]) Events() iter.Seq2[StreamRecord[T], error] {
	return func(yield func(StreamRecord[T], error) bool) {
		var zero StreamRecord[T]
		for frame, err := range gosse.Read(s.body, &gosse.ReadConfig{MaxEventSize: maxStreamEventBytes}) {
			if err != nil {
				yield(zero, err)
				return
			}
			switch frame.Type {
			case sse.EndEvent:
				return
			case sse.ErrorEvent:
				yield(zero, decodeStreamError(frame.Data))
				return
			}

			var event T
			if err := json.Unmarshal([]byte(frame.Data), &event); err != nil {
				yield(zero, fmt.Errorf("decode %s event: %w", frame.Type, err))
				return
			}
			if !yield(StreamRecord[T]{Cursor: frame.LastEventID, Value: event}, nil) {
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
