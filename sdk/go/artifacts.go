package axernel

import (
	"context"
	"errors"
	"io"
	"net/url"
	"os"

	"github.com/axernel-labs/axernel/sdk/go/api"
)

// Artifact is a file that a run saved.
type Artifact struct {
	ID           string
	Name         string
	RelativePath string
	SizeBytes    int64
	MediaType    string

	runs *Runs
}

// Download returns the artifact's content. The caller must close it.
func (a *Artifact) Download(ctx context.Context) (io.ReadCloser, error) {
	path := "/api/v1/projects/" + url.PathEscape(a.runs.projectID) + "/artifacts/" + url.PathEscape(a.ID) + "/content"
	return download(ctx, a.runs.api, path)
}

func (a *Artifact) DownloadTo(ctx context.Context, path string) error {
	content, err := a.Download(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = content.Close() }()

	return saveDownload(path, content)
}

func (r *Run) DownloadArtifactsZIP(ctx context.Context) (io.ReadCloser, error) {
	return download(ctx, r.runs.api, r.path()+"/artifacts.zip")
}

func (r *Run) DownloadArtifactsZIPTo(ctx context.Context, path string) error {
	archive, err := r.DownloadArtifactsZIP(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = archive.Close() }()

	return saveDownload(path, archive)
}

func saveDownload(path string, content io.Reader) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(file, content)
	if err := errors.Join(copyErr, file.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}

func (r *Runs) newArtifacts(artifacts []api.RunArtifact) []*Artifact {
	result := make([]*Artifact, 0, len(artifacts))
	for _, artifact := range artifacts {
		result = append(result, &Artifact{
			ID:           artifact.ArtifactId,
			Name:         artifact.Name,
			RelativePath: artifact.RelativePath,
			SizeBytes:    artifact.SizeBytes,
			MediaType:    artifact.GetMediaType(),
			runs:         r,
		})
	}
	return result
}
