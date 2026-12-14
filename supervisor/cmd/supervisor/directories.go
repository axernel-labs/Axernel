package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/axernel-labs/axernel/supervisor/internal/config"
)

const (
	runnerUID = 10001
	runnerGID = 10001
)

// Sandbox layout (paths below are defaults):
//
//	/axernel/bin/                         Image-provided, root-owned executables
//	  supervisor
//	  pi-runner
//	  strands-runner
//	/axernel/state/supervisor/            Root-only supervisor storage
//	  supervisor.sqlite                  SQLite also creates WAL/SHM files here
//	/axernel/state/checkpoints/           Root-only captured checkpoints
//	  <runId>.tar.gz
//	/axernel/state/sessions/              Runner-owned native session storage
//	  <sessionId>/
//	    session/…                        Runner snapshots
//	    context/…                        Offloaded context
//	/axernel/skill-bundles/               Backend-staged archives
//	  review.zip
//	/workspace/                          Runner-owned task files; also HOME
//	  artifacts/<runId>/                 Each run's declared artifacts; earlier runs' stay
//	  .axernel/skills/                    Session skills (extraction not yet implemented)
//	    review/SKILL.md
//	/tmp/                               Disposable runtime and tool files
//
// This helper prepares the configured database parent, checkpoint, workspace,
// and session directory roots after mounts are attached. Existing files
// are not changed. Portable checkpoints retain workspace and sessions together; extracted
// skills are included in workspace, so their staging archives need not be retained.
func prepareDirectories(cfg config.SupervisorConfig) error {
	directories := []struct {
		path string
		uid  int
		gid  int
		mode os.FileMode
	}{
		{filepath.Dir(cfg.DatabasePath), 0, 0, 0700},
		{cfg.CheckpointDirectory, 0, 0, 0700},
		{cfg.Runner.WorkingDirectory, runnerUID, runnerGID, 0755},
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
