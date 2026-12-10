package shellfile

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestShellFile(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Shell File")
}

type localShell struct{}

func (localShell) Execute(
	ctx context.Context,
	_ compute.InstanceReference,
	command compute.Command,
) (compute.CommandResult, error) {
	process := exec.CommandContext(ctx, command.Args[0], command.Args[1:]...)
	process.Stdout, process.Stderr = command.Stdout, command.Stderr
	err := process.Run()
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		return compute.CommandResult{ExitCode: exitError.ExitCode()}, nil
	}
	return compute.CommandResult{}, err
}

type exitingExecutor struct {
	exitCode int
}

func (e exitingExecutor) Execute(
	context.Context,
	compute.InstanceReference,
	compute.Command,
) (compute.CommandResult, error) {
	return compute.CommandResult{ExitCode: e.exitCode}, nil
}

var _ = Describe("Download", func() {
	var directory string

	BeforeEach(func() {
		// macOS temp directories sit under /var, a symlink to /private/var; the script rejects paths that are not canonical.
		resolved, err := filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		directory = resolved
		Expect(os.WriteFile(filepath.Join(directory, "notes.md"), []byte("# Notes"), 0o644)).To(Succeed())
		Expect(os.Mkdir(filepath.Join(directory, "folder"), 0o755)).To(Succeed())
		Expect(os.Symlink(filepath.Join(directory, "notes.md"), filepath.Join(directory, "link.md"))).To(Succeed())
	})

	It("copies a regular file", func() {
		var content bytes.Buffer

		written, err := Download(
			context.Background(),
			localShell{},
			compute.InstanceReference{},
			filepath.Join(directory, "notes.md"),
			&content,
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(written).To(BeEquivalentTo(len("# Notes")))
		Expect(content.String()).To(Equal("# Notes"))
	})

	DescribeTable("reports a source that is not a regular file as unavailable",
		func(name string) {
			_, err := Download(
				context.Background(),
				localShell{},
				compute.InstanceReference{},
				filepath.Join(directory, name),
				&bytes.Buffer{},
			)

			Expect(errors.Is(err, compute.ErrFileUnavailable)).To(BeTrue())
		},
		Entry("a missing file", "missing.md"),
		Entry("a directory", "folder"),
		Entry("a symlink", "link.md"),
	)

	It("reports any other failure as an ordinary error", func() {
		_, err := Download(
			context.Background(),
			exitingExecutor{exitCode: 1},
			compute.InstanceReference{},
			"/workspace/artifacts/run/notes.md",
			&bytes.Buffer{},
		)

		Expect(err).To(HaveOccurred())
		Expect(errors.Is(err, compute.ErrFileUnavailable)).To(BeFalse())
	})
})
