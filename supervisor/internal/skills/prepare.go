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
		sourceSkills, err := Discover(sourceDirectory)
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
) (string, error) {
	extractedDirectory := filepath.Join(stagingDirectory, "extracted")
	if err := os.MkdirAll(extractedDirectory, 0700); err != nil {
		return "", err
	}

	switch {
	case source.Archive != nil:
		return prepareArchiveSource(ctx, *source.Archive, extractedDirectory)
	case source.Git != nil:
		return prepareGitHubSource(ctx, client, *source.Git, stagingDirectory, extractedDirectory)
	default:
		return "", fmt.Errorf("skill source must specify archive or git")
	}
}

func prepareArchiveSource(ctx context.Context, source models.SkillArchive, extractedDirectory string) (string, error) {
	if err := ExtractArchive(ctx, source, extractedDirectory); err != nil {
		return "", err
	}
	return extractedDirectory, nil
}

func prepareGitHubSource(
	ctx context.Context,
	client *http.Client,
	source models.GitSkillSource,
	stagingDirectory string,
	extractedDirectory string,
) (string, error) {
	archivePath := filepath.Join(stagingDirectory, "repository.tar.gz")
	if err := DownloadGitHubArchive(ctx, client, source, archivePath); err != nil {
		return "", err
	}
	if err := ExtractArchive(ctx, models.SkillArchive{Path: archivePath}, extractedDirectory); err != nil {
		return "", err
	}
	repositoryDirectory, err := githubRepositoryDirectory(extractedDirectory)
	if err != nil {
		return "", err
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

func selectSkillDirectory(repositoryDirectory, repositoryRelativePath string) (string, error) {
	// Skill dir path within the repo is optional, default to the root directory.
	if repositoryRelativePath == "" {
		repositoryRelativePath = "."
	}
	if !filepath.IsLocal(repositoryRelativePath) {
		return "", fmt.Errorf("skill path must stay inside the repository")
	}

	skillDirectory := filepath.Join(repositoryDirectory, repositoryRelativePath)
	info, err := os.Stat(skillDirectory)
	if err != nil {
		return "", fmt.Errorf("find repository skill directory: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("repository skill path must be a directory")
	}
	return skillDirectory, nil
}
