//go:build integration

package integration

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	. "github.com/onsi/ginkgo/v2"
)

type sandbox struct {
	runtime string
	image   string
	name    string
	token   string
	started bool
	client  *api.APIClient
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
	command := exec.CommandContext(ctx, s.runtime, "run", "--detach", "--pull=never",
		"--name", s.name,
		"--publish", "127.0.0.1::8080",
		"--add-host", "host.docker.internal:host-gateway",
		"--env", "AXERNEL_SUPERVISOR_TOKEN",
		"--tmpfs", "/workspace",
		"--tmpfs", "/axernel/state",
		s.image,
	)
	command.Env = append(os.Environ(), "AXERNEL_SUPERVISOR_TOKEN="+s.token)
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("start supervisor container: %w: %s", err, output)
	}
	s.started = true

	address, err := exec.CommandContext(ctx, s.runtime, "port", s.name, "8080/tcp").Output()
	if err != nil {
		return fmt.Errorf("find supervisor port: %w", err)
	}
	configuration := api.NewConfiguration()
	configuration.Servers = api.ServerConfigurations{{URL: "http://" + strings.TrimSpace(string(address))}}
	configuration.HTTPClient = &http.Client{Timeout: 5 * time.Second}
	configuration.AddDefaultHeader("Authorization", "Bearer "+s.token)
	s.client = api.NewAPIClient(configuration)
	return nil
}

func (s *sandbox) Healthy(ctx context.Context) (bool, error) {
	health, _, err := s.client.DefaultApi.GetHealth(ctx).Execute()
	if err != nil {
		return false, err
	}
	return health.Ready, nil
}

func (s *sandbox) Status(ctx context.Context) (*api.SupervisorStatus, error) {
	status, _, err := s.client.DefaultApi.GetSupervisorStatus(ctx).Execute()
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
	_, _, err := s.client.DefaultApi.AssignRun(ctx, runID).AssignRunRequest(assignment).Execute()
	return err
}

func (s *sandbox) GetRun(ctx context.Context, runID string) (*api.Run, error) {
	run, _, err := s.client.DefaultApi.GetRun(ctx, runID).Execute()
	return run, err
}

// KillRunner kills the Python process inside the packaged runner. Its bootloader
// can then reap it and report the exit to the supervisor.
func (s *sandbox) KillRunner(ctx context.Context) error {
	const script = `
	set -eu
	for directory in /proc/[0-9]*; do
		name=$(cat "$directory/comm" 2>/dev/null) || continue
		[ "$name" = strands-runner ] || continue
		pid=${directory##*/}
		children=$(cat "$directory/task/$pid/children")
		[ -z "$children" ] || continue
		kill -KILL "$pid"
		exit 0
	done
	echo "No runner process found" >&2
	exit 1
	`
	output, err := exec.CommandContext(ctx, s.runtime, "exec", s.name, "sh", "-c", script).CombinedOutput()
	if err != nil {
		return fmt.Errorf("kill runner: %w: %s", err, output)
	}
	return nil
}

// RequestCheckpoint exposes the HTTP response so tests can check both archive
// downloads and authentication failures.
func (s *sandbox) RequestCheckpoint(ctx context.Context, runID, token string) (*http.Response, error) {
	configuration := s.client.GetConfig()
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
