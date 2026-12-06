package skills

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

type InstallSpec struct {
	InstallationDirectory string
	OwnerUID              int
	OwnerGID              int
}

type SkillAlreadyInstalledError struct {
	Name      string
	Directory string
}

func (e *SkillAlreadyInstalledError) Error() string {
	return fmt.Sprintf("skill %q is already installed at %s", e.Name, e.Directory)
}

func Install(discovered []DiscoveredSkill, spec InstallSpec) ([]string, error) {
	if err := validateSkillNames(discovered); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(spec.InstallationDirectory, 0755); err != nil {
		return nil, err
	}
	installationRoot, err := os.OpenRoot(spec.InstallationDirectory)
	if err != nil {
		return nil, err
	}
	defer installationRoot.Close()
	if err := installationRoot.Chown(".", spec.OwnerUID, spec.OwnerGID); err != nil {
		return nil, err
	}

	var installedDirectories []string
	for _, skill := range discovered {
		if err := installSkill(installationRoot, skill, spec); err != nil {
			return installedDirectories, fmt.Errorf("install skill %q: %w", skill.Name, err)
		}
		installedDirectories = append(installedDirectories, filepath.Join(spec.InstallationDirectory, skill.Name))
	}
	return installedDirectories, nil
}

func validateSkillNames(skills []DiscoveredSkill) error {
	usedNames := make(map[string]bool)
	for _, skill := range skills {
		if strings.TrimSpace(skill.Name) == "" || skill.Name == "." ||
			!filepath.IsLocal(skill.Name) || strings.ContainsAny(skill.Name, `/\`) {
			return fmt.Errorf("%w: skill name %q must be a single directory name", ErrInvalidSkillSource, skill.Name)
		}
		if usedNames[skill.Name] {
			return fmt.Errorf("%w: duplicate skill %q", ErrInvalidSkillSource, skill.Name)
		}
		usedNames[skill.Name] = true
	}
	return nil
}

func installSkill(installationRoot *os.Root, skill DiscoveredSkill, spec InstallSpec) (installErr error) {
	if err := installationRoot.Mkdir(skill.Name, 0755); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return &SkillAlreadyInstalledError{
				Name: skill.Name, Directory: filepath.Join(spec.InstallationDirectory, skill.Name),
			}
		}
		return err
	}
	defer func() {
		if installErr != nil {
			installErr = errors.Join(installErr, installationRoot.RemoveAll(skill.Name))
		}
	}()

	sourceRoot, err := os.OpenRoot(skill.SourceRoot)
	if err != nil {
		return err
	}
	defer sourceRoot.Close()

	destinationRoot, err := installationRoot.OpenRoot(skill.Name)
	if err != nil {
		return err
	}
	defer destinationRoot.Close()

	return copySkillDirectory(sourceRoot, destinationRoot, skill.RelativeDirectory, spec)
}

func copySkillDirectory(
	sourceRoot *os.Root,
	destinationRoot *os.Root,
	skillRelativePath string,
	spec InstallSpec,
) error {
	// WalkDir reports symlinks without following them; copySkillFile validates their targets.
	return fs.WalkDir(sourceRoot.FS(), skillRelativePath, func(sourcePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		destinationPath, err := filepath.Rel(skillRelativePath, sourcePath)
		if err != nil {
			return err
		}

		switch {
		case entry.IsDir():
			return createSkillDirectory(destinationRoot, destinationPath, spec)
		case entry.Type().IsRegular(), entry.Type()&os.ModeSymlink != 0:
			return copySkillFile(sourceRoot, destinationRoot, sourcePath, destinationPath, spec)
		default:
			return fmt.Errorf("%w: unsupported file type at %q", ErrInvalidSkillSource, sourcePath)
		}
	})
}

func createSkillDirectory(destinationRoot *os.Root, destinationPath string, spec InstallSpec) error {
	if err := destinationRoot.MkdirAll(destinationPath, 0755); err != nil {
		return err
	}
	return destinationRoot.Chown(destinationPath, spec.OwnerUID, spec.OwnerGID)
}

func copySkillFile(
	sourceRoot *os.Root,
	destinationRoot *os.Root,
	sourcePath string,
	destinationPath string,
	spec InstallSpec,
) error {
	sourceFile, sourceInfo, err := openSkillFile(sourceRoot, sourcePath)
	if err != nil {
		return err
	}
	defer sourceFile.Close()
	const executeBits os.FileMode = 0111
	isExecutable := sourceInfo.Mode().Perm()&executeBits != 0
	permissions := os.FileMode(0644) // Owner can read/write; everyone else can read.
	if isExecutable {
		permissions = 0755 // Everyone can also execute; only the owner can write.
	}
	destinationFile, err := destinationRoot.OpenFile(destinationPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, permissions)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(destinationFile, sourceFile)
	if copyErr != nil {
		return errors.Join(copyErr, destinationFile.Close())
	}
	ownershipErr := destinationFile.Chown(spec.OwnerUID, spec.OwnerGID)
	return errors.Join(ownershipErr, destinationFile.Close())
}

func openSkillFile(root *os.Root, path string) (*os.File, os.FileInfo, error) {
	info, err := root.Lstat(path)
	if err != nil {
		return nil, nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := root.Readlink(path)
		if err != nil {
			return nil, nil, err
		}
		if err := validateSymlinkTarget(path, target); err != nil {
			return nil, nil, err
		}
	}

	// Resolve links before opening, so directory links and special files are never read.
	info, err = root.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ELOOP) {
			return nil, nil, fmt.Errorf("%w: cannot resolve skill file %q: %w", ErrInvalidSkillSource, path, err)
		}
		return nil, nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, nil, fmt.Errorf(
			"%w: %q must resolve to a regular file; directory links are not supported",
			ErrInvalidSkillSource, path,
		)
	}

	// Open follows the complete link chain while keeping reads inside the source root.
	file, err := root.Open(path)
	if err != nil {
		return nil, nil, err
	}
	return file, info, nil
}
