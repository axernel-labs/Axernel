//go:build mage

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/magefile/mage/mg"
)

const supervisorIntegrationImage = "axernel-supervisor:integration"
const openAPIGeneratorImage = "openapitools/openapi-generator-cli:v6.0.1"
const golangciLintVersion = "v2.15.0"

type Generate mg.Namespace

type Build mg.Namespace

type Test mg.Namespace

type Lint mg.Namespace

type Format mg.Namespace

func Serve(ctx context.Context) error {
	return runBackend(ctx, "serve")
}

func Migrate(ctx context.Context) error {
	return runBackend(ctx, "migrate")
}

func runBackend(ctx context.Context, subcommand string) error {
	command := exec.CommandContext(ctx, "go", "run", "./cmd/axernel", subcommand)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("run backend %s: %w", subcommand, err)
	}
	return nil
}

func (Lint) Go(ctx context.Context) error {
	return runGolangciLint(ctx, "run", "--config=.golangci.yml", "./...", "./sdk/go/...")
}

func (Format) Go(ctx context.Context) error {
	return runGolangciLint(ctx, "fmt", "--config=.golangci.yml", "./...", "./sdk/go/...")
}

func golangciLintPath() string {
	return filepath.Join("bin", "golangci-lint", golangciLintVersion, "golangci-lint")
}

func installGolangciLint(ctx context.Context) error {
	if _, err := os.Stat(golangciLintPath()); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check golangci-lint installation: %w", err)
	}

	installerURL := "https://raw.githubusercontent.com/golangci/golangci-lint/" + golangciLintVersion + "/install.sh"
	download := exec.CommandContext(ctx, "curl", "--fail", "--silent", "--show-error", "--location", installerURL)
	download.Stderr = os.Stderr
	installer, err := download.Output()
	if err != nil {
		return fmt.Errorf("download golangci-lint installer: %w", err)
	}

	command := exec.CommandContext(ctx, "sh", "-s", "--", "-b", filepath.Dir(golangciLintPath()), golangciLintVersion)
	command.Stdin = bytes.NewReader(installer)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("install golangci-lint: %w", err)
	}
	return nil
}

func runGolangciLint(ctx context.Context, args ...string) error {
	mg.CtxDeps(ctx, installGolangciLint)
	command := exec.CommandContext(ctx, golangciLintPath(), args...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("run golangci-lint: %w", err)
	}
	return nil
}

// SupervisorIntegration builds the supervisor image and runs its container integration suite.
func (Test) SupervisorIntegration(ctx context.Context) error {
	mg.CtxDeps(ctx, Build.Supervisor)
	return runSupervisorIntegrationTests(ctx)
}

