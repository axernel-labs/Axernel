package config

type SupervisorConfig struct {
	ListenAddress           string
	DatabasePath            string
	APIToken                string
	MaxConcurrentReconciles int
	Runner                  RunnerConfig
}
