package skills_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/skills"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestSkills(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Skill Discovery")
}

var _ = Describe("discovering skills", func() {
	var directory string

	BeforeEach(func() {
		directory = GinkgoT().TempDir()
	})

	writeSkill := func(path, contents string) {
		Expect(os.MkdirAll(path, 0755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(path, "SKILL.md"), []byte(contents), 0644)).To(Succeed())
	}

	It("discovers a skill at the source root using its metadata name", func() {
		writeSkill(directory, "---\nname: review\ndescription: Review code.\n---\nInstructions.\n")
		found, err := skills.Discover(directory, ".")
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(Equal([]skills.DiscoveredSkill{{Name: "review", SourceRoot: directory, RelativeDirectory: "."}}))
	})

	It("discovers nested skills in deterministic order and skips Git metadata", func() {
		review := filepath.Join(directory, "skills", "review")
		testing := filepath.Join(directory, "skills", "testing")
		writeSkill(testing, "---\nname: testing\n---\n")
		writeSkill(review, "---\nname: review\n---\n")
		writeSkill(filepath.Join(directory, ".git"), "not a skill")
		found, err := skills.Discover(directory, ".")
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(Equal([]skills.DiscoveredSkill{
			{Name: "review", SourceRoot: directory, RelativeDirectory: "skills/review"},
			{Name: "testing", SourceRoot: directory, RelativeDirectory: "skills/testing"},
		}))
	})

	It("rejects duplicate metadata names", func() {
		writeSkill(filepath.Join(directory, "first"), "---\nname: review\n---\n")
		writeSkill(filepath.Join(directory, "second"), "---\nname: review\n---\n")
		_, err := skills.Discover(directory, ".")
		Expect(err).To(MatchError(ContainSubstring(`duplicate skill "review"`)))
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
	})

	DescribeTable("rejects invalid metadata",
		func(contents string) {
			writeSkill(directory, contents)
			_, err := skills.Discover(directory, ".")
			Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
		},
		Entry("missing frontmatter", "Instructions only.\n"),
		Entry("unclosed frontmatter", "---\nname: review\n"),
		Entry("malformed YAML", "---\nname: [\n---\n"),
		Entry("missing name", "---\ndescription: Review code.\n---\n"),
		Entry("blank name", "---\nname: '  '\n---\n"),
	)

	It("accepts CRLF frontmatter", func() {
		writeSkill(directory, "---\r\nname: review\r\n---\r\nInstructions.\r\n")
		found, err := skills.Discover(directory, ".")
		Expect(err).NotTo(HaveOccurred())
		Expect(found[0].Name).To(Equal("review"))
	})

	It("reports a source with no skills", func() {
		_, err := skills.Discover(directory, ".")
		Expect(err).To(MatchError(ContainSubstring("no skills found")))
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
	})

	It("reports a missing source directory", func() {
		_, err := skills.Discover(filepath.Join(directory, "missing"), ".")
		Expect(errors.Is(err, os.ErrNotExist)).To(BeTrue())
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeFalse())
	})

	It("rejects an absolute symlinked SKILL.md", func() {
		target := filepath.Join(directory, "outside.md")
		Expect(os.WriteFile(target, []byte("---\nname: review\n---\n"), 0644)).To(Succeed())
		Expect(os.Symlink(target, filepath.Join(directory, "SKILL.md"))).To(Succeed())
		_, err := skills.Discover(directory, ".")
		Expect(err).To(MatchError(ContainSubstring("target must stay inside the source root")))
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
	})
})
