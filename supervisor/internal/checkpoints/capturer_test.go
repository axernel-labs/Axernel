package checkpoints_test

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/axernel-labs/axernel/supervisor/internal/checkpoints"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestCheckpoints(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Checkpoint Capture")
}

var _ = Describe("capturing workspace and session state", func() {
	var spec checkpoints.CaptureSpec
	var capturer checkpoints.Capturer
	ctx := context.Background()

	BeforeEach(func() {
		directory := GinkgoT().TempDir()
		spec = checkpoints.CaptureSpec{
			WorkspaceDirectory: filepath.Join(directory, "workspace"),
			SessionDirectory:   filepath.Join(directory, "sessions"),
			DestinationPath:    filepath.Join(directory, "checkpoints", "checkpoint.tar.gz"),
		}
		Expect(os.Mkdir(spec.WorkspaceDirectory, 0755)).To(Succeed())
		Expect(os.Mkdir(spec.SessionDirectory, 0700)).To(Succeed())
		capturer = checkpoints.NewFilesystemCapturer()
	})

	AfterEach(func() {
		leftovers, err := filepath.Glob(filepath.Join(filepath.Dir(spec.DestinationPath), ".checkpoint-*"))
		Expect(err).NotTo(HaveOccurred())
		Expect(leftovers).To(BeEmpty())
	})

	It("captures both complete directory trees with their modes", func() {
		writeFile := func(root, name, content string, mode os.FileMode) {
			path := filepath.Join(root, name)
			Expect(os.MkdirAll(filepath.Dir(path), 0755)).To(Succeed())
			Expect(os.WriteFile(path, []byte(content), mode)).To(Succeed())
		}
		writeFile(spec.WorkspaceDirectory, "attachments/design.md", "design", 0644)
		writeFile(spec.WorkspaceDirectory, "artifacts/report.md", "report", 0644)
		writeFile(spec.WorkspaceDirectory, ".axernel/skills/review/check.sh", "#!/bin/sh\n", 0755)
		writeFile(spec.SessionDirectory, "session-1/session/snapshot_latest.json", `{"saved":true}`, 0600)
		writeFile(spec.SessionDirectory, "session-1/context/tool.txt", "tool output", 0600)
		writeFile(spec.SessionDirectory, "session-2/session/snapshot_latest.json", `{"other":true}`, 0600)
		Expect(
			os.WriteFile(filepath.Join(filepath.Dir(spec.SessionDirectory), "supervisor.sqlite"), []byte("private"), 0600),
		).To(Succeed())

		Expect(capturer.Capture(ctx, spec)).To(Succeed())
		entries := readCheckpoint(spec.DestinationPath)
		Expect(entries["workspace/attachments/design.md"].content).To(Equal("design"))
		Expect(entries["workspace/artifacts/report.md"].content).To(Equal("report"))
		Expect(entries["workspace/.axernel/skills/review/check.sh"].header.Mode).To(Equal(int64(0755)))
		Expect(entries["sessions/session-1/session/snapshot_latest.json"].content).To(Equal(`{"saved":true}`))
		Expect(entries["sessions/session-1/session/snapshot_latest.json"].header.Mode).To(Equal(int64(0600)))
		Expect(entries["sessions/session-1/context/tool.txt"].content).To(Equal("tool output"))
		Expect(entries["sessions/session-2/session/snapshot_latest.json"].content).To(Equal(`{"other":true}`))
		Expect(entries["sessions"].header.Mode).To(Equal(int64(0700)))
		for name := range entries {
			Expect(
				name == "workspace" || strings.HasPrefix(name, "workspace/") || name == "sessions" ||
					strings.HasPrefix(name, "sessions/"),
			).To(BeTrue())
		}
		info, err := os.Stat(spec.DestinationPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0600)))
	})

	It("preserves symlinks without following their targets", func() {
		outside := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(outside, "secret"), []byte("not included"), 0600)).To(Succeed())
		Expect(os.Symlink(outside, filepath.Join(spec.WorkspaceDirectory, "external"))).To(Succeed())
		Expect(os.Symlink("missing.txt", filepath.Join(spec.WorkspaceDirectory, "dangling"))).To(Succeed())
		Expect(capturer.Capture(ctx, spec)).To(Succeed())
		entries := readCheckpoint(spec.DestinationPath)
		Expect(entries["workspace/external"].header.Typeflag).To(Equal(byte(tar.TypeSymlink)))
		Expect(entries["workspace/external"].header.Linkname).To(Equal(outside))
		Expect(entries["workspace/dangling"].header.Linkname).To(Equal("missing.txt"))
		Expect(entries).NotTo(HaveKey("workspace/external/secret"))
	})

	It("captures empty roots", func() {
		Expect(capturer.Capture(ctx, spec)).To(Succeed())
		entries := readCheckpoint(spec.DestinationPath)
		Expect(entries).To(HaveLen(2))
		Expect(entries["workspace"].header.Typeflag).To(Equal(byte(tar.TypeDir)))
		Expect(entries["sessions"].header.Typeflag).To(Equal(byte(tar.TypeDir)))
	})

	It("leaves out sockets and pipes", func() {
		listener, err := net.Listen("unix", filepath.Join(spec.WorkspaceDirectory, "tool.sock"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listener.Close)
		Expect(syscall.Mkfifo(filepath.Join(spec.WorkspaceDirectory, "tool.pipe"), 0600)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(spec.WorkspaceDirectory, "notes.md"), []byte("notes"), 0600)).To(Succeed())

		Expect(capturer.Capture(ctx, spec)).To(Succeed())

		entries := readCheckpoint(spec.DestinationPath)
		Expect(entries["workspace/notes.md"].content).To(Equal("notes"))
		Expect(entries).NotTo(HaveKey("workspace/tool.sock"))
		Expect(entries).NotTo(HaveKey("workspace/tool.pipe"))
	})

	It("leaves the previous checkpoint untouched when writing fails", func() {
		if os.Geteuid() == 0 {
			Skip("root can read every file")
		}
		Expect(capturer.Capture(ctx, spec)).To(Succeed())
		previous, err := os.ReadFile(spec.DestinationPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(spec.WorkspaceDirectory, "private"), nil, 0000)).To(Succeed())
		Expect(capturer.Capture(ctx, spec)).NotTo(Succeed())
		current, err := os.ReadFile(spec.DestinationPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(current).To(Equal(previous))
	})

	It("removes the temporary archive when publication fails", func() {
		Expect(os.MkdirAll(spec.DestinationPath, 0700)).To(Succeed())
		Expect(capturer.Capture(ctx, spec)).To(MatchError(ContainSubstring("publish checkpoint")))
		Expect(spec.DestinationPath).To(BeADirectory())
	})

	It("does not publish when a source directory is missing", func() {
		Expect(os.Remove(spec.SessionDirectory)).To(Succeed())
		Expect(capturer.Capture(ctx, spec)).To(MatchError(ContainSubstring("inspect sessions directory")))
		Expect(spec.DestinationPath).NotTo(BeAnExistingFile())
	})

	It("does not publish when capture is cancelled", func() {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		Expect(errors.Is(capturer.Capture(cancelled, spec), context.Canceled)).To(BeTrue())
		Expect(spec.DestinationPath).NotTo(BeAnExistingFile())
	})
})

type checkpointEntry struct {
	header  tar.Header
	content string
}

func readCheckpoint(path string) map[string]checkpointEntry {
	GinkgoHelper()
	file, err := os.Open(path)
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	Expect(err).NotTo(HaveOccurred())
	defer compressed.Close()
	archive := tar.NewReader(compressed)
	entries := make(map[string]checkpointEntry)
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		Expect(err).NotTo(HaveOccurred())
		content, err := io.ReadAll(archive)
		Expect(err).NotTo(HaveOccurred())
		entries[strings.TrimSuffix(header.Name, "/")] = checkpointEntry{header: *header, content: string(content)}
	}
	_, err = io.Copy(io.Discard, compressed)
	Expect(err).NotTo(HaveOccurred())
	return entries
}
