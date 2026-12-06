//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const repositoryQuestion = "Which repository should I summarize?"
const repositoryAnswer = "https://github.com/Stackdome/Stackdome"
const continuedSummary = "Stackdome is an application delivery platform."

var _ = Describe("saved conversation", func() {
	It("resumes a needs-input session in a new runner process", func(ctx SpecContext) {
		runtimeBinary := requiredExecutable("AXERNEL_AGENT_RUNTIME")
		repoRoot, err := filepath.Abs("../../..")
		Expect(err).NotTo(HaveOccurred())
		stateDir, err := os.MkdirTemp("", "axernel-strands-resume-")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, stateDir)
		evidenceDir := filepath.Join(repoRoot, "runners/strands/integration/out", fmt.Sprintf("resume-%d", time.Now().UnixNano()))
		Expect(os.MkdirAll(evidenceDir, 0o700)).To(Succeed())
		fmt.Printf("Evidence: %s\n", evidenceDir)

		fixture, err := startConversationFixture()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(fixture.Close)
		runnerBinary, err := buildRunner(ctx, repoRoot, stateDir)
		Expect(err).NotTo(HaveOccurred())
		credentials := runnerCredentials{ModelKey: "scripted-model-key"}

		askRunID := "ask-repository"
		askRequest := conversationRequest(askRunID, stateDir, runtimeBinary, fixture.URL)
		askRequest["input"] = map[string]any{"data": map[string]string{
			"task": "Summarize the repository in one sentence.",
		}}
		ask := runConversationTurn(ctx, runnerBinary, stateDir, evidenceDir, "ask", credentials, askRequest)
		Expect(ask.ExitCode).To(Equal(0), ask.Stderr)
		Expect(ask.Status).To(Equal("needs_input"))
		Expect(ask.SessionMode).To(Equal("fresh"))
		Expect(ask.SessionID).NotTo(BeEmpty())
		Expect(fixture.Submission(askRunID)).To(MatchJSON(fmt.Sprintf(
			`{"kind":"needs_input","questions":[{"id":"repository","prompt":%q}]}`, repositoryQuestion,
		)))
		Expect(writeRawJSON(filepath.Join(evidenceDir, "ask", "submission.json"), fixture.Submission(askRunID))).To(Succeed())
		// Resume must use state saved by the first process, not an in-memory fixture.
		_, err = os.Stat(filepath.Join(stateDir, "sessions", ask.SessionID, "manifest.json"))
		Expect(err).NotTo(HaveOccurred())

		replyRunID := "reply-repository"
		replyRequest := conversationRequest(replyRunID, stateDir, runtimeBinary, fixture.URL)
		replyRequest["sessionId"] = ask.SessionID
		replyRequest["input"] = map[string]any{"reply": map[string]any{
			"toRunId": askRunID,
			"answers": []any{map[string]string{"questionId": "repository", "value": repositoryAnswer}},
		}}
		reply := runConversationTurn(ctx, runnerBinary, stateDir, evidenceDir, "reply", credentials, replyRequest)
		Expect(reply.ExitCode).To(Equal(0), reply.Stderr)
		Expect(reply.Status).To(Equal("completed"))
		Expect(reply.SessionMode).To(Equal("resumed"))
		Expect(reply.SessionID).To(Equal(ask.SessionID))
		Expect(fixture.Submission(replyRunID)).To(MatchJSON(fmt.Sprintf(
			`{"kind":"result","value":{"summary":%q}}`, continuedSummary,
		)))
		Expect(writeRawJSON(filepath.Join(evidenceDir, "reply", "submission.json"), fixture.Submission(replyRunID))).To(Succeed())
		Expect(fixture.ReplyModelInput()).To(ContainSubstring("Summarize the repository"))
		Expect(fixture.ReplyModelInput()).To(ContainSubstring(repositoryAnswer))
		Expect(writeJSON(filepath.Join(evidenceDir, "summary.json"), map[string]any{
			"askRunId": askRunID, "replyRunId": replyRunID, "sessionId": ask.SessionID,
			"askStatus": ask.Status, "replyStatus": reply.Status,
			"askMode": ask.SessionMode, "replyMode": reply.SessionMode,
		})).To(Succeed())
	}, SpecTimeout(3*time.Minute))
})

func conversationRequest(runID, stateDir, runtimeBinary, fixtureURL string) map[string]any {
	return map[string]any{
		"protocolVersion": 2, "runId": runID,
		"sessionDirectory":           filepath.Join(stateDir, "sessions"),
		"workingDirectory":           filepath.Join(stateDir, "workspace"),
		"secretEnvironmentVariables": []string{},
		"configuration": map[string]any{
			"instructions": "Complete the task. If the repository is unspecified, ask which repository. " +
				"Submit through the submission tool.",
			"outputSchema": map[string]any{
				"type": "object", "properties": map[string]any{"summary": map[string]string{"type": "string"}},
				"required": []string{"summary"}, "additionalProperties": false,
			},
			"mcpServers": map[string]any{},
		},
		"submission": map[string]string{"runtimeExecutable": runtimeBinary, "supervisorUrl": fixtureURL},
		"artifacts":  map[string]any{"directory": filepath.Join(stateDir, "artifacts", runID), "requirements": []any{}},
		"model": map[string]any{
			"baseUrl": fixtureURL + "/v1", "modelId": "test/model",
			"apiKeyEnvironmentVariable": "BIFROST_MODEL_KEY", "maxOutputTokens": 1024,
		},
		"limits": map[string]int{"maxSteps": 8},
	}
}

