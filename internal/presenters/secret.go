package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentSecret(secret models.ProjectSecret) api.Secret {
	return api.Secret{
		Id:             secret.ID,
		ProjectId:      secret.ProjectID,
		Name:           secret.Name,
		Description:    secret.Description,
		CurrentVersion: PresentSecretVersion(*secret.CurrentVersion),
		CreatedAt:      secret.CreatedAt,
		UpdatedAt:      secret.UpdatedAt,
	}
}

func PresentSecretList(result *stores.PaginatedResult[models.ProjectSecret]) api.SecretList {
	items := make([]api.Secret, 0, len(result.Items))
	for _, secret := range result.Items {
		items = append(items, PresentSecret(secret))
	}

	return api.SecretList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}

func PresentSecretVersion(version models.ProjectSecretVersion) api.SecretVersion {
	return api.SecretVersion{
		Id:        version.ID,
		Version:   int32(version.Version),
		Keys:      version.Keys,
		CreatedAt: version.CreatedAt,
	}
}

func PresentSecretVersionList(
	result *stores.PaginatedResult[models.ProjectSecretVersion],
) api.SecretVersionList {
	items := make([]api.SecretVersion, 0, len(result.Items))
	for _, version := range result.Items {
		items = append(items, PresentSecretVersion(version))
	}

	return api.SecretVersionList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}
