package artifacts

import "github.com/Stackdome/Axernel-Strands/supervisor/internal/models"

type ArtifactVerifier interface {
	VerifyArtifacts(runID string, requirements []models.ArtifactRequirement) (
		verified []models.VerifiedArtifact,
		problems []string,
		err error,
	)
}
