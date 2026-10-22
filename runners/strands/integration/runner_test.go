//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("compiled runner through Bifrost", func() {
	It("reads a GitHub issue through MCP and submits its title", func(ctx SpecContext) {
		runtimeBinary := requiredExecutable("AXERNEL_AGENT_RUNTIME")
		requiredEnvironment("OPENROUTER_API_KEY")
		githubToken := requiredEnvironment("GITHUB_TOKEN")
		repoRoot, err := filepath.Abs("../../..")
		Expect(err).NotTo(HaveOccurred())

		runID := fmt.Sprintf("integration-%d", time.Now().UnixNano())
		evidenceDir := filepath.Join(repoRoot, "runners/strands/integration/out", runID)
		Expect(os.MkdirAll(evidenceDir, 0o700)).To(Succeed())
		fmt.Printf("Evidence: %s\n", evidenceDir)
		gatewayDir, err := os.MkdirTemp("", "axernel-bifrost-test-")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, gatewayDir)
		stateDir, err := os.MkdirTemp("", "axernel-strands-test-")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, stateDir)

		title, err := githubIssueTitle(ctx, githubToken)
		Expect(err).NotTo(HaveOccurred())
		gateway, stop, err := startGateway(ctx, gatewayDir, githubToken)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(stop)

		supervisor, err := startSupervisor(runID, title)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(supervisor.Close)

		runnerBinary, err := buildRunner(ctx, repoRoot, stateDir)
		Expect(err).NotTo(HaveOccurred())
		request := runRequest(runID, stateDir, runtimeBinary, gateway, supervisor.URL)
		Expect(writeJSON(filepath.Join(evidenceDir, "request.json"), request)).To(Succeed())

		credentials := runnerCredentials{ModelKey: gateway.ModelKey, MCPKey: gateway.MCPKey}
		result, err := invokeRunner(ctx, runnerBinary, stateDir, evidenceDir, credentials, request)
		Expect(err).NotTo(HaveOccurred())
		auditTools, err := verifyStreams(evidenceDir, credentials)
		Expect(err).NotTo(HaveOccurred())
		submission := supervisor.Submission()
		Expect(writeJSON(filepath.Join(evidenceDir, "submission.json"), submission)).To(Succeed())
		Expect(writeJSON(filepath.Join(evidenceDir, "summary.json"), map[string]any{
			"runId": runID, "exitCode": result.ExitCode, "status": result.Status,
			"sessionId": result.SessionID, "toolNames": result.ToolNames, "auditTools": auditTools,
			"submissionAccepted": submission != nil,
		})).To(Succeed())

		Expect(result.ExitCode).To(Equal(0), result.Stderr)
		Expect(result.Status).To(Equal("completed"))
		Expect(result.SessionID).NotTo(BeEmpty())
		Expect(result.ToolNames).To(ContainElements("github_github-issue_read", "submission_submit_response"))
		Expect(auditTools).To(ContainElements("github_github-issue_read", "submission_submit_response"))
		Expect(submission).NotTo(BeNil())
		Expect(submission.Kind).To(Equal("result"))
		Expect(submission.Value.Title).To(Equal(title))
	}, SpecTimeout(8*time.Minute))
})

func requiredEnvironment(name string) string {
	value := os.Getenv(name)
	ExpectWithOffset(1, value).NotTo(BeEmpty(), "%s is required for the live integration test", name)
	return value
}

func requiredExecutable(name string) string {
	path := requiredEnvironment(name)
	ExpectWithOffset(1, filepath.IsAbs(path)).To(BeTrue(), "%s must be an absolute path", name)
	info, err := os.Stat(path)
	ExpectWithOffset(1, err).NotTo(HaveOccurred(), "%s must name an existing executable", name)
	ExpectWithOffset(1, info.Mode()&0o111).NotTo(BeZero(), "%s must be executable", name)
	return path
}

func githubIssueTitle(ctx context.Context, token string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.github.com/repos/Stackdome/Stackdome/issues/91", nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := (&http.Client{Timeout: 15 * time.Second}).Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub issue lookup returned HTTP %d", response.StatusCode)
	}
	var issue struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&issue); err != nil {
		return "", err
	}
	if issue.Title == "" {
		return "", errors.New("GitHub issue has no title")
	}
	return issue.Title, nil
}

