package runnerprocess

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"syscall"
)

type LaunchSpec struct {
	Executable  string
	Request     []byte
	Environment []string
	Diagnostics io.Writer
}

type startedProcess struct {
	command *exec.Cmd
	stdout  io.ReadCloser
	audit   *os.File
}

func Launch(ctx context.Context, spec LaunchSpec) (Process, error) {
	auditRead, auditWrite, err := os.Pipe()
	if err != nil {
		return nil, err
	}

	command := exec.CommandContext(ctx, "/usr/bin/setpriv",
		"--reuid=runner",
		"--regid=runner",
		"--clear-groups",
		"--inh-caps=-all",
		"--ambient-caps=-all",
		"--bounding-set=-all",
		"--no-new-privs",
		"--",
		spec.Executable,
	)
	// Keep the packaging parent and Python child in one independently stoppable group.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	process := &startedProcess{command: command, audit: auditRead}
	command.Cancel = process.Kill
	command.Stdin = bytes.NewReader(spec.Request)
	command.Stderr = spec.Diagnostics
	command.Env = append([]string{}, spec.Environment...)
	command.ExtraFiles = []*os.File{auditWrite} // The child receives this as fd 3.

	stdout, err := command.StdoutPipe()
	if err != nil {
		_ = auditRead.Close()
		_ = auditWrite.Close()
		return nil, err
	}
	if err := command.Start(); err != nil {
		_ = stdout.Close()
		_ = auditRead.Close()
		_ = auditWrite.Close()
		return nil, err
	}
	// Close the write end of the audit pipe. The child runner writes to this.
	_ = auditWrite.Close()
	process.stdout = stdout
	return process, nil
}

func (p *startedProcess) Stdout() io.Reader { return p.stdout }
func (p *startedProcess) Audit() io.Reader  { return p.audit }

func (p *startedProcess) Kill() error {
	err := syscall.Kill(-p.command.Process.Pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
}

func (p *startedProcess) Wait() error {
	err := p.command.Wait()
	_ = p.stdout.Close()
	_ = p.audit.Close()
	return err
}
