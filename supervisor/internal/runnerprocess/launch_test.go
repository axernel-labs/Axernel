package runnerprocess_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/runnerprocess"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("starting a runner process", func() {
	It("connects request, event, audit, and diagnostic channels", func() {
		script := filepath.Join(GinkgoT().TempDir(), "runner")
		err := os.WriteFile(script, []byte(`#!/bin/sh
IFS= read -r request
printf 'event:%s\n' "$request"
printf 'audit:%s\n' "$TEST_VALUE" >&3
printf 'diagnostic\n' >&2
exit 7
`), 0700)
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
})
