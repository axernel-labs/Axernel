package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func PresentArtifact(artifact models.Artifact) api.Artifact {
	presented := api.Artifact{
		Id:        artifact.ID,
		RunId:     artifact.RunID,
		Name:      artifact.Name,
		Status:    presentArtifactStatus(artifact.Status),
		CreatedAt: artifact.CreatedAt,
	}
	if artifact.MediaType != "" {
		presented.MediaType = &artifact.MediaType
	}
	return presented
}

func presentArtifactStatus(status models.ArtifactStatus) api.ArtifactStatus {
	presented := api.ArtifactStatus{
		Phase:       string(status.Phase),
		Conditions:  presentArtifactConditions(status.Conditions),
		SizeBytes:   status.SizeBytes,
		PublishedAt: status.PublishedAt,
	}
	if status.SHA256 != "" {
		presented.Sha256 = &status.SHA256
	}
	return presented
}

func presentArtifactConditions(conditions []metav1.Condition) []api.ArtifactCondition {
	var presented []api.ArtifactCondition
	for _, condition := range conditions {
		converted := api.ArtifactCondition{
			Type:               condition.Type,
			Status:             string(condition.Status),
			LastTransitionTime: condition.LastTransitionTime.Time,
			Reason:             condition.Reason,
			Message:            condition.Message,
		}
		if condition.ObservedGeneration != 0 {
			converted.ObservedGeneration = &condition.ObservedGeneration
		}
		presented = append(presented, converted)
	}
	return presented
}