func buildRunner(ctx context.Context, repoRoot, stateDir string) (string, error) {
	binary := filepath.Join(stateDir, "axernel-strands-runner")
	command := exec.CommandContext(ctx, "pnpm", "build:executable")
	command.Dir = filepath.Join(repoRoot, "runners/strands")
	command.Env = append(os.Environ(), "AXERNEL_BUILD_OUTFILE="+binary)
	if output, err := command.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build runner: %w: %s", err, output)
	}
	return binary, nil
}

func runRequest(runID, stateDir, runtimeBinary string, gateway gateway, supervisorURL string) map[string]any {
	return map[string]any{
		"protocolVersion":            2,
		"runId":                      runID,
		"sessionDirectory":           filepath.Join(stateDir, "sessions"),
		"workingDirectory":           filepath.Join(stateDir, "workspace"),
		"secretEnvironmentVariables": []string{},
		"configuration": map[string]any{
			"instructions": "Use the GitHub MCP issue_read tool to read the requested issue. " +
				"Submit its exact title as result.value.title. Do not guess the title.",
			"outputSchema": titleSchema(),
			"mcpServers": map[string]any{"github": map[string]any{
				"transport": "streamable-http", "url": gateway.URL + "/mcp",
				"headers": map[string]string{"x-bf-vk": "${BIFROST_MCP_KEY}"}, "continueOnError": false,
			}},
		},
		"submission": map[string]string{"runtimeExecutable": runtimeBinary, "supervisorUrl": supervisorURL},
		"artifacts":  map[string]any{"directory": filepath.Join(stateDir, "artifacts"), "requirements": []any{}},
		"input": map[string]any{"data": map[string]string{
			"task": "Find the exact title of issue 91 in the Stackdome/Stackdome GitHub repository.",
		}},
		"model": map[string]any{
			"baseUrl": gateway.URL + "/v1", "modelId": modelName,
			"apiKeyEnvironmentVariable": "BIFROST_MODEL_KEY", "maxOutputTokens": 4096,
		},
		"limits": map[string]int{"maxSteps": 20},
	}
}

type runnerResult struct {
	ExitCode    int
	Status      string
	SessionID   string
	SessionMode string
	ToolNames   []string
	Stderr      string
}

type runnerCredentials struct {
	ModelKey string
	MCPKey   string
}

