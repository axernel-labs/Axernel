//go:build integration

package integration

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	api "github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/supervisor/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type sandbox struct {
	runtime string
	image   string
	name    string
	token   string
	started bool
	client  *sdk.Client
}

func newSandbox(image string) *sandbox {
	runtime := os.Getenv("CONTAINER_RUNTIME")
	if runtime == "" {
		runtime = "docker"
	}
	return &sandbox{
		image:   image,
		runtime: runtime,
		name:    "axernel-integration-" + strings.ToLower(rand.Text()),
		token:   rand.Text(),
	}
}

func (s *sandbox) Start(ctx context.Context) error {
	return s.start(ctx, nil, nil)
}

// StartFromCheckpoint restores only workspace and sessions before booting a fresh supervisor.
func (s *sandbox) StartFromCheckpoint(ctx context.Context, checkpointRunID string, checkpoint []byte) error {
	checkpointPath := filepath.Join(GinkgoT().TempDir(), "checkpoint.tar.gz")
	if err := os.WriteFile(checkpointPath, checkpoint, 0600); err != nil {
		return fmt.Errorf("save checkpoint for restoration: %w", err)
	}
	const restoreAndServe = `
		set -eu

		/axernel/bin/supervisor restore \
			--checkpoint=/tmp/checkpoint.tar.gz \
			--checkpoint-run-id="$1" \
			--working-directory=/workspace \
			--session-directory=/axernel/state/sessions

		exec /axernel/bin/supervisor serve \
			--listen-address=0.0.0.0:8080 \
			--runner-listen-address=127.0.0.1:8081 \
			--supervisor-url=http://127.0.0.1:8081 \
			--database-path=/axernel/state/supervisor/supervisor.sqlite \
			--working-directory=/workspace \
			--session-directory=/axernel/state/sessions \
			--artifact-directory=/workspace/artifacts
	`
	return s.start(ctx,
		[]string{"--volume", checkpointPath + ":/tmp/checkpoint.tar.gz:ro", "--entrypoint", "/bin/sh"},
		[]string{"-c", restoreAndServe, "restore-and-serve", checkpointRunID},
	)
}

func (s *sandbox) start(ctx context.Context, containerOptions, startupCommand []string) error {
	args := []string{"run", "--detach", "--pull=never",
		"--name", s.name,
		"--publish", "127.0.0.1::8080",
		"--add-host", "host.docker.internal:host-gateway",
		"--env", "AXERNEL_SUPERVISOR_TOKEN",
		"--tmpfs", "/workspace",
		"--tmpfs", "/axernel/state",
	}
	args = append(args, containerOptions...)
	args = append(args, s.image)
	args = append(args, startupCommand...)
	command := exec.CommandContext(ctx, s.runtime, args...)
	command.Env = append(os.Environ(), "AXERNEL_SUPERVISOR_TOKEN="+s.token)
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("start supervisor container: %w: %s", err, output)
	}
	s.started = true

	address, err := exec.CommandContext(ctx, s.runtime, "port", s.name, "8080/tcp").Output()
	if err != nil {
		return fmt.Errorf("find supervisor port: %w", err)
	}
	s.client = sdk.NewClient(sdk.ClientSpec{
		BaseURL:    "http://" + strings.TrimSpace(string(address)),
		Token:      s.token,
		HTTPClient: &http.Client{Timeout: time.Minute},
	})
	return nil
}

func (s *sandbox) Healthy(ctx context.Context) (bool, error) {
	health, _, err := s.client.API.DefaultApi.GetHealth(ctx).Execute()
	if err != nil {
		return false, err
	}
	return health.Ready, nil
}

func (s *sandbox) Status(ctx context.Context) (*api.SupervisorStatus, error) {
	status, _, err := s.client.API.DefaultApi.GetSupervisorStatus(ctx).Execute()
	return status, err
}