func runConversationTurn(
	ctx context.Context,
	binary, stateDir, evidenceDir, name string,
	credentials runnerCredentials,
	request map[string]any,
) runnerResult {
	turnDir := filepath.Join(evidenceDir, name)
	ExpectWithOffset(1, os.MkdirAll(turnDir, 0o700)).To(Succeed())
	ExpectWithOffset(1, writeJSON(filepath.Join(turnDir, "request.json"), request)).To(Succeed())
	result, err := invokeRunner(ctx, binary, stateDir, turnDir, credentials, request)
	ExpectWithOffset(1, err).NotTo(HaveOccurred())
	tools, err := verifyStreams(turnDir, credentials)
	ExpectWithOffset(1, err).NotTo(HaveOccurred())
	ExpectWithOffset(1, tools).To(ContainElement("submission_submit_response"))
	ExpectWithOffset(1, writeJSON(filepath.Join(turnDir, "summary.json"), map[string]any{
		"status": result.Status, "sessionId": result.SessionID,
		"mode": result.SessionMode, "toolNames": result.ToolNames,
	})).To(Succeed())
	return result
}

type conversationFixture struct {
	URL         string
	server      *http.Server
	mu          sync.Mutex
	submissions map[string]json.RawMessage
	replyInput  string
}

func startConversationFixture() (*conversationFixture, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	fixture := &conversationFixture{
		URL:         "http://" + listener.Addr().String(),
		submissions: map[string]json.RawMessage{},
	}
	fixture.server = &http.Server{Handler: http.HandlerFunc(fixture.serve)}
	go func() { _ = fixture.server.Serve(listener) }()
	return fixture, nil
}

func (fixture *conversationFixture) serve(response http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodPost && request.URL.Path == "/v1/chat/completions" {
		var modelInput struct {
			Messages json.RawMessage `json:"messages"`
		}
		if json.NewDecoder(io.LimitReader(request.Body, 1<<20)).Decode(&modelInput) != nil {
			http.Error(response, "invalid model request", http.StatusBadRequest)
			return
		}
		if strings.Contains(string(modelInput.Messages), "toRunId") {
			fixture.mu.Lock()
			fixture.replyInput = string(modelInput.Messages)
			fixture.mu.Unlock()
			streamSubmission(response, "reply-submit", map[string]any{
				"kind": "result", "value": map[string]string{"summary": continuedSummary},
			})
			return
		}
		streamSubmission(response, "ask-submit", map[string]any{
			"kind": "needs_input", "questions": []any{map[string]string{
				"id": "repository", "prompt": repositoryQuestion,
			}},
		})
		return
	}
	if !strings.HasPrefix(request.URL.Path, "/internal/v1/runs/") || !strings.HasSuffix(request.URL.Path, "/submissions") {
		http.NotFound(response, request)
		return
	}
	runID := strings.TrimSuffix(strings.TrimPrefix(request.URL.Path, "/internal/v1/runs/"), "/submissions")
	response.Header().Set("Content-Type", "application/json")
	switch request.Method {
	case http.MethodGet:
		_ = json.NewEncoder(response).Encode(map[string]any{
			"submissions": []any{}, "maxAttempts": 20,
			"outputSchema": map[string]any{
				"type": "object", "properties": map[string]any{"summary": map[string]string{"type": "string"}},
				"required": []string{"summary"}, "additionalProperties": false,
			},
		})
	case http.MethodPost:
		body, err := io.ReadAll(io.LimitReader(request.Body, 1<<20))
		if err != nil {
			http.Error(response, "invalid submission", http.StatusBadRequest)
			return
		}
		fixture.mu.Lock()
		fixture.submissions[runID] = append([]byte(nil), body...)
		fixture.mu.Unlock()
		_ = json.NewEncoder(response).Encode(map[string]any{
			"accepted": true, "attempt": 1, "errors": []string{},
		})
	default:
		http.Error(response, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func streamSubmission(response http.ResponseWriter, callID string, input map[string]any) {
	arguments, _ := json.Marshal(input)
	response.Header().Set("Content-Type", "text/event-stream")
	chunk := func(value map[string]any) {
		data, _ := json.Marshal(value)
		_, _ = fmt.Fprintf(response, "data: %s\n\n", data)
	}
	chunk(map[string]any{
		"id": "chatcmpl-scripted", "object": "chat.completion.chunk", "created": 1,
		"model": "test/model",
		"choices": []any{map[string]any{
			"index": 0, "delta": map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{
				"index": 0, "id": callID, "type": "function",
				"function": map[string]string{"name": "submission_submit_response", "arguments": string(arguments)},
			}}}, "finish_reason": nil,
		}},
	})
	chunk(map[string]any{
		"id": "chatcmpl-scripted", "object": "chat.completion.chunk", "created": 1,
		"model": "test/model", "choices": []any{map[string]any{
			"index": 0, "delta": map[string]any{}, "finish_reason": "tool_calls",
		}},
	})
	chunk(map[string]any{
		"id": "chatcmpl-scripted", "object": "chat.completion.chunk", "created": 1,
		"model": "test/model", "choices": []any{},
		"usage": map[string]int{"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2},
	})
	_, _ = io.WriteString(response, "data: [DONE]\n\n")
}

func (fixture *conversationFixture) Submission(runID string) []byte {
	fixture.mu.Lock()
	defer fixture.mu.Unlock()
	return append([]byte(nil), fixture.submissions[runID]...)
}

func (fixture *conversationFixture) ReplyModelInput() string {
	fixture.mu.Lock()
	defer fixture.mu.Unlock()
	return fixture.replyInput
}

func (fixture *conversationFixture) Close() error { return fixture.server.Close() }