// Supervisor builds the image used by the integration suite.
func (Build) Supervisor(ctx context.Context) error {
	command := exec.CommandContext(ctx, containerRuntime(), "build",
		"-f", "images/sandbox/Dockerfile", "-t", supervisorIntegrationImage, ".")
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

type apiGenerationSpec struct {
	SourcePath      string
	OutputDirectory string
	PackageName     string
	TypeMappings    []string
	PrimitiveTypes  []string
}

func (Generate) SupervisorAPI(ctx context.Context) error {
	return generateAPI(ctx, apiGenerationSpec{
		SourcePath:      "supervisor/openapi.yaml",
		OutputDirectory: "apis/supervisor",
		PackageName:     "supervisor",
	})
}

func (Generate) BackendAPI(ctx context.Context) error {
	return generateAPI(ctx, apiGenerationSpec{
		SourcePath:      "config/openapi.yaml",
		OutputDirectory: "sdk/go/api",
		PackageName:     "api",
		TypeMappings:    []string{"null+json-value=json.RawMessage"},
		PrimitiveTypes:  []string{"*os.File"},
	})
}

func (Generate) PythonAPI(ctx context.Context) error {
	return generateSDKClient(ctx, func(spec string) *exec.Cmd {
		command := exec.CommandContext(
			ctx, "uv", "run", "--locked",
			"openapi-python-client", "generate",
			"--path", spec,
			"--config", "openapi-client.yaml",
			"--meta", "none",
			"--output-path", "src/axernel/_generated",
			"--overwrite",
			"--fail-on-warning",
		)
		command.Dir = "sdk/python"
		return command
	})
}

func (Generate) TypeScriptAPI(ctx context.Context) error {
	return generateSDKClient(ctx, func(spec string) *exec.Cmd {
		command := exec.CommandContext(ctx, "corepack", "pnpm", "exec",
			"openapi-typescript", spec, "-o", "src/api/types.ts")
		command.Dir = "sdk/typescript"
		return command
	})
}

func generateSDKClient(ctx context.Context, generator func(spec string) *exec.Cmd) error {
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true
	loader.ReadFromURIFunc = openapi3.ReadFromFile

	document, err := loader.LoadFromFile("config/openapi.yaml")
	if err != nil {
		return fmt.Errorf("load Axernel OpenAPI specification: %w", err)
	}
	document.InternalizeRefs(ctx, nil)

	project := document.Components.Schemas["Project"].Value
	project.Required = slices.DeleteFunc(project.Required, func(field string) bool {
		return field == "checkpointRetentionCount"
	})

	data, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("encode bundled specification: %w", err)
	}

	dir, err := os.MkdirTemp("", "axernel-openapi-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	spec := filepath.Join(dir, "openapi.json")
	if err := os.WriteFile(spec, data, 0600); err != nil {
		return err
	}

	command := generator(spec)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	return command.Run()
}

func generateAPI(ctx context.Context, spec apiGenerationSpec) error {
	if err := generateAPIClient(ctx, spec); err != nil {
		return err
	}
	if err := formatAPIClient(ctx, spec.OutputDirectory); err != nil {
		return err
	}
	return removeGeneratedScaffolding(spec.OutputDirectory)
}

func generateAPIClient(ctx context.Context, spec apiGenerationSpec) error {
	directory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("locate repository: %w", err)
	}
	if err := os.RemoveAll(spec.OutputDirectory); err != nil {
		return fmt.Errorf("remove generated %s API: %w", spec.PackageName, err)
	}
	arguments := []string{"run", "--rm",
		"--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
		"-v", directory + ":/local:rw", openAPIGeneratorImage, "generate",
		"-i", "/local/" + spec.SourcePath, "-g", "go", "-o", "/local/" + spec.OutputDirectory,
		"--additional-properties=packageName=" + spec.PackageName,
		"--global-property=modelDocs=false,apiDocs=false,modelTests=false,apiTests=false",
	}
	for _, mapping := range spec.TypeMappings {
		arguments = append(arguments, "--type-mappings", mapping)
	}
	for _, primitive := range spec.PrimitiveTypes {
		arguments = append(arguments, "--language-specific-primitives", primitive)
	}
	command := exec.CommandContext(ctx, containerRuntime(), arguments...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("generate %s API: %w", spec.PackageName, err)
	}
	return nil
}

func formatAPIClient(ctx context.Context, directory string) error {
	files, err := filepath.Glob(filepath.Join(directory, "*.go"))
	if err != nil {
		return fmt.Errorf("list generated Go files: %w", err)
	}
	command := exec.CommandContext(ctx, "gofmt", append([]string{"-w"}, files...)...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("format generated API: %w", err)
	}
	return nil
}

func removeGeneratedScaffolding(directory string) error {
	for _, name := range []string{
		"api", "docs", ".openapi-generator",
		"go.mod", "go.sum", "README.md", "git_push.sh",
		".gitignore", ".travis.yml", ".openapi-generator-ignore",
	} {
		if err := os.RemoveAll(filepath.Join(directory, name)); err != nil {
			return fmt.Errorf("remove generated %s: %w", name, err)
		}
	}
	return nil
}
