package skills_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/skills"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("resolving session skills", func() {
	var directory, installationDirectory string
	var resolver *skills.Resolver
	var archive models.SkillArchive
	var sources []models.SkillSource

	BeforeEach(func() {
		directory = GinkgoT().TempDir()
		installationDirectory = filepath.Join(directory, ".axernel", "skills")
		resolver = skills.NewResolver(skills.PrepareSpec{
			HTTPClient: http.DefaultClient,
			Installation: skills.InstallSpec{
				InstallationDirectory: installationDirectory,
				OwnerUID:              os.Getuid(), OwnerGID: os.Getgid(),
			},
		})
		archive = writeArchive(filepath.Join(directory, "skills.zip"), []archiveEntry{
			{name: "review/SKILL.md", content: "---\nname: review\n---\n", mode: 0644},
		})
		sources = []models.SkillSource{{Archive: &archive}}
	})

	AfterEach(func() {
		staging, err := filepath.Glob(filepath.Join(directory, ".axernel", "skills-preparing-*"))
		Expect(err).NotTo(HaveOccurred())
		Expect(staging).To(BeEmpty())
	})

	It("publishes skills and returns their final directories", func() {
		paths, err := resolver.Resolve(context.Background(), sources, false)
		Expect(err).NotTo(HaveOccurred())
		Expect(paths).To(Equal([]string{filepath.Join(installationDirectory, "review")}))
		Expect(filepath.Join(paths[0], "SKILL.md")).To(BeAnExistingFile())
	})

	DescribeTable("reuses installed skills without reading the source again", func(resuming bool) {
		installed, err := resolver.Resolve(context.Background(), sources, false)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.Remove(archive.Path)).To(Succeed())
		paths, err := resolver.Resolve(context.Background(), sources, resuming)
		Expect(err).NotTo(HaveOccurred())
		Expect(paths).To(Equal(installed))
	}, Entry("launch retry", false), Entry("session resume", true))

	DescribeTable("does not create an installation when no skills are requested", func(resuming bool) {
		paths, err := resolver.Resolve(context.Background(), nil, resuming)
		Expect(err).NotTo(HaveOccurred())
		Expect(paths).To(BeEmpty())
		_, err = os.Stat(installationDirectory)
		Expect(os.IsNotExist(err)).To(BeTrue())
	}, Entry("fresh session", false), Entry("resumed session", true))

	It("reports missing installed skills on resume", func() {
		_, err := resolver.Resolve(context.Background(), sources, true)
		Expect(err).To(MatchError(skills.ErrInstalledSkillsMissing))
	})

	It("removes a partially installed set so preparation can be retried", func() {
		brokenArchive := writeArchive(filepath.Join(directory, "broken.zip"), []archiveEntry{
			{name: "a/SKILL.md", content: "---\nname: review\n---\n", mode: 0644},
			// Discovery succeeds, but the second destination exceeds filesystem name limits.
			{name: "b/SKILL.md", content: "---\nname: " + strings.Repeat("x", 256) + "\n---\n", mode: 0644},
		})
		_, err := resolver.Resolve(context.Background(), []models.SkillSource{{Archive: &brokenArchive}}, false)
		Expect(err).To(HaveOccurred())
		_, err = os.Stat(installationDirectory)
		Expect(os.IsNotExist(err)).To(BeTrue())
		staging, err := filepath.Glob(filepath.Join(directory, ".axernel", "skills-preparing-*"))
		Expect(err).NotTo(HaveOccurred())
		Expect(staging).To(BeEmpty())

		paths, err := resolver.Resolve(context.Background(), sources, false)
		Expect(err).NotTo(HaveOccurred())
		Expect(paths).To(Equal([]string{filepath.Join(installationDirectory, "review")}))
	})
})
