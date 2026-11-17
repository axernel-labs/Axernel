package skills

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

var ErrInstalledSkillsMissing = errors.New("installed skills are missing for the resumed session")

type Resolver struct {
	spec PrepareSpec
}

func NewResolver(spec PrepareSpec) *Resolver {
	return &Resolver{spec: spec}
}

func (r *Resolver) Resolve(ctx context.Context, sources []models.SkillSource, resuming bool) ([]string, error) {
	installed, exists, err := r.installedDirectories()
	if err != nil {
		return nil, err
	}
	if exists {
		return installed, nil
	}
	if len(sources) == 0 {
		return nil, nil
	}
	if resuming {
		return nil, ErrInstalledSkillsMissing
	}
	return r.prepareAndPublish(ctx, sources)
}

func (r *Resolver) installedDirectories() ([]string, bool, error) {
	directory := r.spec.Installation.InstallationDirectory
	_, err := os.Stat(directory)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("inspect installed skills: %w", err)
	}
	skills, err := Discover(directory, ".")
	if err != nil {
		return nil, true, err
	}
	directories := make([]string, 0, len(skills))
	for _, skill := range skills {
		directories = append(directories, filepath.Join(skill.SourceRoot, skill.RelativeDirectory))
	}
	return directories, true, nil
}

func (r *Resolver) prepareAndPublish(ctx context.Context, sources []models.SkillSource) (directories []string, prepareErr error) {
	installationDirectory := r.spec.Installation.InstallationDirectory
	stagingDirectory, err := createSkillStagingDirectory(installationDirectory)
	if err != nil {
		return nil, err
	}
	defer func() {
		prepareErr = errors.Join(prepareErr, os.RemoveAll(stagingDirectory))
	}()

	stagedInstallationDirectory := filepath.Join(stagingDirectory, "skills")
	preparedDirectories, err := r.prepareInDirectory(ctx, sources, stagedInstallationDirectory)
	if err != nil {
		return nil, err
	}
	if err := os.Rename(stagedInstallationDirectory, installationDirectory); err != nil {
		return nil, fmt.Errorf("publish installed skills: %w", err)
	}
	return publishedSkillDirectories(preparedDirectories, installationDirectory), nil
}

func createSkillStagingDirectory(installationDirectory string) (string, error) {
	parentDirectory := filepath.Dir(installationDirectory)
	if err := os.MkdirAll(parentDirectory, 0755); err != nil {
		return "", err
	}
	// Staging directory is a temporary directory for the skills preparation.
	// We finally rename the staging directory to the installation directory.
	return os.MkdirTemp(parentDirectory, "skills-preparing-")
}

func (r *Resolver) prepareInDirectory(ctx context.Context, sources []models.SkillSource, directory string) ([]string, error) {
	preparation := r.spec
	preparation.Installation.InstallationDirectory = directory
	return Prepare(ctx, sources, preparation)
}

func publishedSkillDirectories(preparedDirectories []string, installationDirectory string) []string {
	directories := make([]string, 0, len(preparedDirectories))
	for _, directory := range preparedDirectories {
		directories = append(directories, filepath.Join(installationDirectory, filepath.Base(directory)))
	}
	return directories
}
