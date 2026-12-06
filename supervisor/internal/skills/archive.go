package skills

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	archivezip "github.com/klauspost/compress/zip"
	"github.com/mholt/archives"
)

type archiveSymlink struct {
	Path   string
	Target string
}

// ExtractArchive writes into an empty staging directory owned by the caller.
// The caller removes staging after installation or failure.
func ExtractArchive(ctx context.Context, source models.SkillArchive, destination string) error {
	file, err := os.Open(source.Path)
	if err != nil {
		return fmt.Errorf("open skill archive: %w", err)
	}
	defer file.Close()

	if err := verifyArchiveHash(file, source.SHA256); err != nil {
		return err
	}
	extractor, err := archiveExtractor(source.Path)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(destination)
	if err != nil {
		return fmt.Errorf("open skill staging directory: %w", err)
	}
	defer root.Close()

	var links []archiveSymlink
	err = extractor.Extract(ctx, file, func(ctx context.Context, entry archives.FileInfo) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.Mode()&os.ModeSymlink != 0 {
			link := archiveSymlink{Path: entry.NameInArchive, Target: entry.LinkTarget}
			if err := validateSymlinkTarget(link.Path, link.Target); err != nil {
				return err
			}
			links = append(links, link)
			return nil
		}
		if err := extractEntry(root, entry); err != nil {
			return fmt.Errorf("extract %q: %w", entry.NameInArchive, err)
		}
		return nil
	})
	if err != nil {
		return classifyArchiveExtractionError(err)
	}
	return createArchiveSymlinks(root, links)
}

func classifyArchiveExtractionError(err error) error {
	switch {
	case errors.Is(err, archivezip.ErrFormat),
		errors.Is(err, archivezip.ErrAlgorithm),
		errors.Is(err, archivezip.ErrChecksum):
		return fmt.Errorf("%w: %w", ErrInvalidSkillSource, err)
	default:
		return err
	}
}

func verifyArchiveHash(file *os.File, expected string) error {
	if expected == "" {
		return nil
	}
	// Verify the archive hash
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return fmt.Errorf("hash skill archive: %w", err)
	}
	if hex.EncodeToString(hash.Sum(nil)) != expected {
		return fmt.Errorf("%w: archive SHA-256 does not match", ErrInvalidSkillSource)
	}
	_, err := file.Seek(0, io.SeekStart)
	return err
}

func archiveExtractor(path string) (archives.Extractor, error) {
	name := strings.ToLower(path)
	switch {
	case strings.HasSuffix(name, ".zip"):
		return archives.Zip{}, nil
	case strings.HasSuffix(name, ".tar.gz"), strings.HasSuffix(name, ".tgz"):
		return archives.CompressedArchive{
			Compression: archives.Gz{},
			Extraction:  archives.Tar{},
		}, nil
	default:
		return nil, fmt.Errorf("%w: unsupported skill archive format: %s", ErrInvalidSkillSource, path)
	}
}

func extractEntry(root *os.Root, entry archives.FileInfo) error {
	name := entry.NameInArchive
	if !filepath.IsLocal(name) {
		return fmt.Errorf("%w: path must stay inside the extraction directory", ErrInvalidSkillSource)
	}
	if entry.LinkTarget != "" {
		return fmt.Errorf("%w: links are not supported", ErrInvalidSkillSource)
	}
	switch {
	case entry.IsDir():
		return root.MkdirAll(name, 0755)
	case !entry.Mode().IsRegular():
		return fmt.Errorf("%w: only regular files and directories are supported", ErrInvalidSkillSource)
	}

	if err := root.MkdirAll(filepath.Dir(name), 0755); err != nil {
		return err
	}
	input, err := entry.Open()
	if err != nil {
		return err
	}
	defer input.Close()

	const executeBits os.FileMode = 0111
	isExecutable := entry.Mode().Perm()&executeBits != 0
	mode := os.FileMode(0644) // Owner can read/write; everyone else can read.
	if isExecutable {
		mode = 0755 // Everyone can also execute; only the owner can write.
	}
	output, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	return errors.Join(copyErr, output.Close())
}

func validateSymlinkTarget(linkPath string, target string) error {
	if !filepath.IsLocal(linkPath) {
		return fmt.Errorf("%w: link path %q must stay inside the source root", ErrInvalidSkillSource, linkPath)
	}
	if target == "" || filepath.IsAbs(target) ||
		!filepath.IsLocal(filepath.Join(filepath.Dir(linkPath), target)) {
		return fmt.Errorf("%w: link %q target must stay inside the source root", ErrInvalidSkillSource, linkPath)
	}
	return nil
}

func createArchiveSymlinks(root *os.Root, links []archiveSymlink) error {
	// Prepare every parent before creating links, so archive writes cannot traverse a link.
	for _, link := range links {
		if err := root.MkdirAll(filepath.Dir(link.Path), 0755); err != nil {
			return err
		}
	}
	for _, link := range links {
		if err := root.Symlink(link.Target, link.Path); err != nil {
			return fmt.Errorf("create archive link %q: %w", link.Path, err)
		}
	}
	return nil
}
