package skills_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/skills"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("installed skill ownership", func() {
	It("assigns every installed entry to the runner", func() {
		if os.Geteuid() != 0 {
			Skip("requires root to assign runner ownership")
		}
		directory := GinkgoT().TempDir()
		source := filepath.Join(directory, "source")
		Expect(os.MkdirAll(filepath.Join(source, "references"), 0755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(source, "SKILL.md"), []byte("---\nname: review\n---\n"), 0644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(source, "references/guide.md"), []byte("Guide"), 0644)).To(Succeed())
		spec := skills.InstallSpec{InstallationDirectory: filepath.Join(directory, "installed"), OwnerUID: 10001, OwnerGID: 10001}
		_, err := skills.Install([]skills.DiscoveredSkill{{Name: "review", SourceRoot: source, RelativeDirectory: "."}}, spec)
		Expect(err).NotTo(HaveOccurred())
		Expect(filepath.WalkDir(spec.InstallationDirectory, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := entry.Info()
			Expect(err).NotTo(HaveOccurred())
			stat := info.Sys().(*syscall.Stat_t)
			Expect(stat.Uid).To(Equal(uint32(10001)), path)
			Expect(stat.Gid).To(Equal(uint32(10001)), path)
			return nil
		})).To(Succeed())
	})
})
