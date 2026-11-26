package config

type SupervisorConfig struct {
	ListenAddress           string
	RunnerListenAddress     string
	DatabasePath            string
	CheckpointDirectory     string
	APIToken                string
	MaxConcurrentReconciles int
	Runner                  RunnerConfig
}
