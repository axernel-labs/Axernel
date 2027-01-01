package artifacts

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/axernel-labs/axernel/supervisor/internal/models"
)

type filesystemVerifier struct {
	directories *RunDirectories
}

func NewFilesystemVerifier(directories *RunDirectories) *filesystemVerifier {
	return &filesystemVerifier{directories: directories}
}

// VerifyArtifacts checks declared files in the run's own directory; We dont currently verify the media type.
func (v *filesystemVerifier) VerifyArtifacts(
	runID string,
	requirements []models.ArtifactRequirement,
) ([]models.VerifiedArtifact, []string, error) {
	verified := make([]models.VerifiedArtifact, 0, len(requirements))
	var problems []string
	if len(requirements) == 0 {
		return verified, problems, nil
	}

	root, err := v.directories.openRunDirectory(runID)
	switch {
	case errors.Is(err, os.ErrNotExist):
		for _, requirement := range requirements {
			if requirement.Required {
				problems = append(problems, missingArtifact(requirement))
			}
		}
		return verified, problems, nil
	case err != nil:
		return nil, nil, fmt.Errorf("open artifact directory: %w", err)
	}
	defer root.Close()

	for _, requirement := range requirements {
		if !filepath.IsLocal(requirement.FileName) {
			problems = append(
				problems,
				fmt.Sprintf("Artifact %q must use a relative path inside the artifact directory.", requirement.Name),
			)
			continue
		}
		info, err := root.Stat(requirement.FileName)
		switch {
		case errors.Is(err, os.ErrNotExist):
			if requirement.Required {
				problems = append(problems, missingArtifact(requirement))
			}
			continue
		case err != nil:
			problems = append(
				problems,
				fmt.Sprintf("error while stating Artifact %q at %q: %v", requirement.Name, requirement.FileName, err),
			)
			continue
		case !info.Mode().IsRegular():
			problems = append(
				problems,
				fmt.Sprintf("Artifact %q at %q must be a regular file.", requirement.Name, requirement.FileName),
			)
			continue
		}
		artifact := models.VerifiedArtifact{Name: requirement.Name, FileName: requirement.FileName}
		if requirement.MediaType != nil {
			artifact.MediaType = *requirement.MediaType
		}
		verified = append(verified, artifact)
	}
	return verified, problems, nil
}

func missingArtifact(requirement models.ArtifactRequirement) string {
	return fmt.Sprintf("Required artifact %q is missing at %q.", requirement.Name, requirement.FileName)
}

func (v *filesystemVerifier) VerifyDynamicArtifacts(
	runID string,
	policy models.DynamicArtifactPolicy,
) ([]models.VerifiedArtifact, []string, error) {
	files, problems, err := v.directories.DiscoverFiles(runID, policy)
	if err != nil || len(problems) > 0 {
		return nil, problems, err
	}

	verified := make([]models.VerifiedArtifact, 0, len(files))
	for _, file := range files {
		verified = append(verified, models.VerifiedArtifact{
			Name:     file,
			FileName: file,
		})
	}
	return verified, nil, nil
}
