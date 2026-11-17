package skills_test

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/skills"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type archiveEntry struct {
	name    string
	content string
	mode    os.FileMode
	link    string
}

// Build fixtures with the standard library, independently of the extractor.
func writeArchive(path string, entries []archiveEntry) models.SkillArchive {
	GinkgoHelper()
	file, err := os.Create(path)
	Expect(err).NotTo(HaveOccurred())
	if strings.HasSuffix(path, ".zip") {
		writer := zip.NewWriter(file)
		for _, entry := range entries {
			header := &zip.FileHeader{Name: entry.name}
			header.SetMode(entry.mode)
			output, err := writer.CreateHeader(header)
			Expect(err).NotTo(HaveOccurred())
			_, err = output.Write([]byte(entry.content))
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(writer.Close()).To(Succeed())
	} else {
		compressed := gzip.NewWriter(file)
		writer := tar.NewWriter(compressed)
		for _, entry := range entries {
			header := &tar.Header{
				Name:     entry.name,
				Mode:     int64(entry.mode.Perm()),
				Size:     int64(len(entry.content)),
				Typeflag: tar.TypeReg,
			}
			switch {
			case entry.mode.IsDir():
				header.Typeflag = tar.TypeDir
			case entry.mode&os.ModeSymlink != 0:
				header.Typeflag, header.Linkname = tar.TypeSymlink, entry.link
			case entry.link != "":
				header.Typeflag, header.Linkname = tar.TypeLink, entry.link
			case entry.mode&os.ModeNamedPipe != 0:
				header.Typeflag = tar.TypeFifo
			}
			Expect(writer.WriteHeader(header)).To(Succeed())
			_, err := writer.Write([]byte(entry.content))
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(writer.Close()).To(Succeed())
		Expect(compressed.Close()).To(Succeed())
	}
	Expect(file.Close()).To(Succeed())
	contents, err := os.ReadFile(path)
	Expect(err).NotTo(HaveOccurred())
	return models.SkillArchive{Path: path, SHA256: fmt.Sprintf("%x", sha256.Sum256(contents))}
}

var _ = Describe("extracting skill archives", func() {
	var directory, destination string
	BeforeEach(func() {
		directory = GinkgoT().TempDir()
		destination = filepath.Join(directory, "staging")
		Expect(os.Mkdir(destination, 0700)).To(Succeed())
	})

	DescribeTable("extracts skills and preserves script executability",
		func(extension string) {
			source := writeArchive(filepath.Join(directory, "skills"+extension), []archiveEntry{
				{name: "bundle/review/", mode: os.ModeDir | 0755},
				{name: "bundle/review/SKILL.md", content: "---\nname: review\n---\nReview code.\n", mode: 0644},
				{name: "bundle/review/scripts/check.sh", content: "#!/bin/sh\nexit 0\n", mode: 0755},
			})
			Expect(skills.ExtractArchive(context.Background(), source, destination)).To(Succeed())
			found, err := skills.Discover(destination, ".")
			Expect(err).NotTo(HaveOccurred())
			Expect(found).To(Equal([]skills.DiscoveredSkill{
				{Name: "review", SourceRoot: destination, RelativeDirectory: "bundle/review"},
			}))
			contents, err := os.ReadFile(filepath.Join(filepath.Join(found[0].SourceRoot, found[0].RelativeDirectory), "scripts/check.sh"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(contents)).To(Equal("#!/bin/sh\nexit 0\n"))
			info, err := os.Stat(filepath.Join(filepath.Join(found[0].SourceRoot, found[0].RelativeDirectory), "scripts/check.sh"))
			Expect(err).NotTo(HaveOccurred())
			Expect(info.Mode().Perm()).To(Equal(os.FileMode(0755)))
		},
		Entry("ZIP", ".zip"), Entry("TAR.GZ", ".tar.gz"), Entry("TGZ", ".tgz"),
	)

	It("extracts without hash verification when the hash is omitted", func() {
		source := writeArchive(
			filepath.Join(directory, "skills.zip"),
			[]archiveEntry{{name: "file", content: "content", mode: 0644}},
		)
		source.SHA256 = ""
		Expect(skills.ExtractArchive(context.Background(), source, destination)).To(Succeed())
		contents, err := os.ReadFile(filepath.Join(destination, "file"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(contents)).To(Equal("content"))
	})

	It("rejects a mismatched hash before writing files", func() {
		source := writeArchive(
			filepath.Join(directory, "skills.zip"),
			[]archiveEntry{{name: "file", content: "content", mode: 0644}},
		)
		source.SHA256 = strings.Repeat("0", 64)
		err := skills.ExtractArchive(context.Background(), source, destination)
		Expect(err).To(MatchError(ContainSubstring("SHA-256 does not match")))
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
		entries, err := os.ReadDir(destination)
		Expect(err).NotTo(HaveOccurred())
		Expect(entries).To(BeEmpty())
	})

	It("classifies unsupported formats as invalid skill sources", func() {
		path := filepath.Join(directory, "skills.rar")
		Expect(os.WriteFile(path, []byte("unsupported"), 0600)).To(Succeed())
		err := skills.ExtractArchive(context.Background(), models.SkillArchive{Path: path}, destination)
		Expect(err).To(MatchError(ContainSubstring("unsupported skill archive format")))
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
	})

	It("leaves a missing archive as an ordinary filesystem error", func() {
		source := models.SkillArchive{Path: filepath.Join(directory, "missing.zip")}
		err := skills.ExtractArchive(context.Background(), source, destination)
		Expect(errors.Is(err, os.ErrNotExist)).To(BeTrue())
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeFalse())
	})

	It("leaves an unavailable staging directory as an ordinary filesystem error", func() {
		source := writeArchive(filepath.Join(directory, "skills.zip"), nil)
		err := skills.ExtractArchive(context.Background(), source, filepath.Join(directory, "missing"))
		Expect(errors.Is(err, os.ErrNotExist)).To(BeTrue())
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeFalse())
	})

	It("classifies corrupt ZIP archives as invalid skill sources", func() {
		path := filepath.Join(directory, "broken.zip")
		Expect(os.WriteFile(path, []byte("not a ZIP archive"), 0600)).To(Succeed())
		err := skills.ExtractArchive(context.Background(), models.SkillArchive{Path: path}, destination)
		Expect(err).To(HaveOccurred())
		Expect(err).To(MatchError(ContainSubstring("zip: not a valid zip file")))
		Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
	})

	DescribeTable("rejects escaping paths, links, and special files",
		func(extension string, entry archiveEntry) {
			source := writeArchive(filepath.Join(directory, "skills"+extension), []archiveEntry{entry})
			err := skills.ExtractArchive(context.Background(), source, destination)
			Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
			Expect(filepath.Join(directory, "escaped")).NotTo(BeAnExistingFile())
		},
		Entry("ZIP parent path", ".zip", archiveEntry{name: "../escaped", content: "bad", mode: 0644}),
		Entry("TAR parent path", ".tar.gz", archiveEntry{name: "../escaped", content: "bad", mode: 0644}),
		Entry("ZIP absolute path", ".zip", archiveEntry{name: "/escaped", content: "bad", mode: 0644}),
		Entry("TAR absolute path", ".tar.gz", archiveEntry{name: "/escaped", content: "bad", mode: 0644}),
		Entry("ZIP symlink", ".zip", archiveEntry{name: "link", content: "../escaped", mode: os.ModeSymlink | 0777}),
		Entry("TAR symlink", ".tar.gz", archiveEntry{name: "link", link: "../escaped", mode: os.ModeSymlink | 0777}),
		Entry("TAR hard link", ".tar.gz", archiveEntry{name: "link", link: "target", mode: 0644}),
		Entry("TAR named pipe", ".tar.gz", archiveEntry{name: "pipe", mode: os.ModeNamedPipe | 0600}),
	)

	DescribeTable("rejects duplicate files without overwriting the first entry",
		func(extension string) {
			source := writeArchive(filepath.Join(directory, "skills"+extension), []archiveEntry{
				{name: "file", content: "first", mode: 0644},
				{name: "file", content: "second", mode: 0644},
			})
			Expect(skills.ExtractArchive(context.Background(), source, destination)).NotTo(Succeed())
			contents, err := os.ReadFile(filepath.Join(destination, "file"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(contents)).To(Equal("first"))
		},
		Entry("ZIP", ".zip"), Entry("TAR.GZ", ".tar.gz"),
	)
})
