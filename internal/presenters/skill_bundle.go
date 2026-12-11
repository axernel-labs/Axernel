package presenters

import (
	"fmt"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentSkillBundle(bundle models.SkillBundle) (api.SkillBundle, error) {
	if bundle.CurrentVersion == nil {
		return api.SkillBundle{}, fmt.Errorf("skill bundle %s has no loaded current version", bundle.ID)
	}

	return api.SkillBundle{
		Id:             bundle.ID,
		OrgId:          bundle.OrgID,
		Name:           bundle.Name,
		Description:    bundle.Description,
		CurrentVersion: presentSkillBundleVersion(*bundle.CurrentVersion),
		CreatedAt:      bundle.CreatedAt,
		UpdatedAt:      bundle.UpdatedAt,
	}, nil
}

func PresentSkillBundleList(result *stores.PaginatedResult[models.SkillBundle]) (api.SkillBundleList, error) {
	items := make([]api.SkillBundle, 0, len(result.Items))
	for _, bundle := range result.Items {
		item, err := PresentSkillBundle(bundle)
		if err != nil {
			return api.SkillBundleList{}, err
		}
		items = append(items, item)
	}

	return api.SkillBundleList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}, nil
}

func PresentSkillBundleVersionList(
	result *stores.PaginatedResult[models.SkillBundleVersion],
) api.SkillBundleVersionList {
	items := make([]api.SkillBundleVersion, 0, len(result.Items))
	for _, version := range result.Items {
		items = append(items, presentSkillBundleVersion(version))
	}

	return api.SkillBundleVersionList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}

func presentSkillBundleVersion(version models.SkillBundleVersion) api.SkillBundleVersion {
	return api.SkillBundleVersion{
		Id:        version.ID,
		Version:   int32(version.Version),
		Source:    presentSkillBundleSource(version.Source),
		CreatedAt: version.CreatedAt,
	}
}

func presentSkillBundleSource(source models.SkillBundleSource) api.SkillBundleSource {
	result := api.SkillBundleSource{
		Type: api.SkillBundleSourceType(source.Type),
	}

	if source.Inline != nil {
		result.Inline = &api.InlineSkillSource{FileId: source.Inline.FileID}
	}
	if source.Archive != nil {
		result.Archive = &api.ArchiveSkillSource{FileId: source.Archive.FileID}
	}
	if source.GitHub != nil {
		result.Github = &api.GitHubSkillSource{
			Url: source.GitHub.URL,
			Ref: source.GitHub.Ref,
		}
		if source.GitHub.Path != "" {
			result.Github.Path = &source.GitHub.Path
		}
	}

	return result
}