func (s *sandbox) Stop(ctx context.Context) error {
	if !s.started {
		return nil
	}
	if CurrentSpecReport().Failed() {
		logs, logErr := exec.CommandContext(ctx, s.runtime, "logs", s.name).CombinedOutput()
		if logErr != nil {
			AddReportEntry("supervisor log collection", logErr.Error(), ReportEntryVisibilityFailureOrVerbose)
		}
		AddReportEntry("supervisor logs", string(logs), ReportEntryVisibilityFailureOrVerbose)
	}
	if output, err := exec.CommandContext(ctx, s.runtime, "rm", "--force", s.name).CombinedOutput(); err != nil {
		return fmt.Errorf("remove supervisor container: %w: %s", err, output)
	}
	s.started = false
	return nil
}

func (s *sandbox) AssignRunRequest(ctx context.Context, runID string, assignment api.AssignRunRequest) error {
	_, _, err := s.client.API.DefaultApi.AssignRun(ctx, runID).AssignRunRequest(assignment).Execute()
	return err
}

func (s *sandbox) GetRun(ctx context.Context, runID string) (*api.Run, error) {
	run, _, err := s.client.API.DefaultApi.GetRun(ctx, runID).Execute()
	return run, err
}

// KillRunner kills the active runner, leaving the supervisor to observe its exit.
func (s *sandbox) KillRunner(ctx context.Context) error {
	const script = `
	set -eu
	for directory in /proc/[0-9]*; do
		name=$(cat "$directory/comm" 2>/dev/null) || continue
		case "$1:$name" in
			pi:node) tr '\000' ' ' < "$directory/cmdline" | grep -q '/axernel/pi/dist/main.js' || continue ;;
			strands:strands-runner) ;;
			*) continue ;;
		esac
		pid=${directory##*/}
		children=$(cat "$directory/task/$pid/children")
		[ -z "$children" ] || continue
		kill -KILL "$pid"
		exit 0
	done
	echo "No $1 runner process found" >&2
	exit 1
	`
	command := exec.CommandContext(ctx, s.runtime, "exec", s.name, "sh", "-c", script, "kill-runner", testRunner)
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("kill runner: %w: %s", err, output)
	}
	return nil
}

// RequestCheckpoint exposes the HTTP response so tests can check both archive
// downloads and authentication failures.
func (s *sandbox) RequestCheckpoint(ctx context.Context, runID, token string) (*http.Response, error) {
	configuration := s.client.API.GetConfig()
	endpoint := configuration.Servers[0].URL + "/internal/v1/runs/" + url.PathEscape(runID) + "/checkpoint"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	return configuration.HTTPClient.Do(request)
}

func (s *sandbox) CopyFile(ctx context.Context, localPath, sandboxPath string) error {
	output, err := exec.CommandContext(ctx, s.runtime, "cp", localPath, s.name+":"+sandboxPath).CombinedOutput()
	if err != nil {
		return fmt.Errorf("copy file into sandbox: %w: %s", err, output)
	}
	return nil
}

func (s *sandbox) FileExists(ctx context.Context, path string) (bool, error) {
	output, err := exec.CommandContext(ctx, s.runtime, "exec", s.name, "test", "-e", path).CombinedOutput()
	if err == nil {
		return true, nil
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) && exitError.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("check sandbox file %q: %w: %s", path, err, output)
}

func startRestoredSandbox(ctx SpecContext, checkpointRunID string, checkpoint []byte) *sandbox {
	GinkgoHelper()
	replacement := newSandbox(supervisorImage)
	DeferCleanup(func(ctx SpecContext) {
		Expect(replacement.Stop(ctx)).To(Succeed())
	}, NodeTimeout(30*time.Second))

	Expect(replacement.StartFromCheckpoint(ctx, checkpointRunID, checkpoint)).To(Succeed())
	Eventually(ctx, replacement.Healthy).WithTimeout(30 * time.Second).Should(BeTrue())
	return replacement
}
