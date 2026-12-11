package artifacts

import "github.com/axernel-labs/axernel/supervisor/internal/models"

type ArtifactVerifier interface {
	VerifyArtifacts(runID string, requirements []models.ArtifactRequirement) (
		verified []models.VerifiedArtifact,
		problems []string,
		err error,
	)
}
