package checkpoints_test

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/checkpoints"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("restoring a checkpoint", func() {
	var capture checkpoints.CaptureSpec
	var restore checkpoints.RestoreSpec
	var restorer checkpoints.Restorer
	ctx := context.Background()

	BeforeEach(func() {
		directory := GinkgoT().TempDir()
		capture = checkpoints.CaptureSpec{
			WorkspaceDirectory: filepath.Join(directory, "source", "workspace"),
			SessionDirectory:   filepath.Join(directory, "source", "sessions"),
			DestinationPath:    filepath.Join(directory, "checkpoint.tar.gz"),
		}
		Expect(os.MkdirAll(capture.WorkspaceDirectory, 0755)).To(Succeed())
		Expect(os.MkdirAll(capture.SessionDirectory, 0700)).To(Succeed())
		restore = checkpoints.RestoreSpec{
			CheckpointPath:     capture.DestinationPath,
			WorkspaceDirectory: filepath.Join(directory, "restored", "workspace"),
			SessionDirectory:   filepath.Join(directory, "restored", "sessions"),
			RunnerUID:          os.Getuid(), RunnerGID: os.Getgid(),
		}
		restorer = checkpoints.NewFilesystemRestorer()
	})

	It("restores captured files, read-only directories, modes, and symlinks", func() {
		guide := filepath.Join(capture.WorkspaceDirectory, "guide")
		Expect(os.Mkdir(guide, 0755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(guide, "check.sh"), []byte("#!/bin/sh\necho restored\n"), 0755)).To(Succeed())
		Expect(os.Chmod(guide, 0555)).To(Succeed())
		DeferCleanup(os.Chmod, guide, os.FileMode(0755))
		Expect(os.WriteFile(filepath.Join(capture.SessionDirectory, "state.json"), []byte(`{"saved":true}`), 0600)).To(Succeed())
		Expect(os.Symlink("guide/check.sh", filepath.Join(capture.WorkspaceDirectory, "check"))).To(Succeed())
		Expect(os.Symlink("missing", filepath.Join(capture.WorkspaceDirectory, "dangling"))).To(Succeed())
		Expect(checkpoints.NewFilesystemCapturer().Capture(ctx, capture)).To(Succeed())

		Expect(restorer.Restore(ctx, restore)).To(Succeed())
		restoredGuide := filepath.Join(restore.WorkspaceDirectory, "guide")
		DeferCleanup(os.Chmod, restoredGuide, os.FileMode(0755))
		script, err := os.ReadFile(filepath.Join(restoredGuide, "check.sh"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(script)).To(Equal("#!/bin/sh\necho restored\n"))
		state, err := os.ReadFile(filepath.Join(restore.SessionDirectory, "state.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(state)).To(Equal(`{"saved":true}`))
		for path, mode := range map[string]os.FileMode{
			restoredGuide:                                         0555,
			filepath.Join(restoredGuide, "check.sh"):              0755,
			restore.SessionDirectory:                              0700,
			filepath.Join(restore.SessionDirectory, "state.json"): 0600,
		} {
			info, err := os.Stat(path)
			Expect(err).NotTo(HaveOccurred())
			Expect(info.Mode().Perm()).To(Equal(mode))
		}
		for name, target := range map[string]string{"check": "guide/check.sh", "dangling": "missing"} {
			actual, err := os.Readlink(filepath.Join(restore.WorkspaceDirectory, name))
			Expect(err).NotTo(HaveOccurred())
			Expect(actual).To(Equal(target))
		}
	})

	It("accepts empty destination directories", func() {
		Expect(checkpoints.NewFilesystemCapturer().Capture(ctx, capture)).To(Succeed())
		Expect(os.MkdirAll(restore.WorkspaceDirectory, 0755)).To(Succeed())
		Expect(os.MkdirAll(restore.SessionDirectory, 0700)).To(Succeed())
		Expect(restorer.Restore(ctx, restore)).To(Succeed())
	})

	It("applies runner ownership to roots, files, directories, and symlinks", func() {
		if os.Getuid() != 0 {
			Skip("changing ownership to the runner requires root")
		}
		restore.RunnerUID, restore.RunnerGID = 10001, 10001
		Expect(os.WriteFile(filepath.Join(capture.WorkspaceDirectory, "notes"), []byte("notes"), 0600)).To(Succeed())
		Expect(os.Symlink("notes", filepath.Join(capture.WorkspaceDirectory, "link"))).To(Succeed())
		Expect(checkpoints.NewFilesystemCapturer().Capture(ctx, capture)).To(Succeed())
		Expect(restorer.Restore(ctx, restore)).To(Succeed())
		for _, path := range []string{restore.WorkspaceDirectory, restore.SessionDirectory,
			filepath.Join(restore.WorkspaceDirectory, "notes"), filepath.Join(restore.WorkspaceDirectory, "link")} {
			info, err := os.Lstat(path)
			Expect(err).NotTo(HaveOccurred())
			owner := info.Sys().(*syscall.Stat_t)
			Expect(owner.Uid).To(Equal(uint32(10001)))
			Expect(owner.Gid).To(Equal(uint32(10001)))
		}
	})

	It("rejects a nonempty destination before extracting anything", func() {
		Expect(checkpoints.NewFilesystemCapturer().Capture(ctx, capture)).To(Succeed())
		Expect(os.MkdirAll(restore.SessionDirectory, 0700)).To(Succeed())
		existing := filepath.Join(restore.SessionDirectory, "existing")
		Expect(os.WriteFile(existing, []byte("keep"), 0600)).To(Succeed())
		Expect(restorer.Restore(ctx, restore)).To(MatchError(ContainSubstring("must be empty")))
		Expect(restore.WorkspaceDirectory).NotTo(BeADirectory())
		contents, err := os.ReadFile(existing)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(contents)).To(Equal("keep"))
	})

	It("rejects overlapping destinations through a symlink", func() {
		Expect(checkpoints.NewFilesystemCapturer().Capture(ctx, capture)).To(Succeed())
		Expect(os.MkdirAll(restore.WorkspaceDirectory, 0755)).To(Succeed())
		alias := filepath.Join(filepath.Dir(restore.WorkspaceDirectory), "alias")
		Expect(os.Symlink(restore.WorkspaceDirectory, alias)).To(Succeed())
		restore.SessionDirectory = filepath.Join(alias, "sessions")
		Expect(restorer.Restore(ctx, restore)).To(MatchError(ContainSubstring("must not overlap")))
	})

	It("rejects a checkpoint inside a destination", func() {
		capture.DestinationPath = filepath.Join(restore.WorkspaceDirectory, "checkpoint.tar.gz")
		Expect(checkpoints.NewFilesystemCapturer().Capture(ctx, capture)).To(Succeed())
		restore.CheckpointPath = capture.DestinationPath
		Expect(restorer.Restore(ctx, restore)).To(MatchError(ContainSubstring("checkpoint must be outside")))
	})

	DescribeTable("rejects escaping or unknown archive paths",
		func(name string) {
			writeRestoreArchive(restore.CheckpointPath, []tar.Header{{Name: name, Typeflag: tar.TypeReg, Mode: 0600}})
			Expect(restorer.Restore(ctx, restore)).NotTo(Succeed())
			Expect(filepath.Join(filepath.Dir(restore.WorkspaceDirectory), "escaped")).NotTo(BeAnExistingFile())
		},
		Entry("parent traversal", "workspace/../escaped"),
		Entry("traversal inside a path", "workspace/sub/../../escaped"),
		Entry("absolute path", "/workspace/escaped"),
		Entry("unexpected root", "supervisor/database"),
	)

	It("preserves an external symlink without allowing extraction through it", func() {
		outside := GinkgoT().TempDir()
		writeRestoreArchive(restore.CheckpointPath, []tar.Header{
			{Name: "workspace", Typeflag: tar.TypeDir, Mode: 0755},
			{Name: "workspace/link", Typeflag: tar.TypeSymlink, Linkname: outside},
			{Name: "workspace/link/escaped", Typeflag: tar.TypeReg, Mode: 0600},
		})
		Expect(restorer.Restore(ctx, restore)).NotTo(Succeed())
		Expect(filepath.Join(outside, "escaped")).NotTo(BeAnExistingFile())
		target, err := os.Readlink(filepath.Join(restore.WorkspaceDirectory, "link"))
		Expect(err).NotTo(HaveOccurred())
		Expect(target).To(Equal(outside))
	})

	It("rejects an incomplete archive with no session root", func() {
		writeRestoreArchive(restore.CheckpointPath, []tar.Header{{Name: "workspace", Typeflag: tar.TypeDir, Mode: 0755}})
		Expect(restorer.Restore(ctx, restore)).To(MatchError(ContainSubstring("missing its root directory entry")))
	})

	It("rejects a truncated archive", func() {
		Expect(
			os.WriteFile(filepath.Join(capture.WorkspaceDirectory, "notes"), []byte(strings.Repeat("notes", 1000)), 0600),
		).To(Succeed())
		Expect(checkpoints.NewFilesystemCapturer().Capture(ctx, capture)).To(Succeed())
		contents, err := os.ReadFile(capture.DestinationPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(capture.DestinationPath, contents[:len(contents)/2], 0600)).To(Succeed())
		Expect(restorer.Restore(ctx, restore)).NotTo(Succeed())
	})

	It("checks the gzip checksum after the final tar entry", func() {
		Expect(checkpoints.NewFilesystemCapturer().Capture(ctx, capture)).To(Succeed())
		contents, err := os.ReadFile(capture.DestinationPath)
		Expect(err).NotTo(HaveOccurred())
		contents[len(contents)-8] ^= 0xff
		Expect(os.WriteFile(capture.DestinationPath, contents, 0600)).To(Succeed())
		Expect(restorer.Restore(ctx, restore)).NotTo(Succeed())
	})

	It("stops a cancelled restore before creating destinations", func() {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		Expect(restorer.Restore(cancelled, restore)).To(MatchError(context.Canceled))
		Expect(restore.WorkspaceDirectory).NotTo(BeADirectory())
	})
})

func writeRestoreArchive(path string, headers []tar.Header) {
	GinkgoHelper()
	file, err := os.Create(path)
	Expect(err).NotTo(HaveOccurred())
	compressed := gzip.NewWriter(file)
	archive := tar.NewWriter(compressed)
	for _, header := range headers {
		header.Uid, header.Gid = os.Getuid(), os.Getgid()
		Expect(archive.WriteHeader(&header)).To(Succeed())
	}
	Expect(archive.Close()).To(Succeed())
	Expect(compressed.Close()).To(Succeed())
	Expect(file.Close()).To(Succeed())
}