func invokeRunner(
	ctx context.Context,
	binary, stateDir, evidenceDir string,
	credentials runnerCredentials,
	request map[string]any,
) (runnerResult, error) {
	for _, name := range []string{"workspace", "sessions", "artifacts"} {
		if err := os.MkdirAll(filepath.Join(stateDir, name), 0o700); err != nil {
			return runnerResult{}, err
		}
	}
	input, err := json.Marshal(request)
	if err != nil {
		return runnerResult{}, err
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		return runnerResult{}, err
	}
	defer reader.Close()
	defer writer.Close()
	command := exec.CommandContext(ctx, binary)
	command.Dir = filepath.Join(stateDir, "workspace")
	command.Env = runnerEnvironment(credentials)
	command.Stdin = bytes.NewReader(input)
	command.ExtraFiles = []*os.File{writer} // FD 3 is the audit stream.
	stdout, err := command.StdoutPipe()
	if err != nil {
		return runnerResult{}, err
	}
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		return runnerResult{}, err
	}
	_ = writer.Close()

	eventsPath := filepath.Join(evidenceDir, "events.ndjson")
	auditPath := filepath.Join(evidenceDir, "audit.ndjson")
	events, eventsErr := os.OpenFile(eventsPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if eventsErr != nil {
		_ = command.Process.Kill()
		_ = command.Wait()
		return runnerResult{}, eventsErr
	}
	audit, auditErr := os.OpenFile(auditPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if auditErr != nil {
		_ = events.Close()
		_ = command.Process.Kill()
		_ = command.Wait()
		return runnerResult{}, auditErr
	}
	var output bytes.Buffer
	var copyErr [2]error
	var copies sync.WaitGroup
	copies.Add(2)
	go func() { defer copies.Done(); _, copyErr[0] = io.Copy(io.MultiWriter(events, &output), stdout) }()
	go func() { defer copies.Done(); _, copyErr[1] = io.Copy(audit, reader) }()
	copies.Wait()
	processErr := command.Wait()
	_ = events.Close()
	_ = audit.Close()
	if copyErr[0] != nil || copyErr[1] != nil {
		return runnerResult{}, errors.Join(copyErr[:]...)
	}
	result, parseErr := parseRunnerOutput(output.String())
	result.Stderr = scrub(stderr.String(), credentials.ModelKey, credentials.MCPKey)
	if parseErr != nil {
		return result, fmt.Errorf("%w; runner stderr: %s", parseErr, result.Stderr)
	}
	if processErr != nil {
		var exit *exec.ExitError
		if !errors.As(processErr, &exit) {
			return result, processErr
		}
		result.ExitCode = exit.ExitCode()
	}
	return result, nil
}

func runnerEnvironment(credentials runnerCredentials) []string {
	var environment []string
	for _, name := range []string{"PATH", "HOME", "TMPDIR", "LANG", "SSL_CERT_FILE"} {
		if value, ok := os.LookupEnv(name); ok {
			environment = append(environment, name+"="+value)
		}
	}
	return append(environment, "BIFROST_MODEL_KEY="+credentials.ModelKey, "BIFROST_MCP_KEY="+credentials.MCPKey)
}

func parseRunnerOutput(output string) (runnerResult, error) {
	result := runnerResult{}
	finished := 0
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		var event struct {
			Type      string `json:"type"`
			Status    string `json:"status"`
			SessionID string `json:"sessionId"`
			Mode      string `json:"mode"`
			ToolName  string `json:"toolName"`
		}
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			return result, fmt.Errorf("invalid runner event: %w", err)
		}
		if event.Type == "tool.started" {
			result.ToolNames = append(result.ToolNames, event.ToolName)
		}
		if event.Type == "session.ready" {
			result.SessionMode = event.Mode
		}
		if event.Type == "execution.finished" {
			finished++
			result.Status, result.SessionID = event.Status, event.SessionID
		}
	}
	if finished != 1 {
		return result, fmt.Errorf("expected one terminal event, got %d", finished)
	}
	return result, nil
}

func verifyStreams(evidenceDir string, credentials runnerCredentials) ([]string, error) {
	for _, name := range []string{"events.ndjson", "audit.ndjson"} {
		path := filepath.Join(evidenceDir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		leaked := false
		for _, secret := range []string{credentials.ModelKey, credentials.MCPKey} {
			if secret == "" {
				continue
			}
			if bytes.Contains(data, []byte(secret)) {
				leaked = true
				data = bytes.ReplaceAll(data, []byte(secret), []byte("[REDACTED]"))
			}
		}
		if leaked {
			if err := os.WriteFile(path, data, 0o600); err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("%s contained a virtual key; saved evidence was redacted", name)
		}
	}
	audit, err := os.ReadFile(filepath.Join(evidenceDir, "audit.ndjson"))
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(audit)) == 0 {
		return nil, errors.New("audit stream is empty")
	}
	paired := map[string]map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(audit)), "\n") {
		var record struct {
			Type     string `json:"type"`
			ToolName string `json:"toolName"`
		}
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			return nil, fmt.Errorf("invalid audit record: %w", err)
		}
		if paired[record.ToolName] == nil {
			paired[record.ToolName] = map[string]bool{}
		}
		paired[record.ToolName][record.Type] = true
	}
	var tools []string
	for name, records := range paired {
		if records["tool.input"] && records["tool.output"] {
			tools = append(tools, name)
		}
	}
	sort.Strings(tools)
	return tools, nil
}

func scrub(text string, secrets ...string) string {
	for _, secret := range secrets {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, "[REDACTED]")
		}
	}
	return text
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func writeRawJSON(path string, data []byte) error {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	return writeJSON(path, value)
}
