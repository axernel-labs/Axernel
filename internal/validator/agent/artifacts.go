package agent

import (
	"fmt"
	"io/fs"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

const (
	maxArtifacts         = 20
	maxArtifactTextBytes = 4096
)

func validateArtifacts(artifacts []models.AgentArtifactRequirement) error {
	if len(artifacts) > maxArtifacts {
		return apperrors.InvalidRequest("An agent can require at most 20 artifacts.")
	}

	names := make(map[string]struct{}, len(artifacts))
	filenames := make(map[string]struct{}, len(artifacts))

	for _, artifact := range artifacts {
		if err := validateArtifact(artifact); err != nil {
			return err
		}

		if _, exists := names[artifact.Name]; exists {
			return apperrors.InvalidRequest(
				fmt.Sprintf("Duplicate artifact name %q.", artifact.Name),
			)
		}
		if _, exists := filenames[artifact.FileName]; exists {
			return apperrors.InvalidRequest(
				fmt.Sprintf("Duplicate artifact destination %q.", artifact.FileName),
			)
		}

		names[artifact.Name] = struct{}{}
		filenames[artifact.FileName] = struct{}{}
	}

	return nil
}

func validateArtifact(artifact models.AgentArtifactRequirement) error {
	switch {
	case !validArtifactText(artifact.Name):
		return apperrors.InvalidRequest("Artifact name must be nonblank and at most 4096 bytes.")
	case !validArtifactFilename(artifact.FileName):
		return apperrors.InvalidRequest(
			fmt.Sprintf("Artifact %q must have a safe relative filename.", artifact.Name),
		)
	case artifact.MediaType != "" && !validArtifactText(artifact.MediaType):
		return apperrors.InvalidRequest(
			fmt.Sprintf("Artifact %q media type must be nonblank and at most 4096 bytes.", artifact.Name),
		)
	default:
		return nil
	}
}

func validArtifactText(value string) bool {
	return strings.TrimSpace(value) != "" && len(value) <= maxArtifactTextBytes
}

func validArtifactFilename(name string) bool {
	return validArtifactText(name) &&
		name != "." &&
		fs.ValidPath(name) &&
		!strings.ContainsAny(name, "\\\x00")
}
