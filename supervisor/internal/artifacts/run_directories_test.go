package artifacts_test

import (
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/artifacts"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("run artifact directories", func() {
	const runID = "run-2"

	var root string
	var directories *artifacts.RunDirectories

	BeforeEach(func() {
		root = filepath.Join(GinkgoT().TempDir(), "artifacts")
		directories = artifacts.NewRunDirectories(artifacts.RunDirectoriesSpec{
			Root: root, OwnerUID: os.Getuid(), OwnerGID: os.Getgid(),
		})
	})

	It("keeps files when preparing another attempt for the same run", func() {
		Expect(directories.PrepareRoot()).To(Succeed())
		directory, err := directories.Prepare(runID)
		Expect(err).NotTo(HaveOccurred())
		Expect(directory).To(Equal(filepath.Join(root, runID)))
		notes := filepath.Join(directory, "notes.md")
		Expect(os.WriteFile(notes, []byte("notes from attempt 1"), 0600)).To(Succeed())

		retryDirectory, err := directories.Prepare(runID)

		Expect(err).NotTo(HaveOccurred())
		Expect(retryDirectory).To(Equal(directory))
		content, err := os.ReadFile(notes)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(content)).To(Equal("notes from attempt 1"))
	})

	It("rejects a run ID that resolves to the shared root", func() {
		Expect(os.Mkdir(root, 0755)).To(Succeed())
		_, err := directories.Prepare(".")
		Expect(err).To(MatchError(ContainSubstring("invalid artifact directory name")))
	})

	It("rejects a symbolic link at the artifact root during startup", func() {
		Expect(os.Symlink(GinkgoT().TempDir(), root)).To(Succeed())
		Expect(directories.PrepareRoot()).To(MatchError(ContainSubstring("must be a directory")))
	})

	It("rejects a run directory linked to an earlier run", func() {
		earlier := filepath.Join(root, "run-1")
		Expect(os.MkdirAll(earlier, 0755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(earlier, "notes.md"), nil, 0600)).To(Succeed())
		Expect(os.Symlink("run-1", filepath.Join(root, runID))).To(Succeed())

		_, err := directories.Prepare(runID)
		Expect(err).To(MatchError(ContainSubstring("must be a directory")))

		verifier := artifacts.NewFilesystemVerifier(directories)
		_, _, err = verifier.VerifyArtifacts(runID, []models.ArtifactRequirement{
			{Name: "notes", FileName: "notes.md", Required: true},
		})
		Expect(err).To(MatchError(ContainSubstring("must be a directory")))
	})
})
