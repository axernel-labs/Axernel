//go:build mage

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/magefile/mage/mg"
)

const supervisorIntegrationImage = "axernel-supervisor:integration"
const openAPIGeneratorImage = "openapitools/openapi-generator-cli:v6.0.1"
const supervisorAPIDirectory = "apis/supervisor"

type Generate mg.Namespace

type Build mg.Namespace

type Test mg.Namespace

// SupervisorIntegration builds the supervisor image and runs its container integration suite.
func (Test) SupervisorIntegration(ctx context.Context) error {
	mg.CtxDeps(ctx, Build.Supervisor)
	return runSupervisorIntegrationTests(ctx)
}

// Supervisor builds the image used by the integration suite.
func (Build) Supervisor(ctx context.Context) error {
	command := exec.CommandContext(ctx, containerRuntime(), "build",
		"-f", "supervisor/Dockerfile", "-t", supervisorIntegrationImage, ".")
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("build supervisor integration image: %w", err)
	}
	return nil
}

func runSupervisorIntegrationTests(ctx context.Context) error {
	command := exec.CommandContext(ctx, "go", "test", "-v", "-tags=integration",
		"-count=1", "-timeout=5m", "./supervisor/integration", "-ginkgo.v")
	command.Env = append(os.Environ(),
		"AXERNEL_TEST_IMAGE="+supervisorIntegrationImage,
		"CONTAINER_RUNTIME="+containerRuntime(),
	)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("run supervisor integration tests: %w", err)
	}
	return nil
}

func containerRuntime() string {
	if runtime := os.Getenv("CONTAINER_RUNTIME"); runtime != "" {
		return runtime
	}
	return "docker"
}

// SupervisorAPI regenerates the supervisor Go API models and client.
func (Generate) SupervisorAPI(ctx context.Context) error {
	if err := generateSupervisorAPI(ctx); err != nil {
		return err
	}
	if err := formatSupervisorAPI(ctx); err != nil {
		return err
	}
	return removeGeneratedScaffolding()
}

func generateSupervisorAPI(ctx context.Context) error {
	directory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("locate repository: %w", err)
	}
	if err := os.RemoveAll(supervisorAPIDirectory); err != nil {
		return fmt.Errorf("remove generated supervisor API: %w", err)
	}
	command := exec.CommandContext(ctx, containerRuntime(), "run", "--rm",
		"--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
		"-v", directory+":/local:rw", openAPIGeneratorImage, "generate",
		"-i", "/local/supervisor/openapi.yaml", "-g", "go", "-o", "/local/apis/supervisor",
		"--additional-properties=packageName=supervisor",
		"--global-property=modelDocs=false,apiDocs=false,modelTests=false,apiTests=false",
	)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("generate supervisor API: %w", err)
	}
	return nil
}

func formatSupervisorAPI(ctx context.Context) error {
	files, err := filepath.Glob(filepath.Join(supervisorAPIDirectory, "*.go"))
	if err != nil {
		return fmt.Errorf("list generated Go files: %w", err)
	}
	command := exec.CommandContext(ctx, "gofmt", append([]string{"-w"}, files...)...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("format supervisor API: %w", err)
	}
	return nil
}

func removeGeneratedScaffolding() error {
	for _, name := range []string{
		"api", "docs", ".openapi-generator",
		"go.mod", "go.sum", "README.md", "git_push.sh",
		".gitignore", ".travis.yml", ".openapi-generator-ignore",
	} {
		if err := os.RemoveAll(filepath.Join(supervisorAPIDirectory, name)); err != nil {
			return fmt.Errorf("remove generated %s: %w", name, err)
		}
	}
	return nil
}
