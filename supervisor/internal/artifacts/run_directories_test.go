package artifacts_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/axernel-labs/axernel/supervisor/internal/artifacts"
	"github.com/axernel-labs/axernel/supervisor/internal/models"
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

	Describe("discovering artifact files", func() {
		var directory string
		var policy models.DynamicArtifactPolicy

		BeforeEach(func() {
			Expect(directories.PrepareRoot()).To(Succeed())
			var err error
			directory, err = directories.Prepare(runID)
			Expect(err).NotTo(HaveOccurred())
			policy = models.DynamicArtifactPolicy{
				MaxFiles: new(int32(50)),
			}
		})

		writeFile := func(name string) {
			GinkgoHelper()
			file := filepath.Join(directory, name)
			Expect(os.MkdirAll(filepath.Dir(file), 0700)).To(Succeed())
			Expect(os.WriteFile(file, nil, 0600)).To(Succeed())
		}

		expectProblem := func(message string) {
			GinkgoHelper()
			files, problems, err := directories.DiscoverFiles(runID, policy)
			Expect(err).NotTo(HaveOccurred())
			Expect(files).To(BeEmpty())
			Expect(problems).To(ConsistOf(ContainSubstring(message)))
		}

		It("returns sorted paths from the current run only", func() {
			previous, err := directories.Prepare("run-1")
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(filepath.Join(previous, "old.txt"), nil, 0600)).To(Succeed())
			writeFile("frontend/index.html")
			writeFile("admin/index.html")
			writeFile(".gitignore")

			files, problems, err := directories.DiscoverFiles(runID, policy)

			Expect(err).NotTo(HaveOccurred())
			Expect(problems).To(BeEmpty())
			Expect(files).To(Equal([]string{
				".gitignore",
				"admin/index.html",
				"frontend/index.html",
			}))
		})

		It("allows empty directories when no files are required", func() {
			Expect(os.Mkdir(filepath.Join(directory, "empty"), 0700)).To(Succeed())

			files, problems, err := directories.DiscoverFiles(runID, policy)

			Expect(err).NotTo(HaveOccurred())
			Expect(problems).To(BeEmpty())
			Expect(files).To(BeEmpty())
		})

		It("checks the minimum across directories", func() {
			policy.MinFiles = 2
			writeFile("videos/intro.mp4")
			expectProblem("Expected at least 2 artifact files. Found 1.")
		})

		It("accepts exactly the limit across multiple batches", func() {
			for i := range 50 {
				writeFile(fmt.Sprintf("src/file-%d.ts", i))
			}

			files, problems, err := directories.DiscoverFiles(runID, policy)

			Expect(err).NotTo(HaveOccurred())
			Expect(problems).To(BeEmpty())
			Expect(files).To(HaveLen(50))
		})

		It("shares the limit across directories", func() {
			policy.MaxFiles = new(int32(1))
			writeFile("admin/index.html")
			writeFile("frontend/index.html")
			expectProblem("limit exceeded (maximum 1)")
		})

		DescribeTable("rejects symbolic links", func(target string) {
			writeFile("src/app.ts")
			Expect(os.Symlink(target, filepath.Join(directory, "link"))).To(Succeed())
			expectProblem("symbolic link")
		},
			Entry("to a file", "src/app.ts"),
			Entry("to a directory", "src"),
		)

		It("keeps the relative path and leaves the media type unset", func() {
			writeFile("videos/intro.mp4")
			verifier := artifacts.NewFilesystemVerifier(directories)

			files, problems, err := verifier.VerifyDynamicArtifacts(runID, policy)

			Expect(err).NotTo(HaveOccurred())
			Expect(problems).To(BeEmpty())
			Expect(files).To(Equal([]models.VerifiedArtifact{
				{Name: "videos/intro.mp4", FileName: "videos/intro.mp4"},
			}))
		})

		It("rejects named pipes without opening them", func() {
			Expect(syscall.Mkfifo(filepath.Join(directory, "pipe"), 0600)).To(Succeed())
			expectProblem("must be a regular file")
		})

		It("rejects backslashes in filenames", func() {
			writeFile(`src\app.ts`)
			expectProblem("Invalid artifact path")
		})

		It("stops at the directory depth limit", func() {
			deep := filepath.Join(directory, strings.Repeat("nested/", 33))
			Expect(os.MkdirAll(deep, 0700)).To(Succeed())
			expectProblem("maximum depth")
		})

		It("bounds traversal even when all directories are empty", func() {
			for i := range 1025 {
				Expect(os.Mkdir(filepath.Join(directory, fmt.Sprint(i)), 0700)).To(Succeed())
			}
			expectProblem("maximum of 1024 directories")
		})

		It("reports an unresolved limit as a supervisor error", func() {
			policy.MaxFiles = nil
			_, problems, err := directories.DiscoverFiles(runID, policy)
			Expect(err).To(HaveOccurred())
			Expect(problems).To(BeEmpty())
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
