package config

// RunnerConfig contains supervisor-owned directories and environment.
type RunnerConfig struct {
	SessionDirectory  string
	WorkingDirectory  string
	ArtifactDirectory string
	SupervisorURL     string
	ReasoningEffort   string
	BaseEnvironment   map[string]string
}
