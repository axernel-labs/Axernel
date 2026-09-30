package config

// RunnerConfig contains supervisor-owned executable paths, directories, and environment.
type RunnerConfig struct {
	RunnerExecutable  string
	SessionDirectory  string
	WorkingDirectory  string
	ArtifactDirectory string
	SupervisorURL     string
	BaseEnvironment   map[string]string
}
