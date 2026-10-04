package skills

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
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

	sourceRoot, err := os.OpenRoot(skill.Directory)
	if err != nil {
		return err
	}
	defer sourceRoot.Close()

	installedSkillRoot, err := installationRoot.OpenRoot(skill.Name)
	if err != nil {
		return err
	}
	defer installedSkillRoot.Close()

	return copySkillDirectory(sourceRoot, installedSkillRoot, spec)
}

func copySkillDirectory(sourceRoot, installedSkillRoot *os.Root, spec InstallSpec) error {
	return fs.WalkDir(sourceRoot.FS(), ".", func(relativePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		switch {
		case entry.IsDir():
			if err := installedSkillRoot.MkdirAll(relativePath, 0755); err != nil {
				return err
			}
			return installedSkillRoot.Chown(relativePath, spec.OwnerUID, spec.OwnerGID)
		case entry.Type().IsRegular():
			return copySkillFile(sourceRoot, installedSkillRoot, relativePath, spec)
		default:
			return fmt.Errorf("%w: %s must be a regular file or directory", ErrInvalidSkillSource, relativePath)
		}
	})
}

func copySkillFile(sourceRoot, installedSkillRoot *os.Root, relativePath string, spec InstallSpec) error {
	sourceFile, err := sourceRoot.Open(relativePath)
	if err != nil {
		return err
	}
	defer sourceFile.Close()
	sourceInfo, err := sourceFile.Stat()
	if err != nil {
		return err
	}

	const executeBits os.FileMode = 0111
	isExecutable := sourceInfo.Mode().Perm()&executeBits != 0
	permissions := os.FileMode(0644) // Owner can read/write; everyone else can read.
	if isExecutable {
		permissions = 0755 // Everyone can also execute; only the owner can write.
	}
	installedFile, err := installedSkillRoot.OpenFile(relativePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, permissions)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(installedFile, sourceFile)
	if copyErr != nil {
		return errors.Join(copyErr, installedFile.Close())
	}
	ownershipErr := installedFile.Chown(spec.OwnerUID, spec.OwnerGID)
	return errors.Join(ownershipErr, installedFile.Close())
}
