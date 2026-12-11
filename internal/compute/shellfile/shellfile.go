package shellfile

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strconv"
	"strings"

	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/google/uuid"
)

const writeUploadScript = `
set -eu

parent="$1"
temporary="$2"
directory_umask="$3"

umask "$directory_umask"
mkdir -p -- "$parent"
umask 077
cat > "$temporary"
`

const publishUploadScript = `
set -eu

temporary="$1"
destination="$2"
mode="$3"

chmod "$mode" "$temporary"
mv -fT -- "$temporary" "$destination"
`

const fileUnavailableExitCode = 3

const readRegularFileScript = `
set -eu

source="$1"

if [ ! -f "$source" ] || [ "$(readlink -f -- "$source")" != "$source" ]; then
	echo "$source is not a regular file" >&2
	exit 3
fi
exec cat -- "$source"
`

func Upload(
	ctx context.Context,
	executor compute.CommandExecutor,
	reference compute.InstanceReference,
	file compute.UploadFile,
) error {
	if !path.IsAbs(file.DestinationPath) {
		return fmt.Errorf("upload destination must be an absolute path")
	}

	destination := path.Clean(file.DestinationPath)
	if destination == "/" {
		return fmt.Errorf("upload destination must identify a file")
	}

	parentDestinationDirectory := path.Dir(destination)
	temporaryFilePath := path.Join(parentDestinationDirectory, ".axernel-upload-"+uuid.NewString())

	directoryMode := file.DirectoryMode
	if directoryMode == 0 {
		directoryMode = 0700
	}

	if err := writeUploadFile(
		ctx, executor, reference, parentDestinationDirectory, temporaryFilePath, directoryMode, file.Content,
	); err != nil {
		return fmt.Errorf("transfer upload %q: %w", destination, err)
	}
	if err := publishUploadFile(ctx, executor, reference, temporaryFilePath, destination, file.Mode); err != nil {
		return fmt.Errorf("publish upload %q: %w", destination, err)
	}
	return nil
}

func Download(
	ctx context.Context,
	executor compute.CommandExecutor,
	reference compute.InstanceReference,
	sourcePath string,
	destination io.Writer,
) (int64, error) {
	if !path.IsAbs(sourcePath) {
		return 0, fmt.Errorf("download source must be an absolute path")
	}

	var stderr bytes.Buffer
	output := &countingWriter{destination: destination}
	result, err := executor.Execute(ctx, reference, compute.Command{
		Args:   []string{"sh", "-c", readRegularFileScript, "read-file", sourcePath},
		Stdout: output,
		Stderr: &stderr,
	})
	if err != nil {
		return output.written, fmt.Errorf("download file %q: %w", sourcePath, err)
	}
	if result.ExitCode == fileUnavailableExitCode {
		return output.written, fmt.Errorf("download file %q: %w", sourcePath, compute.ErrFileUnavailable)
	}
	if result.ExitCode != 0 {
		return output.written, fmt.Errorf(
			"download file %q exited with code %d: %s",
			sourcePath, result.ExitCode, strings.TrimSpace(stderr.String()),
		)
	}
	return output.written, nil
}

func writeUploadFile(
	ctx context.Context,
	executor compute.CommandExecutor,
	reference compute.InstanceReference,
	parentDestinationDirectory string,
	temporaryFilePath string,
	directoryMode fs.FileMode,
	content io.Reader,
) error {
	directoryUmask := 0777 &^ directoryMode.Perm()

	return executeUploadCommand(ctx, executor, reference, compute.Command{
		Args: []string{
			"sh", "-c", writeUploadScript, "write-upload",
			parentDestinationDirectory,
			temporaryFilePath,
			strconv.FormatUint(uint64(directoryUmask), 8),
		},
		Stdin: content,
	})
}

func publishUploadFile(
	ctx context.Context,
	executor compute.CommandExecutor,
	reference compute.InstanceReference,
	temporaryFilePath string,
	destination string,
	mode fs.FileMode,
) error {
	return executeUploadCommand(ctx, executor, reference, compute.Command{
		Args: []string{
			"sh", "-c", publishUploadScript, "publish-upload",
			temporaryFilePath, destination, strconv.FormatUint(uint64(mode.Perm()), 8),
		},
	})
}

func executeUploadCommand(
	ctx context.Context,
	executor compute.CommandExecutor,
	reference compute.InstanceReference,
	command compute.Command,
) error {
	var stderr bytes.Buffer
	command.Stderr = &stderr

	result, err := executor.Execute(ctx, reference, command)
	if err != nil {
		return err
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("upload command exited with code %d: %s", result.ExitCode, strings.TrimSpace(stderr.String()))
	}
	return nil
}

type countingWriter struct {
	destination io.Writer
	written     int64
}

func (w *countingWriter) Write(data []byte) (int, error) {
	n, err := w.destination.Write(data)
	w.written += int64(n)
	return n, err
}
