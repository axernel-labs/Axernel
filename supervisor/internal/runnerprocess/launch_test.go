package runnerprocess_test

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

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
	DescribeTable("terminates the process group",
		func(cancelContext bool) {
			script := filepath.Join(directory, "runner")
			contents, err := os.ReadFile("testdata/process_group.sh")
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(script, contents, 0755)).To(Succeed())

			ctx, cancel := context.WithCancel(context.Background())
			DeferCleanup(cancel)
			process, err := runnerprocess.Launch(ctx, runnerprocess.LaunchSpec{
				Executable:  script,
				Environment: []string{"PATH=/usr/bin:/bin"},
				Diagnostics: io.Discard,
			})
			Expect(err).NotTo(HaveOccurred())

			stdout := bufio.NewReader(process.Stdout())
			ready, err := stdout.ReadString('\n')
			Expect(err).NotTo(HaveOccurred())
			Expect(ready).To(Equal("ready\n"))

			if cancelContext {
				cancel()
			} else {
				Expect(process.Kill()).To(Succeed())
			}

			// A surviving descendant would keep these inherited pipes open.
			done := make(chan error, 1)
			go func() {
				_, stdoutErr := io.Copy(io.Discard, stdout)
				_, auditErr := io.Copy(io.Discard, process.Audit())
				done <- errors.Join(stdoutErr, auditErr, process.Wait())
			}()
			var exitErr error
			Eventually(done).WithTimeout(5 * time.Second).Should(Receive(&exitErr))
			var processExit *exec.ExitError
			Expect(errors.As(exitErr, &processExit)).To(BeTrue())
		},
		Entry("when explicitly killed", false),
		Entry("when its context is cancelled", true),
	)

})
