//go:build integration

package integration

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
)

type submittedResult struct {
	Kind  string `json:"kind"`
	Value struct {
		Title string `json:"title"`
	} `json:"value"`
}

type submissionServer struct {
	URL    string
	server *http.Server
	mu     sync.Mutex
	last   *submittedResult
	tries  int
}

func titleSchema() map[string]any {
	return map[string]any{
		"type": "object", "properties": map[string]any{"title": map[string]string{"type": "string"}},
		"required": []string{"title"}, "additionalProperties": false,
	}
}

func startSupervisor(runID, expectedTitle string) (*submissionServer, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	supervisor := &submissionServer{URL: "http://" + listener.Addr().String()}
	path := "/internal/v1/runs/" + runID + "/submissions"
	supervisor.server = &http.Server{Handler: http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != path {
			http.NotFound(response, request)
			return
		}
		response.Header().Set("Content-Type", "application/json")
		switch request.Method {
		case http.MethodGet:
			_ = json.NewEncoder(response).Encode(map[string]any{
				"submissions": []any{}, "maxAttempts": 20,
				"outputSchema": titleSchema(),
			})
		case http.MethodPost:
			defer request.Body.Close()
			var submission submittedResult
			if err := json.NewDecoder(io.LimitReader(request.Body, 1<<20)).Decode(&submission); err != nil {
				http.Error(response, "invalid submission JSON", http.StatusBadRequest)
				return
			}
			supervisor.mu.Lock()
			defer supervisor.mu.Unlock()
			supervisor.tries++
			accepted := submission.Kind == "result" && submission.Value.Title == expectedTitle
			if accepted {
				supervisor.last = &submission
			}
			errors := []string{}
			if !accepted {
				errors = append(errors, "Submit the exact issue title as result.value.title")
			}
			_ = json.NewEncoder(response).Encode(map[string]any{
				"accepted": accepted, "attempt": supervisor.tries, "errors": errors,
			})
		default:
			response.Header().Set("Allow", "GET, POST")
			http.Error(response, "method not allowed", http.StatusMethodNotAllowed)
		}
	})}
	go func() { _ = supervisor.server.Serve(listener) }()
	return supervisor, nil
}

func (server *submissionServer) Submission() *submittedResult {
	server.mu.Lock()
	defer server.mu.Unlock()
	if server.last == nil {
		return nil
	}
	copy := *server.last
	return &copy
}

func (server *submissionServer) Close() error {
	if err := server.server.Close(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("close submission server: %w", err)
	}
	return nil
}
