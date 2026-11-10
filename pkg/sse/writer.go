package sse

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	gosse "github.com/tmaxmax/go-sse"
)

const (
	EndEvent     = "stream.end"
	ErrorEvent   = "stream.error"
	writeTimeout = 30 * time.Second
)

type Writer struct {
	response   http.ResponseWriter
	controller *http.ResponseController
}

func Open(w http.ResponseWriter) (writer *Writer, err error) {
	writer = &Writer{response: w, controller: http.NewResponseController(w)}
	if err := writer.controller.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return nil, err
	}

	defer func() {
		err = errors.Join(err, writer.controller.SetWriteDeadline(time.Time{}))
	}()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	return writer, writer.controller.Flush()
}

func (w *Writer) Write(cursor, eventType string, value any) (err error) {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	message := gosse.Message{}
	if cursor != "" {
		message.ID, err = gosse.NewID(cursor)
		if err != nil {
			return err
		}
	}
	message.Type, err = gosse.NewType(eventType)
	if err != nil {
		return err
	}
	message.AppendData(string(data))

	if err := w.controller.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, w.controller.SetWriteDeadline(time.Time{}))
	}()

	if _, err := message.WriteTo(w.response); err != nil {
		return err
	}
	return w.controller.Flush()
}
