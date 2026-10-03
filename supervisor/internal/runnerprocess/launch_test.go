package runnerprocess_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("starting a runner process", func() {
	var directory string

	BeforeEach(func() {
		if runtime.GOOS != "linux" || os.Geteuid() != 0 {
			Skip("requires the Linux sandbox image running as root with the runner account")
		}
		var err error
		directory, err = os.MkdirTemp("", "runner-launch-")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(os.RemoveAll(directory)).To(Succeed()) })
		Expect(os.Chmod(directory, 0755)).To(Succeed())
	})

	It("connects request, event, audit, and diagnostic channels", func() {
		script := filepath.Join(directory, "runner")
		contents, err := os.ReadFile("testdata/channels.sh")
		Expect(err).NotTo(HaveOccurred())
		err = os.WriteFile(script, contents, 0755)
		Expect(err).NotTo(HaveOccurred())

		var diagnostics bytes.Buffer
		process, err := runnerprocess.Launch(context.Background(), runnerprocess.LaunchSpec{
			Executable:  script,
			Request:     []byte("{\"runId\":\"run-1\"}\n"),
			Environment: []string{"TEST_VALUE=fixture"},
			Diagnostics: &diagnostics,
		})
		Expect(err).NotTo(HaveOccurred())

		stdout, err := io.ReadAll(process.Stdout())
		Expect(err).NotTo(HaveOccurred())
		audit, err := io.ReadAll(process.Audit())
		Expect(err).NotTo(HaveOccurred())
		waitErr := process.Wait()

		Expect(string(stdout)).To(Equal("event:{\"runId\":\"run-1\"}\n"))
		Expect(string(audit)).To(Equal("audit:fixture\n"))
		Expect(diagnostics.String()).To(Equal("diagnostic\n"))
		var exitErr *exec.ExitError
		Expect(errors.As(waitErr, &exitErr)).To(BeTrue())
		Expect(exitErr.ExitCode()).To(Equal(7))
	})

	It("runs without privileges and cannot access supervisor storage", func() {
		privateDirectory := filepath.Join(directory, "supervisor")
		Expect(os.Mkdir(privateDirectory, 0700)).To(Succeed())
		workspace := filepath.Join(directory, "workspace")
		Expect(os.Mkdir(workspace, 0755)).To(Succeed())
		Expect(os.Chown(workspace, 10001, 10001)).To(Succeed())
		script := filepath.Join(directory, "runner")
		contents, err := os.ReadFile("testdata/permissions.sh")
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(script, contents, 0755)).To(Succeed())

		var diagnostics bytes.Buffer
		process, err := runnerprocess.Launch(context.Background(), runnerprocess.LaunchSpec{
			Executable: script,
			Environment: []string{
				"PATH=/usr/bin:/bin",
				"PRIVATE_DIRECTORY=" + privateDirectory,
				"WORKSPACE=" + workspace,
			},
			Diagnostics: &diagnostics,
		})
		Expect(err).NotTo(HaveOccurred())
		stdout, err := io.ReadAll(process.Stdout())
		Expect(err).NotTo(HaveOccurred())
		_, err = io.ReadAll(process.Audit())
		Expect(err).NotTo(HaveOccurred())
		Expect(process.Wait()).To(Succeed(), diagnostics.String())
		Expect(string(stdout)).To(Equal("permissions verified\n"))
	})
})
