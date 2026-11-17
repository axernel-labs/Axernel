package skills

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

type preparedSkillSource struct {
	RootDirectory     string
	SkillRelativePath string
}

type PrepareSpec struct {
	HTTPClient   *http.Client
	Installation InstallSpec
}

// Prepare installs skills from all sources. Existing installations are reported
// through SkillAlreadyInstalledError; deciding whether to reuse them belongs to the caller.
func Prepare(
	ctx context.Context,
	sources []models.SkillSource,
	spec PrepareSpec,
) (installedDirectories []string, prepareErr error) {
	if len(sources) == 0 {
		return nil, nil
	}
	stagingDirectory, err := os.MkdirTemp("", "axernel-skills-")
	if err != nil {
		return nil, err
	}
	defer func() {
		prepareErr = errors.Join(prepareErr, os.RemoveAll(stagingDirectory))
	}()

	discoveredSkills, err := discoverSkillsFromSources(ctx, sources, stagingDirectory, spec.HTTPClient)
	if err != nil {
		return nil, err
	}
	return Install(discoveredSkills, spec.Installation)
}

func discoverSkillsFromSources(
	ctx context.Context,
	sources []models.SkillSource,
	stagingDirectory string,
	client *http.Client,
) ([]DiscoveredSkill, error) {
	var discoveredSkills []DiscoveredSkill
	for index, source := range sources {
		sourceStagingDirectory := filepath.Join(stagingDirectory, strconv.Itoa(index))
		sourceDirectory, err := prepareSourceDirectory(ctx, source, sourceStagingDirectory, client)
		if err != nil {
			return nil, fmt.Errorf("prepare skill source %d: %w", index+1, err)
		}
		sourceSkills, err := Discover(sourceDirectory.RootDirectory, sourceDirectory.SkillRelativePath)
		if err != nil {
			return nil, fmt.Errorf("discover skill source %d: %w", index+1, err)
		}
		discoveredSkills = append(discoveredSkills, sourceSkills...)
	}
	return discoveredSkills, nil
}

func prepareSourceDirectory(
	ctx context.Context,
	source models.SkillSource,
	stagingDirectory string,
	client *http.Client,
) (preparedSkillSource, error) {
	extractedDirectory := filepath.Join(stagingDirectory, "extracted")
	if err := os.MkdirAll(extractedDirectory, 0700); err != nil {
		return preparedSkillSource{}, err
	}

	switch {
	case source.Archive != nil:
		return prepareArchiveSource(ctx, *source.Archive, extractedDirectory)
	case source.Git != nil:
		return prepareGitHubSource(ctx, client, *source.Git, stagingDirectory, extractedDirectory)
	default:
		return preparedSkillSource{}, fmt.Errorf("skill source must specify archive or git")
	}
}

func prepareArchiveSource(
	ctx context.Context,
	source models.SkillArchive,
	extractedDirectory string,
) (preparedSkillSource, error) {
	if err := ExtractArchive(ctx, source, extractedDirectory); err != nil {
		return preparedSkillSource{}, err
	}
	return preparedSkillSource{RootDirectory: extractedDirectory, SkillRelativePath: "."}, nil
}

func prepareGitHubSource(
	ctx context.Context,
	client *http.Client,
	source models.GitSkillSource,
	stagingDirectory string,
	extractedDirectory string,
) (preparedSkillSource, error) {
	archivePath := filepath.Join(stagingDirectory, "repository.tar.gz")
	if err := DownloadGitHubArchive(ctx, client, source, archivePath); err != nil {
		return preparedSkillSource{}, err
	}
	if err := ExtractArchive(ctx, models.SkillArchive{Path: archivePath}, extractedDirectory); err != nil {
		return preparedSkillSource{}, err
	}
	repositoryDirectory, err := githubRepositoryDirectory(extractedDirectory)
	if err != nil {
		return preparedSkillSource{}, err
	}
	return selectSkillDirectory(repositoryDirectory, source.Path)
}

func githubRepositoryDirectory(extractedDirectory string) (string, error) {
	entries, err := os.ReadDir(extractedDirectory)
	if err != nil {
		return "", err
	}
	// GitHub wraps each tarball in one repository directory.
	if len(entries) != 1 || !entries[0].IsDir() {
		return "", fmt.Errorf("GitHub archive must contain one repository directory")
	}
	return filepath.Join(extractedDirectory, entries[0].Name()), nil
}

func selectSkillDirectory(repositoryDirectory, repositoryRelativePath string) (preparedSkillSource, error) {
	// Skill dir path within the repo is optional, default to the root directory.
	if repositoryRelativePath == "" {
		repositoryRelativePath = "."
	}
	if !filepath.IsLocal(repositoryRelativePath) {
		return preparedSkillSource{}, fmt.Errorf("skill path must stay inside the repository")
	}

	root, err := os.OpenRoot(repositoryDirectory)
	if err != nil {
		return preparedSkillSource{}, err
	}
	defer root.Close()

	info, err := root.Lstat(repositoryRelativePath)
	if err != nil {
		return preparedSkillSource{}, fmt.Errorf("find repository skill directory: %w", err)
	}
	if !info.IsDir() {
		return preparedSkillSource{}, fmt.Errorf("repository skill path must be a directory")
	}
	return preparedSkillSource{
		RootDirectory:     repositoryDirectory,
		SkillRelativePath: filepath.Clean(repositoryRelativePath),
	}, nil
}
