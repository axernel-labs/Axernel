package checkpoints_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/checkpoints"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("capturing a run checkpoint", func() {
	ctx := context.Background()
	var spec checkpoints.RunCapturerSpec

	BeforeEach(func() {
		directory := GinkgoT().TempDir()
		spec = checkpoints.RunCapturerSpec{
			WorkspaceDirectory:  filepath.Join(directory, "workspace"),
			SessionDirectory:    filepath.Join(directory, "sessions"),
			CheckpointDirectory: filepath.Join(directory, "checkpoints"),
			Capturer:            checkpoints.NewFilesystemCapturer(),
		}
		Expect(os.Mkdir(spec.WorkspaceDirectory, 0755)).To(Succeed())
		Expect(os.Mkdir(spec.SessionDirectory, 0700)).To(Succeed())
	})

	It("returns the path and size of the published workspace and session archive", func() {
		Expect(os.WriteFile(filepath.Join(spec.WorkspaceDirectory, "report.md"), []byte("report"), 0644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(spec.SessionDirectory, "snapshot.json"), []byte(`{"saved":true}`), 0600)).To(Succeed())

		checkpoint, err := checkpoints.NewRunCapturer(spec).Capture(ctx, "run-123")

		Expect(err).NotTo(HaveOccurred())
		Expect(checkpoint.Path).To(Equal(filepath.Join(spec.CheckpointDirectory, "run-123.tar.gz")))
		info, err := os.Stat(checkpoint.Path)
		Expect(err).NotTo(HaveOccurred())
		Expect(checkpoint.SizeBytes).To(Equal(info.Size()))
		Expect(checkpoint.SizeBytes).To(BeNumerically(">", 0))
		entries := readCheckpoint(checkpoint.Path)
		Expect(entries["workspace/report.md"].content).To(Equal("report"))
		Expect(entries["sessions/snapshot.json"].content).To(Equal(`{"saved":true}`))
	})

	It("keeps each run's checkpoint at its own path", func() {
		capturer := checkpoints.NewRunCapturer(spec)
		first, err := capturer.Capture(ctx, "run-1")
		Expect(err).NotTo(HaveOccurred())
		second, err := capturer.Capture(ctx, "run-2")
		Expect(err).NotTo(HaveOccurred())
		Expect(first.Path).NotTo(Equal(second.Path))
		Expect(first.Path).To(BeAnExistingFile())
		Expect(second.Path).To(BeAnExistingFile())
	})

	It("returns capture errors with the run ID and no checkpoint metadata", func() {
		Expect(os.Remove(spec.SessionDirectory)).To(Succeed())

		checkpoint, err := checkpoints.NewRunCapturer(spec).Capture(ctx, "run-123")

		Expect(err).To(MatchError(ContainSubstring("capture checkpoint for run run-123")))
		Expect(errors.Is(err, os.ErrNotExist)).To(BeTrue())
		Expect(checkpoint).To(Equal(models.RunCheckpoint{}))
		Expect(filepath.Join(spec.CheckpointDirectory, "run-123.tar.gz")).NotTo(BeAnExistingFile())
	})
})
