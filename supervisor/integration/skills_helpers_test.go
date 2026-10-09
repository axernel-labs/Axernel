//go:build integration

package integration

import (
	"archive/zip"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func packageSkillFixture() string {
	GinkgoHelper()
	archivePath := filepath.Join(GinkgoT().TempDir(), "review.zip")
	file, err := os.Create(archivePath)
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()
	archive := zip.NewWriter(file)
	Expect(archive.AddFS(os.DirFS("fixtures/skills"))).To(Succeed())
	Expect(archive.Close()).To(Succeed())
	Expect(file.Close()).To(Succeed())
	return archivePath
}

// Read only this run's audit records, so saved conversation history cannot satisfy these checks.
func expectSkillFileReads(ctx SpecContext, supervisor *sandbox, runID string) {
	GinkgoHelper()
	stream, err := supervisor.client.StreamAudit(ctx, runID, 0)
	Expect(err).NotTo(HaveOccurred())
	defer stream.Close()
	var readResults []string
	for _, record := range collectStream(stream) {
		if record.Type == "tool.output" && record.ToolName == "read" {
			Expect(record.GetStatus()).To(Equal("succeeded"))
			readResults = append(readResults, record.Payload.Text)
		}
	}
	Expect(readResults).To(HaveLen(2))
	Expect(readResults[0]).To(ContainSubstring("Read checklist.md in this skill directory"))
	Expect(readResults[1]).To(ContainSubstring("Check error handling and verify the relevant tests."))
}
