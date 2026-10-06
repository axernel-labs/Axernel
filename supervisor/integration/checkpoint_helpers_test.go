//go:build integration

package integration

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// readCheckpointFiles reads regular files without extracting the archive to disk.
func readCheckpointFiles(contents []byte) (map[string][]byte, error) {
	compressed, err := gzip.NewReader(bytes.NewReader(contents))
	if err != nil {
		return nil, fmt.Errorf("open checkpoint gzip: %w", err)
	}
	defer compressed.Close()

	files := make(map[string][]byte)
	archive := tar.NewReader(compressed)
	for {
		header, err := archive.Next()
		if err == io.EOF {
			return files, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read checkpoint entry: %w", err)
		}
		if !header.FileInfo().Mode().IsRegular() {
			continue
		}
		contents, err := io.ReadAll(archive)
		if err != nil {
			return nil, fmt.Errorf("read checkpoint file %s: %w", header.Name, err)
		}
		files[header.Name] = contents
	}
}

func downloadCheckpoint(ctx SpecContext, supervisor *sandbox, runID string) []byte {
	GinkgoHelper()
	response, err := supervisor.RequestCheckpoint(ctx, runID, supervisor.token)
	Expect(err).NotTo(HaveOccurred())
	defer response.Body.Close()
	Expect(response.StatusCode).To(Equal(http.StatusOK))

	contents, err := io.ReadAll(response.Body)
	Expect(err).NotTo(HaveOccurred())
	return contents
}
