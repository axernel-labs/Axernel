package skills

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/adrg/frontmatter"
	"gopkg.in/yaml.v3"
)

const skillFileName = "SKILL.md"

type DiscoveredSkill struct {
	Name      string
	Directory string
}

func Discover(directory string) ([]DiscoveredSkill, error) {
	var skills []DiscoveredSkill
	directoriesByName := make(map[string]string)

	err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, walkErr error) error {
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

		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s must be a regular file", path)
		}

		name, err := readSkillName(path)
		if err != nil {
			return fmt.Errorf("read skill %s: %w", path, err)
		}
		skillDirectory := filepath.Dir(path)
		if previous, exists := directoriesByName[name]; exists {
			return fmt.Errorf("duplicate skill %q in %s and %s", name, previous, skillDirectory)
		}
		directoriesByName[name] = skillDirectory
		skills = append(skills, DiscoveredSkill{Name: name, Directory: skillDirectory})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("discover skills in %s: %w", directory, err)
	}
	if len(skills) == 0 {
		return nil, fmt.Errorf("no skills found in %s", directory)
	}
	return skills, nil
}

func readSkillName(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var metadata struct {
		Name string `yaml:"name"`
	}
	_, err = frontmatter.MustParse(file, &metadata,
		frontmatter.NewFormat("---", "---", yaml.Unmarshal))
	if err != nil {
		return "", fmt.Errorf("read YAML frontmatter: %w", err)
	}
	if strings.TrimSpace(metadata.Name) == "" {
		return "", fmt.Errorf("missing skill name")
	}
	return metadata.Name, nil
}
