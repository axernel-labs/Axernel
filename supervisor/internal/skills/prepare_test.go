package skills_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/skills"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("preparing skills", func() {
	var directory, temporaryDirectory string
	var spec skills.PrepareSpec
	var archive models.SkillArchive

	BeforeEach(func() {
		directory = GinkgoT().TempDir()
		temporaryDirectory = filepath.Join(directory, "temporary")
		Expect(os.Mkdir(temporaryDirectory, 0700)).To(Succeed())
		GinkgoT().Setenv("TMPDIR", temporaryDirectory)
		spec = skills.PrepareSpec{
			HTTPClient: http.DefaultClient,
			Installation: skills.InstallSpec{
				InstallationDirectory: filepath.Join(directory, "installed"),
				OwnerUID:              os.Getuid(), OwnerGID: os.Getgid(),
			},
		}
		archive = writeArchive(filepath.Join(directory, "skills.zip"), []archiveEntry{
			{name: "bundle/review/SKILL.md", content: "---\nname: review\n---\n", mode: 0644},
		})
	})

	AfterEach(func() {
		entries, err := os.ReadDir(temporaryDirectory)
		Expect(err).NotTo(HaveOccurred())
		Expect(entries).To(BeEmpty(), "staging must be removed on success and failure")
	})

	It("extracts, discovers, and installs an archive", func() {
		paths, err := skills.Prepare(context.Background(), []models.SkillSource{{Archive: &archive}}, spec)
		Expect(err).NotTo(HaveOccurred())
		Expect(paths).To(Equal([]string{filepath.Join(spec.Installation.InstallationDirectory, "review")}))
		Expect(filepath.Join(paths[0], "SKILL.md")).To(BeAnExistingFile())
		Expect(archive.Path).To(BeAnExistingFile(), "the backend-staged archive remains owned by the caller")
	})

	It("does nothing when no skills are requested", func() {
		paths, err := skills.Prepare(context.Background(), nil, spec)
		Expect(err).NotTo(HaveOccurred())
		Expect(paths).To(BeEmpty())
		Expect(spec.Installation.InstallationDirectory).NotTo(BeAnExistingFile())
	})

	It("rejects duplicate names across sources before installation", func() {
		_, err := skills.Prepare(context.Background(), []models.SkillSource{{Archive: &archive}, {Archive: &archive}}, spec)
		Expect(err).To(MatchError(ContainSubstring("duplicate skill")))
		Expect(spec.Installation.InstallationDirectory).NotTo(BeAnExistingFile())
	})

	It("preserves the typed already-installed error", func() {
		sources := []models.SkillSource{{Archive: &archive}}
		_, err := skills.Prepare(context.Background(), sources, spec)
		Expect(err).NotTo(HaveOccurred())
		_, err = skills.Prepare(context.Background(), sources, spec)
		var installed *skills.SkillAlreadyInstalledError
		Expect(errors.As(err, &installed)).To(BeTrue())
		Expect(installed.Name).To(Equal("review"))
	})

	It("removes staging when extraction fails", func() {
		archive.SHA256 = "incorrect"
		_, err := skills.Prepare(context.Background(), []models.SkillSource{{Archive: &archive}}, spec)
		Expect(err).To(MatchError(ContainSubstring("SHA-256 does not match")))
	})

	Context("with a GitHub source", func() {
		var source models.GitSkillSource
		BeforeEach(func() {
			tarball := writeArchive(filepath.Join(directory, "github.tar.gz"), []archiveEntry{
				{name: "acme-skills-abc123/skills/review/SKILL.md", content: "---\nname: review\n---\n", mode: 0644},
				{name: "acme-skills-abc123/README.md", content: "Repository", mode: 0644},
			})
			contents, err := os.ReadFile(tarball.Path)
			Expect(err).NotTo(HaveOccurred())
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/download" {
					_, _ = w.Write(contents)
					return
				}
				http.Redirect(w, r, "http://"+r.Host+"/download", http.StatusFound)
			}))
			DeferCleanup(server.Close)
			serverURL, err := url.Parse(server.URL)
			Expect(err).NotTo(HaveOccurred())
			spec.HTTPClient = &http.Client{
				Transport: githubTestTransport{serverURL: serverURL, transport: server.Client().Transport},
			}
			source = models.GitSkillSource{URL: "https://github.com/acme/skills", Ref: "main"}
		})

		DescribeTable("installs from the selected repository directory", func(path string) {
			source.Path = path
			paths, err := skills.Prepare(context.Background(), []models.SkillSource{{Git: &source}}, spec)
			Expect(err).NotTo(HaveOccurred())
			Expect(paths).To(Equal([]string{filepath.Join(spec.Installation.InstallationDirectory, "review")}))
			Expect(filepath.Join(paths[0], "SKILL.md")).To(BeAnExistingFile())
		}, Entry("repository root", ""), Entry("subdirectory", "skills"))

		DescribeTable("rejects invalid repository subdirectories", func(path string) {
			source.Path = path
			_, err := skills.Prepare(context.Background(), []models.SkillSource{{Git: &source}}, spec)
			Expect(err).To(HaveOccurred())
			Expect(spec.Installation.InstallationDirectory).NotTo(BeAnExistingFile())
		}, Entry("escaping", "../"), Entry("absolute", "/tmp"), Entry("missing", "missing"), Entry("file", "README.md"))
	})
})
