package skills

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/adrg/frontmatter"
	"gopkg.in/yaml.v3"
)

const skillFileName = "SKILL.md"

var ErrInvalidSkillSource = errors.New("invalid skill source")

type DiscoveredSkill struct {
	Name              string
	SourceRoot        string
	RelativeDirectory string
}

func Discover(sourceDirectory string, skillRelativePath string) ([]DiscoveredSkill, error) {
	root, err := os.OpenRoot(sourceDirectory)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	if !filepath.IsLocal(skillRelativePath) {
		return nil, fmt.Errorf("%w: skill path must stay inside the source root", ErrInvalidSkillSource)
	}

	var skills []DiscoveredSkill
	directoriesByName := make(map[string]string)

	skillRelativePath = filepath.ToSlash(filepath.Clean(skillRelativePath))
	err = fs.WalkDir(root.FS(), skillRelativePath, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Name() != skillFileName {
			return nil
		}

		if !entry.Type().IsRegular() && entry.Type()&os.ModeSymlink == 0 {
			return fmt.Errorf("%w: %s must be a regular file", ErrInvalidSkillSource, path)
		}

		name, err := readSkillName(root, path)
		if err != nil {
			return fmt.Errorf("read skill %s: %w", path, err)
		}
		skillDirectory := filepath.Dir(path)
		if previous, exists := directoriesByName[name]; exists {
			return fmt.Errorf("%w: duplicate skill %q in %s and %s", ErrInvalidSkillSource, name, previous, skillDirectory)
		}
		directoriesByName[name] = skillDirectory
		skills = append(skills, DiscoveredSkill{
			Name:              name,
			SourceRoot:        sourceDirectory,
			RelativeDirectory: skillDirectory,
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("discover skills in %s: %w", sourceDirectory, err)
	}
	if len(skills) == 0 {
		return nil, fmt.Errorf("%w: no skills found in %s", ErrInvalidSkillSource, sourceDirectory)
	}
	return skills, nil
}

func readSkillName(root *os.Root, path string) (string, error) {
	file, _, err := openSkillFile(root, path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("read skill file: %w", err)
	}

	var metadata struct {
		Name string `yaml:"name"`
	}
	_, err = frontmatter.MustParse(bytes.NewReader(content), &metadata,
		frontmatter.NewFormat("---", "---", yaml.Unmarshal))
	if err != nil {
		return "", fmt.Errorf("%w: parse YAML frontmatter: %w", ErrInvalidSkillSource, err)
	}
	if strings.TrimSpace(metadata.Name) == "" {
		return "", fmt.Errorf("%w: missing skill name", ErrInvalidSkillSource)
	}
	return metadata.Name, nil
}
