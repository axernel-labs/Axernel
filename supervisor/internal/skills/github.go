package skills

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/google/go-github/v84/github"
)

type githubRepository struct {
	Owner string
	Name  string
}

// DownloadGitHubArchive saves a public repository tarball in caller-owned staging.
// The caller supplies an unauthenticated client and removes staging on failure.
func DownloadGitHubArchive(ctx context.Context, httpClient *http.Client, source models.GitSkillSource, destination string) error {
	repository, err := parseGitHubRepository(source.URL)
	if err != nil {
		return err
	}

	client := github.NewClient(httpClient)
	archiveURL, response, err := client.Repositories.GetArchiveLink(
		ctx, repository.Owner, repository.Name, github.Tarball,
		&github.RepositoryContentGetOptions{Ref: source.Ref},
		0, // Return the download redirect without following it.
	)
	if err != nil {
		if response != nil && response.StatusCode == http.StatusNotFound {
			return githubSkillSourceNotFound(source, err)
		}

		return fmt.Errorf("get GitHub skill archive: %w", err)
	}
	return downloadArchive(ctx, httpClient, source, archiveURL.String(), destination)
}

func parseGitHubRepository(repositoryURL string) (githubRepository, error) {
	endpoint, err := transport.NewEndpoint(repositoryURL)
	if err != nil {
		return githubRepository{}, fmt.Errorf("parse repository URL: %w", err)
	}
	host := strings.ToLower(endpoint.Host)
	if host != "github.com" && host != "www.github.com" {
		return githubRepository{}, fmt.Errorf("skill repository must be hosted on GitHub")
	}
	if endpoint.Protocol != "https" && endpoint.Protocol != "ssh" {
		return githubRepository{}, fmt.Errorf("use an HTTPS or SSH-style GitHub repository URL")
	}
	if endpoint.Password != "" || (endpoint.User != "" && (endpoint.Protocol != "ssh" || endpoint.User != "git")) {
		return githubRepository{}, fmt.Errorf("repository URL must not contain authentication credentials")
	}

	path := strings.TrimSuffix(strings.Trim(endpoint.Path, "/"), ".git")
	owner, name, found := strings.Cut(path, "/")
	if !found || owner == "" || name == "" || strings.ContainsAny(name, "/?#") || strings.ContainsAny(owner, "?#") {
		return githubRepository{}, fmt.Errorf("expected a GitHub repository URL with owner and repository")
	}
	return githubRepository{Owner: owner, Name: name}, nil
}

func downloadArchive(
	ctx context.Context,
	client *http.Client,
	source models.GitSkillSource,
	archiveURL string,
	destination string,
) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, archiveURL, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("download skill archive: %w", err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return githubSkillSourceNotFound(
			source,
			fmt.Errorf("download skill archive: HTTP %d", response.StatusCode),
		)
	default:
		return fmt.Errorf("download skill archive: HTTP %d", response.StatusCode)
	}

	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("create staged skill archive: %w", err)
	}
	_, copyErr := io.Copy(file, response.Body)
	return errors.Join(copyErr, file.Close())
}

func githubSkillSourceNotFound(source models.GitSkillSource, cause error) error {
	return fmt.Errorf(
		"%w: GitHub repository %q at ref %q was not found or is not publicly accessible: %w",
		ErrInvalidSkillSource,
		source.URL,
		source.Ref,
		cause,
	)
}
