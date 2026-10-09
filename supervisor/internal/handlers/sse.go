package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

const (
	streamEnd          = "stream.end"
	streamError        = "stream.error"
	streamWriteTimeout = 30 * time.Second
)

type sseWriter struct {
	response   http.ResponseWriter
	controller *http.ResponseController
}

func openSSE(w http.ResponseWriter) (*sseWriter, error) {
	writer := &sseWriter{response: w, controller: http.NewResponseController(w)}
	if err := writer.controller.SetWriteDeadline(time.Now().Add(streamWriteTimeout)); err != nil {
		return nil, err
	}
	defer writer.controller.SetWriteDeadline(time.Time{})
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	return writer, writer.controller.Flush()
}

func (w *sseWriter) write(cursor int64, event string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := w.controller.SetWriteDeadline(time.Now().Add(streamWriteTimeout)); err != nil {
		return err
	}
	defer w.controller.SetWriteDeadline(time.Time{})
	var frame string
	if cursor > 0 {
		frame = fmt.Sprintf("id: %d\n", cursor)
	}
	frame += fmt.Sprintf("event: %s\ndata: %s\n\n", event, data)
	if _, err := fmt.Fprint(w.response, frame); err != nil {
		return err
	}
	return w.controller.Flush()
}

func streamCursor(r *http.Request) (int64, error) {
	value := r.Header.Get("Last-Event-ID")
	if value == "" {
		value = r.URL.Query().Get("after")
	}
	if value == "" {
		return 0, nil
	}
	cursor, err := strconv.ParseInt(value, 10, 64)
	if err != nil || cursor < 0 {
		return 0, fmt.Errorf("stream cursor must be a nonnegative integer")
	}
	return cursor, nil
}
