package agent

import (
	"fmt"
	"io/fs"
	"strings"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
)

const maxArtifactTextBytes = 4096

func (v *agentValidator) validateArtifacts(spec models.AgentSpec) error {
	if spec.DynamicArtifacts == nil {
		if len(spec.Artifacts) > int(v.maxArtifactsPerRun) {
			return v.artifactLimitExceeded()
		}

		return validateDeclaredArtifacts(spec.Artifacts)
	}

	if len(spec.Artifacts) > 0 {
		return apperrors.InvalidRequest("Choose either declared or dynamic artifacts.")
	}

	policy := spec.DynamicArtifacts

	if policy.MinFiles > v.maxArtifactsPerRun {
		return v.artifactLimitExceeded()
	}

	if policy.MaxFiles != nil && *policy.MaxFiles > v.maxArtifactsPerRun {
		return v.artifactLimitExceeded()
	}

	return validateDynamicArtifacts(*policy)
}

func (v *agentValidator) artifactLimitExceeded() error {
	return apperrors.InvalidRequest(
		fmt.Sprintf("An agent can produce at most %d artifacts per run.", v.maxArtifactsPerRun),
	)
}

func validateDeclaredArtifacts(artifacts []models.AgentArtifactRequirement) error {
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

func validateDynamicArtifacts(policy models.DynamicArtifactPolicy) error {
	if policy.MinFiles < 0 {
		return apperrors.InvalidRequest("Minimum file count cannot be negative.")
	}

	if policy.MaxFiles != nil {
		if *policy.MaxFiles < 1 {
			return apperrors.InvalidRequest("Maximum file count must be positive.")
		}

		if policy.MinFiles > *policy.MaxFiles {
			return apperrors.InvalidRequest("Minimum file count cannot exceed maximum file count.")
		}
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
