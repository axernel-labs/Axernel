package artifacts_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/artifacts"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestArtifacts(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Artifact Filesystem Verification")
}

var _ = Describe("verifying declared artifact files", func() {
	const runID = "run-1"
	var root string
	var directory string
	var verifier artifacts.ArtifactVerifier
	var report models.ArtifactRequirement
	BeforeEach(func() {
		root = GinkgoT().TempDir()
		directory = filepath.Join(root, runID)
		Expect(os.Mkdir(directory, 0700)).To(Succeed())
		verifier = artifacts.NewFilesystemVerifier(artifacts.NewRunDirectories(artifacts.RunDirectoriesSpec{Root: root}))
		report = models.ArtifactRequirement{Name: "report", FileName: "report.md", Required: true}
	})

	It("returns metadata for required and present optional files, excluding undeclared files", func() {
		Expect(os.Mkdir(filepath.Join(directory, "reports"), 0700)).To(Succeed())
		report.FileName = "reports/report.md"
		mediaType := "text/markdown"
		report.MediaType = &mediaType
		for _, name := range []string{report.FileName, "notes.txt", "unlisted.txt"} {
			Expect(os.WriteFile(filepath.Join(directory, name), []byte("content"), 0600)).To(Succeed())
		}
		verified, problems, err := verifier.VerifyArtifacts(runID, []models.ArtifactRequirement{
			report, {Name: "notes", FileName: "notes.txt"}, {Name: "optional", FileName: "missing.txt"},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(problems).To(BeEmpty())
		Expect(verified).To(Equal([]models.VerifiedArtifact{
			{Name: "report", FileName: "reports/report.md", MediaType: "text/markdown"},
			{Name: "notes", FileName: "notes.txt"},
		}))
	})

	It("reports missing required files and skips missing optional files", func() {
		verified, problems, err := verifier.VerifyArtifacts(runID, []models.ArtifactRequirement{
			report, {Name: "notes", FileName: "notes.txt"},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(verified).To(BeEmpty())
		Expect(problems).To(Equal([]string{`Required artifact "report" is missing at "report.md".`}))
	})

	It("reports missing required files when the run has no artifact directory", func() {
		verified, problems, err := verifier.VerifyArtifacts("run-without-directory", []models.ArtifactRequirement{report})
		Expect(err).NotTo(HaveOccurred())
		Expect(verified).To(BeEmpty())
		Expect(problems).To(Equal([]string{`Required artifact "report" is missing at "report.md".`}))
	})

	It("does not require a directory when no artifacts are declared", func() {
		verified, problems, err := verifier.VerifyArtifacts("run-without-directory", nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(verified).To(BeEmpty())
		Expect(problems).To(BeEmpty())
	})

	It("does not count a file an earlier run left in its own directory", func() {
		earlier := filepath.Join(root, "earlier-run")
		Expect(os.Mkdir(earlier, 0700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(earlier, report.FileName), []byte("earlier"), 0600)).To(Succeed())
		verified, problems, err := verifier.VerifyArtifacts(runID, []models.ArtifactRequirement{report})
		Expect(err).NotTo(HaveOccurred())
		Expect(verified).To(BeEmpty())
		Expect(problems).To(Equal([]string{`Required artifact "report" is missing at "report.md".`}))
	})

	It("rejects a directory in place of a regular file", func() {
		Expect(os.Mkdir(filepath.Join(directory, report.FileName), 0700)).To(Succeed())
		verified, problems, err := verifier.VerifyArtifacts(runID, []models.ArtifactRequirement{report})
		Expect(err).NotTo(HaveOccurred())
		Expect(verified).To(BeEmpty())
		Expect(problems).To(Equal([]string{`Artifact "report" at "report.md" must be a regular file.`}))
	})

	DescribeTable("rejects paths outside the configured directory",
		func(name string) {
			report.FileName = name
			verified, problems, err := verifier.VerifyArtifacts(runID, []models.ArtifactRequirement{report})
			Expect(err).NotTo(HaveOccurred())
			Expect(verified).To(BeEmpty())
			Expect(problems).To(Equal([]string{`Artifact "report" must use a relative path inside the artifact directory.`}))
		},
		Entry("parent traversal", "../report.md"),
		Entry("absolute path", "/tmp/report.md"),
	)

	It("rejects a symlink pointing outside the artifact directory", func() {
		outside := filepath.Join(GinkgoT().TempDir(), "report.md")
		Expect(os.WriteFile(outside, []byte("outside"), 0600)).To(Succeed())
		Expect(os.Symlink(outside, filepath.Join(directory, report.FileName))).To(Succeed())
		verified, problems, err := verifier.VerifyArtifacts(runID, []models.ArtifactRequirement{report})
		Expect(err).NotTo(HaveOccurred())
		Expect(verified).To(BeEmpty())
		Expect(problems).To(HaveLen(1))
		Expect(problems[0]).To(ContainSubstring(`Artifact "report"`))
	})

	It("rejects an escaping symlink in a parent directory", func() {
		outside := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(outside, "report.md"), []byte("outside"), 0600)).To(Succeed())
		relative, err := filepath.Rel(directory, outside)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.Symlink(relative, filepath.Join(directory, "reports"))).To(Succeed())
		report.FileName = "reports/report.md"
		verified, problems, err := verifier.VerifyArtifacts(runID, []models.ArtifactRequirement{report})
		Expect(err).NotTo(HaveOccurred())
		Expect(verified).To(BeEmpty())
		Expect(problems).To(HaveLen(1))
		Expect(problems[0]).To(ContainSubstring(`Artifact "report"`))
	})

	It("allows a relative symlink to a regular file inside the directory", func() {
		Expect(os.WriteFile(filepath.Join(directory, "actual.md"), nil, 0600)).To(Succeed())
		Expect(os.Symlink("actual.md", filepath.Join(directory, report.FileName))).To(Succeed())
		verified, problems, err := verifier.VerifyArtifacts(runID, []models.ArtifactRequirement{report})
		Expect(err).NotTo(HaveOccurred())
		Expect(problems).To(BeEmpty())
		Expect(verified).To(Equal([]models.VerifiedArtifact{{Name: "report", FileName: "report.md"}}))
	})

	It("returns feedback for a symlink loop", func() {
		Expect(os.Symlink(report.FileName, filepath.Join(directory, report.FileName))).To(Succeed())
		verified, problems, err := verifier.VerifyArtifacts(runID, []models.ArtifactRequirement{report})
		Expect(err).NotTo(HaveOccurred())
		Expect(verified).To(BeEmpty())
		Expect(problems).To(HaveLen(1))
		Expect(problems[0]).To(ContainSubstring(`Artifact "report"`))
	})

	It("returns feedback when filesystem permissions prevent inspection", func() {
		if os.Geteuid() == 0 {
			Skip("root bypasses directory permissions")
		}
		private := filepath.Join(directory, "private")
		Expect(os.Mkdir(private, 0700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(private, "report.md"), nil, 0600)).To(Succeed())
		Expect(os.Chmod(private, 0)).To(Succeed())
		DeferCleanup(func() { Expect(os.Chmod(private, 0700)).To(Succeed()) })
		report.FileName = "private/report.md"
		verified, problems, err := verifier.VerifyArtifacts(runID, []models.ArtifactRequirement{report})
		Expect(err).NotTo(HaveOccurred())
		Expect(verified).To(BeEmpty())
		Expect(problems).To(HaveLen(1))
		Expect(problems[0]).To(ContainSubstring("permission denied"))
	})

	It("returns a filesystem error when the run's artifact directory is not a directory", func() {
		Expect(os.WriteFile(filepath.Join(root, "file-run"), nil, 0600)).To(Succeed())
		_, _, err := verifier.VerifyArtifacts("file-run", []models.ArtifactRequirement{report})
		Expect(err).To(MatchError(ContainSubstring("open artifact directory")))
	})
})
