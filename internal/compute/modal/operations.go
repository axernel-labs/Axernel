package modal

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/Stackdome/Axernel-Strands/internal/compute/shellfile"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	sdk "github.com/modal-labs/modal-client/go"
	"golang.org/x/sync/errgroup"
)

const (
	connectTokenCookie = "_modal_connect_token"
	stdinChunkSize     = 1 << 20
)

var (
	_ compute.EndpointProvider = (*Provider)(nil)
	_ compute.CommandExecutor  = (*Provider)(nil)
	_ compute.FileTransfer     = (*Provider)(nil)
)

func (p *Provider) GetServiceEndpoint(
	ctx context.Context,
	reference compute.InstanceReference,
	port int,
) (compute.Endpoint, error) {
	sandbox, err := p.sandboxByID(ctx, reference)
	if err != nil {
		return compute.Endpoint{}, err
	}
	credentials, err := sandbox.CreateConnectToken(ctx, &sdk.SandboxCreateConnectTokenParams{Port: port})
	if err != nil {
		return compute.Endpoint{}, fmt.Errorf(
			"create Modal connect token for sandbox %s port %d: %w", sandbox.SandboxID, port, err,
		)
	}
	cookie := &http.Cookie{Name: connectTokenCookie, Value: credentials.Token}
	return compute.Endpoint{URL: credentials.URL, Headers: http.Header{"Cookie": {cookie.String()}}}, nil
}

func (p *Provider) Execute(
	ctx context.Context,
	reference compute.InstanceReference,
	command compute.Command,
) (compute.CommandResult, error) {
	sandbox, err := p.sandboxByID(ctx, reference)
	if err != nil {
		return compute.CommandResult{}, err
	}
	defer func() {
		_ = sandbox.Detach()
	}()

	process, err := sandbox.Exec(ctx, command.Args, &sdk.SandboxExecParams{
		Workdir: command.WorkingDirectory,
		Env:     command.Environment,
	})
	if err != nil {
		return compute.CommandResult{}, fmt.Errorf("start command in Modal sandbox %s: %w", sandbox.SandboxID, err)
	}
	if err := transferCommandStreams(ctx, process, command); err != nil {
		return compute.CommandResult{}, fmt.Errorf(
			"transfer command streams in Modal sandbox %s: %w", sandbox.SandboxID, err,
		)
	}
	exitCode, err := process.Wait(ctx, nil)
	if err != nil {
		return compute.CommandResult{}, fmt.Errorf("wait for command in Modal sandbox %s: %w", sandbox.SandboxID, err)
	}
	return compute.CommandResult{ExitCode: exitCode}, nil
}

func (p *Provider) Upload(ctx context.Context, reference compute.InstanceReference, file compute.UploadFile) error {
	return shellfile.Upload(ctx, p, reference, file)
}

func (p *Provider) Download(
	ctx context.Context,
	reference compute.InstanceReference,
	sourcePath string,
	destination io.Writer,
) (int64, error) {
	return shellfile.Download(ctx, p, reference, sourcePath, destination)
}

func transferCommandStreams(ctx context.Context, process *sdk.ContainerProcess, command compute.Command) error {
	streams, streamsCtx := errgroup.WithContext(ctx)
	stopReading := context.AfterFunc(streamsCtx, func() {
		_ = process.Stdout.Close()
		_ = process.Stderr.Close()
	})
	defer stopReading()

	streams.Go(func() error { return sendCommandInput(streamsCtx, process.Stdin, command.Stdin) })
	streams.Go(func() error { return copyCommandOutput(command.Stdout, process.Stdout) })
	streams.Go(func() error { return copyCommandOutput(command.Stderr, process.Stderr) })
	if err := streams.Wait(); err != nil {
		return err
	}
	return ctx.Err()
}

func sendCommandInput(ctx context.Context, stdin io.WriteCloser, input io.Reader) error {
	if input != nil {
		buffered := bufio.NewWriterSize(stdin, stdinChunkSize)
		if _, err := io.Copy(buffered, contextReader{ctx: ctx, reader: input}); err != nil {
			return fmt.Errorf("send command input: %w", err)
		}
		if err := buffered.Flush(); err != nil {
			return fmt.Errorf("send command input: %w", err)
		}
	}
	return stdin.Close()
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(data []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(data)
}

func copyCommandOutput(destination io.Writer, output io.Reader) error {
	if destination == nil {
		destination = io.Discard
	}
	_, err := io.Copy(destination, output)
	return err
}
