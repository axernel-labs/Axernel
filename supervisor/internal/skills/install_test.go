package skills_test

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/skills"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("installing skills", func() {
	var source string
	var spec skills.InstallSpec
	BeforeEach(func() {
		directory := GinkgoT().TempDir()
		source = filepath.Join(directory, "source")
		Expect(os.MkdirAll(filepath.Join(source, "scripts"), 0755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(source, "SKILL.md"), []byte("---\nname: review\n---\n"), 0644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(source, "scripts/check.sh"), []byte("#!/bin/sh\nexit 0\n"), 0755)).To(Succeed())
		spec = skills.InstallSpec{
			InstallationDirectory: filepath.Join(directory, "installed"),
			OwnerUID:              os.Getuid(),
			OwnerGID:              os.Getgid(),
		}
	})

	It("copies supporting files and preserves executable permissions", func() {
		paths, err := skills.Install([]skills.DiscoveredSkill{{Name: "review", SourceRoot: source, RelativeDirectory: "."}}, spec)
		Expect(err).NotTo(HaveOccurred())
		destination := filepath.Join(spec.InstallationDirectory, "review")
		Expect(paths).To(Equal([]string{destination}))
		contents, err := os.ReadFile(filepath.Join(destination, "scripts/check.sh"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(contents)).To(Equal("#!/bin/sh\nexit 0\n"))
		for path, mode := range map[string]os.FileMode{".": 0755, "scripts": 0755, "SKILL.md": 0644, "scripts/check.sh": 0755} {
			info, err := os.Stat(filepath.Join(destination, path))
			Expect(err).NotTo(HaveOccurred())
			Expect(info.Mode().Perm()).To(Equal(mode))
		}
	})

	It("returns a typed error and leaves an existing installation untouched", func() {
		selected := []skills.DiscoveredSkill{{Name: "review", SourceRoot: source, RelativeDirectory: "."}}
		_, err := skills.Install(selected, spec)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(source, "SKILL.md"), []byte("changed"), 0644)).To(Succeed())
		_, err = skills.Install(selected, spec)
		var installed *skills.SkillAlreadyInstalledError
		Expect(errors.As(err, &installed)).To(BeTrue())
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeFalse())
		Expect(installed.Name).To(Equal("review"))
		Expect(installed.Directory).To(Equal(filepath.Join(spec.InstallationDirectory, "review")))
		contents, err := os.ReadFile(filepath.Join(installed.Directory, "SKILL.md"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(contents)).To(Equal("---\nname: review\n---\n"))
	})

	It("rejects duplicate names before copying any skills", func() {
		_, err := skills.Install([]skills.DiscoveredSkill{
			{Name: "review", SourceRoot: source, RelativeDirectory: "."}, {Name: "review", SourceRoot: source, RelativeDirectory: "."},
		}, spec)
		Expect(err).To(MatchError(ContainSubstring("duplicate skill")))
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
		Expect(spec.InstallationDirectory).NotTo(BeAnExistingFile())
	})

	DescribeTable(
		"rejects unsafe destination names",
		func(name string) {
			_, err := skills.Install([]skills.DiscoveredSkill{{Name: name, SourceRoot: source, RelativeDirectory: "."}}, spec)
			Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
		},
		Entry("empty", ""),
		Entry("current directory", "."),
		Entry("parent", ".."),
		Entry(
			"escaping",
			"../review",
		),
		Entry("absolute", "/review"),
		Entry("nested", "skills/review"),
		Entry("backslash", `skills\review`),
	)

	It("removes a partial installation when a directory symlink is encountered", func() {
		Expect(os.Symlink("scripts", filepath.Join(source, "z-link"))).To(Succeed())
		_, err := skills.Install([]skills.DiscoveredSkill{{Name: "review", SourceRoot: source, RelativeDirectory: "."}}, spec)
		Expect(err).To(MatchError(ContainSubstring("directory links are not supported")))
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
		Expect(filepath.Join(spec.InstallationDirectory, "review")).NotTo(BeAnExistingFile())
	})
})
