package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

func ConvertCreateSkillBundleRequest(request api.CreateSkillBundleRequest) services.CreateSkillBundleInput {
	return services.CreateSkillBundleInput{
		Name:        request.Name,
		Description: request.GetDescription(),
		Source:      convertSkillBundleSourceInput(request.Source),
	}
}

func ConvertUpdateSkillBundleRequest(request api.UpdateSkillBundleRequest) services.UpdateSkillBundleInput {
	return services.UpdateSkillBundleInput{
		Description: request.GetDescription(),
		Source:      convertSkillBundleSourceInput(request.Source),
	}
}

func convertSkillBundleSourceInput(source api.SkillBundleSourceInput) validator.SkillBundleSourceInput {
	result := validator.SkillBundleSourceInput{
		Type: models.SkillBundleSourceType(source.Type),
	}

	if source.Inline != nil {
		result.Inline = &validator.InlineSkillSourceInput{Content: source.Inline.Content}
	}
	if source.Archive != nil {
		result.Archive = &models.ArchiveSkillSource{FileID: source.Archive.FileId}
	}
	if source.Github != nil {
		result.GitHub = &models.GitHubSkillSource{
			URL:  source.Github.Url,
			Ref:  source.Github.Ref,
			Path: source.Github.GetPath(),
		}
	}

	return result
}
