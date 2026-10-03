package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/config"
)

const (
	runnerUID = 10001
	runnerGID = 10001
)

func prepareDirectories(cfg config.SupervisorConfig) error {
	directories := []struct {
		path string
		uid  int
		gid  int
		mode os.FileMode
	}{
		{filepath.Dir(cfg.DatabasePath), 0, 0, 0700},
		{cfg.Runner.WorkingDirectory, runnerUID, runnerGID, 0755},
		{cfg.Runner.ArtifactDirectory, runnerUID, runnerGID, 0755},
		{cfg.Runner.SessionDirectory, runnerUID, runnerGID, 0700},
	}

	for _, directory := range directories {
		if err := prepareDirectory(directory.path, directory.uid, directory.gid, directory.mode); err != nil {
			return fmt.Errorf("prepare directory %q: %w", directory.path, err)
		}
	}
	return nil
}

func prepareDirectory(path string, uid, gid int, mode os.FileMode) error {
	if err := os.MkdirAll(path, mode); err != nil {
		return err
	}
	if err := os.Chown(path, uid, gid); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}
