package axernel

import (
	"context"
	"io"
	"net/url"

	api "github.com/axernel-labs/axernel/apis/backend"
)

// Artifact is a file that a run saved.
type Artifact struct {
	ID   string
	Name string

	runs *Runs
}

// Download returns the artifact's content. The caller must close it.
func (a *Artifact) Download(ctx context.Context) (io.ReadCloser, error) {
	path := "/api/v1/projects/" + url.PathEscape(a.runs.projectID) + "/artifacts/" + url.PathEscape(a.ID) + "/content"
	return download(ctx, a.runs.api, path)
}

func (r *Runs) newArtifacts(artifacts []api.RunArtifact) []*Artifact {
	result := make([]*Artifact, 0, len(artifacts))
	for _, artifact := range artifacts {
		result = append(result, &Artifact{ID: artifact.ArtifactId, Name: artifact.Name, runs: r})
	}
	return result
}
