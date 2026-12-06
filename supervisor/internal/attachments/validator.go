package attachments

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

var ErrInvalidAttachment = errors.New("invalid attachment")

type Validator interface {
	Validate(ctx context.Context, attachments []models.PreparedAttachment) error
}

type filesystemValidator struct {
	workspaceDirectory string
}

func NewFilesystemValidator(workspaceDirectory string) Validator {
	return &filesystemValidator{workspaceDirectory: workspaceDirectory}
}

func (v *filesystemValidator) Validate(ctx context.Context, attachments []models.PreparedAttachment) error {
	if len(attachments) == 0 {
		return nil
	}
	workspace, err := os.OpenRoot(v.workspaceDirectory)
	if err != nil {
		return fmt.Errorf("open attachment workspace: %w", err)
	}
	defer workspace.Close()

	for _, attachment := range attachments {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := v.validateFile(workspace, attachment); err != nil {
			return fmt.Errorf("validate attachment %q: %w", attachment.Name, err)
		}
	}
	return nil
}

func (v *filesystemValidator) validateFile(workspace *os.Root, attachment models.PreparedAttachment) error {
	relativePath, err := v.workspaceRelativePath(attachment.Path)
	if err != nil {
		return err
	}
	// os.Root prevents symlinks from escaping the workspace.
	info, err := workspace.Stat(relativePath)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: file %q does not exist: %w", ErrInvalidAttachment, attachment.Path, err)
	}
	if err != nil {
		return fmt.Errorf("inspect file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: attachment must be a regular file", ErrInvalidAttachment)
	}
	if attachment.SizeBytes != nil && info.Size() != *attachment.SizeBytes {
		return fmt.Errorf(
			"%w: size mismatch: expected %d bytes, found %d",
			ErrInvalidAttachment,
			*attachment.SizeBytes,
			info.Size(),
		)
	}
	if attachment.SHA256 == nil {
		return nil
	}
	file, err := workspace.Open(relativePath)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()
	return verifySHA256(file, *attachment.SHA256)
}

func (v *filesystemValidator) workspaceRelativePath(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("%w: attachment path must be absolute", ErrInvalidAttachment)
	}
	relativePath, err := filepath.Rel(v.workspaceDirectory, path)
	if err != nil {
		return "", err
	}
	if !filepath.IsLocal(relativePath) {
		return "", fmt.Errorf("%w: attachment path must stay inside the workspace", ErrInvalidAttachment)
	}
	return relativePath, nil
}

func verifySHA256(file io.Reader, expected string) error {
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return fmt.Errorf("hash attachment: %w", err)
	}
	if hex.EncodeToString(hash.Sum(nil)) != expected {
		return fmt.Errorf("%w: SHA-256 mismatch", ErrInvalidAttachment)
	}
	return nil
}
