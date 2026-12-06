package skillbundle

import (
	"context"
	"path/filepath"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
	"github.com/go-git/go-git/v5/plumbing/transport"
)

type SkillBundleValidatorSpec struct {
	FilesStore stores.FileStore
}

type skillBundleValidator struct {
	filesStore stores.FileStore
}

func NewSkillBundleValidator(spec SkillBundleValidatorSpec) validator.SkillBundleValidator {
	return &skillBundleValidator{filesStore: spec.FilesStore}
}

func (v *skillBundleValidator) ValidateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return apperrors.InvalidRequest("Skill bundle name is required.")
	}
	return nil
}

func (v *skillBundleValidator) ValidateSource(
	ctx context.Context,
	orgID string,
	source validator.SkillBundleSourceInput,
) error {
	if err := validateSourceSelection(source); err != nil {
		return err
	}

	switch source.Type {
	case models.SkillBundleSourceInline:
		if source.Inline == nil {
			return apperrors.InvalidRequest("Inline source content is required.")
		}
		return validateInlineSource(*source.Inline)
	case models.SkillBundleSourceArchive:
		if source.Archive == nil {
			return apperrors.InvalidRequest("Archive source is required.")
		}
		return v.validateArchiveSource(ctx, orgID, *source.Archive)
	case models.SkillBundleSourceGitHub:
		if source.GitHub == nil {
			return apperrors.InvalidRequest("GitHub source is required.")
		}
		return validateGitHubSource(*source.GitHub)
	default:
		return apperrors.InvalidRequest("Skill bundle source type is unsupported.")
	}
}

func (v *skillBundleValidator) validateArchiveSource(
	ctx context.Context,
	orgID string,
	source models.ArchiveSkillSource,
) error {
	if strings.TrimSpace(source.FileID) == "" {
		return apperrors.InvalidRequest("Skill archive file ID is required.")
	}

	file, err := v.filesStore.Get(ctx, source.FileID)
	if err != nil {
		return err
	}
	if file.OrgID != orgID || file.ProjectID != nil {
		return apperrors.NotFound("Skill archive file not found.")
	}
	if !isSupportedSkillArchive(file.Name) {
		return apperrors.InvalidRequest("Skill archive must be a ZIP, tar.gz, or tgz file.")
	}

	return nil
}

func validateSourceSelection(source validator.SkillBundleSourceInput) error {
	var suppliedSources int
	if source.Inline != nil {
		suppliedSources++
	}
	if source.Archive != nil {
		suppliedSources++
	}
	if source.GitHub != nil {
		suppliedSources++
	}
	if suppliedSources != 1 {
		return apperrors.InvalidRequest("Provide exactly one skill bundle source.")
	}
	return nil
}

func validateInlineSource(source validator.InlineSkillSourceInput) error {
	if strings.TrimSpace(source.Content) == "" {
		return apperrors.InvalidRequest("Inline skill content is required.")
	}
	return nil
}

func validateGitHubSource(source models.GitHubSkillSource) error {
	if err := validateGitHubRepositoryURL(source.URL); err != nil {
		return err
	}
	if strings.TrimSpace(source.Ref) == "" {
		return apperrors.InvalidRequest("GitHub branch or tag is required.")
	}
	if source.Path != "" && !filepath.IsLocal(source.Path) {
		return apperrors.InvalidRequest("GitHub skill path must stay inside the repository.")
	}
	return nil
}

func validateGitHubRepositoryURL(repositoryURL string) error {
	endpoint, err := transport.NewEndpoint(repositoryURL)
	if err != nil {
		return apperrors.InvalidRequest("GitHub repository URL is invalid.")
	}

	host := strings.ToLower(endpoint.Host)
	if host != "github.com" && host != "www.github.com" {
		return apperrors.InvalidRequest("Skill repository must be hosted on GitHub.")
	}
	if endpoint.Protocol != "https" && endpoint.Protocol != "ssh" {
		return apperrors.InvalidRequest("Use an HTTPS or SSH-style GitHub repository URL.")
	}
	if endpoint.Password != "" || (endpoint.User != "" && (endpoint.Protocol != "ssh" || endpoint.User != "git")) {
		return apperrors.InvalidRequest("Repository URL must not contain authentication credentials.")
	}

	path := strings.TrimSuffix(strings.Trim(endpoint.Path, "/"), ".git")
	owner, name, found := strings.Cut(path, "/")
	if !found || owner == "" || name == "" || strings.ContainsAny(name, "/?#") || strings.ContainsAny(owner, "?#") {
		return apperrors.InvalidRequest("Expected a GitHub repository URL with owner and repository.")
	}
	return nil
}

func isSupportedSkillArchive(name string) bool {
	name = strings.ToLower(name)
	return strings.HasSuffix(name, ".zip") ||
		strings.HasSuffix(name, ".tar.gz") ||
		strings.HasSuffix(name, ".tgz")
}
