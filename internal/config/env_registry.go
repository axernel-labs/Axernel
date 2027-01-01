package config

var (
	EnvMaxArtifactsPerRun = IntVar(
		"MAX_ARTIFACTS_PER_RUN",
		"Maximum number of declared or dynamically collected artifacts per run",
		ptr(50),
		false,
	)

	EnvMaxFileSizeBytes = IntVar(
		"MAX_FILE_SIZE_BYTES",
		"Maximum uploaded file size in bytes",
		ptr(128*1024*1024),
		false,
	)

	EnvSignupDisabled = BoolVar(
		"SIGNUP_DISABLED",
		"Stop anyone from creating an account and organisation through the API",
		ptr(false),
		false,
	)

	EnvGitHubClientID = StringVar(
		"GITHUB_CLIENT_ID",
		"Client ID of the GitHub OAuth app used for GitHub sign-in",
		nil,
		false,
	)
	EnvGitHubClientSecret = StringVar(
		"GITHUB_CLIENT_SECRET",
		"Client secret of the GitHub OAuth app used for GitHub sign-in",
		nil,
		false,
	)
	EnvGitHubCallbackURL = StringVar(
		"GITHUB_CALLBACK_URL",
		"Public URL of /api/v1/auth/github/callback, as registered on the GitHub OAuth app",
		nil,
		false,
	)
	EnvGitHubURL = StringVar(
		"GITHUB_URL",
		"GitHub web URL for sign-in; change for GitHub Enterprise Server",
		ptr("https://github.com"),
		false,
	)
	EnvGitHubAPIURL = StringVar(
		"GITHUB_API_URL",
		"GitHub REST API URL for sign-in; change for GitHub Enterprise Server",
		ptr("https://api.github.com"),
		false,
	)

	EnvGatewayEnabled = BoolVar(
		"GATEWAY_ENABLED",
		"Route model and external MCP requests through the gateway",
		ptr(true),
		false,
	)

	EnvModelProviderAllowPrivateNetwork = BoolVar(
		"MODEL_PROVIDER_ALLOW_PRIVATE_NETWORK",
		"Allow model provider base URLs on a private network, such as a model server next to the platform",
		ptr(true),
		false,
	)

	EnvBifrostAdminURL      = StringVar("BIFROST_ADMIN_URL", "Bifrost management URL reachable by the backend", nil, false)
	EnvBifrostGatewayURL    = StringVar("BIFROST_GATEWAY_URL", "Bifrost gateway URL reachable by runners", nil, false)
	EnvBifrostAdminUsername = StringVar("BIFROST_ADMIN_USERNAME", "Bifrost management username", nil, false)
	EnvBifrostAdminPassword = StringVar("BIFROST_ADMIN_PASSWORD", "Bifrost management password", nil, false)

	EnvStorageBackend = StringVar(
		"STORAGE_BACKEND",
		"Storage backend: local or s3",
		nil,
		true,
	)
	EnvStorageLocalDirectory = StringVar(
		"STORAGE_LOCAL_DIRECTORY",
		"Directory for retained artifacts and checkpoints",
		nil,
		false,
	)
	EnvStorageS3Bucket = StringVar(
		"STORAGE_S3_BUCKET",
		"S3 bucket for retained artifacts and checkpoints",
		nil,
		false,
	)
	EnvStorageS3Region = StringVar(
		"STORAGE_S3_REGION",
		"S3 region",
		nil,
		false,
	)
	EnvStorageS3Endpoint = StringVar(
		"STORAGE_S3_ENDPOINT",
		"Optional endpoint for S3-compatible storage",
		nil,
		false,
	)
	EnvStorageS3ForcePathStyle = BoolVar(
		"STORAGE_S3_FORCE_PATH_STYLE",
		"Address the bucket through the URL path",
		ptr(false),
		false,
	)

	EnvAuthDisabled = BoolVar(
		"AUTH_DISABLED",
		"Run the API without authentication",
		ptr(false),
		false,
	)

	EnvPlatformEnvironmentsFile = StringVar(
		"PLATFORM_ENVIRONMENTS_FILE",
		"Path to the platform environments YAML file",
		nil,
		false,
	)

	EnvPlatformComputeProvidersFile = StringVar(
		"PLATFORM_COMPUTE_PROVIDERS_FILE",
		"Path to the platform compute providers YAML file",
		nil,
		false,
	)

	EnvPlatformModelsFile = StringVar(
		"PLATFORM_MODELS_FILE",
		"Path to the platform model providers and models YAML file",
		nil,
		false,
	)

	EnvEncryptionKey = StringVar("ENCRYPTION_KEY", "64 hexadecimal characters for stored secret encryption", nil, true)
	EnvJWTSecret     = StringVar("JWT_SECRET", "At least 32 bytes used to sign access tokens", nil, true)
	EnvLogLevel      = StringVar("LOG_LEVEL", "Logging level (debug, info, warn, error)", ptr("info"), false)
	EnvLogFormat     = StringVar("LOG_FORMAT", "Log output format (json or text)", ptr("json"), false)
	EnvAxernelEnv    = StringVar("AXERNEL_ENV", "Runtime environment (DEVELOPMENT, PRODUCTION)", ptr("DEVELOPMENT"), false)

	EnvServerBindAddress            = StringVar("SERVER_BIND_ADDRESS", "Server bind address and port", ptr("0.0.0.0:8000"), false)
	EnvPolicyRefreshIntervalSeconds = IntVar(
		"POLICY_REFRESH_INTERVAL_SECONDS",
		"Interval between authorization policy reloads",
		ptr(30),
		false,
	)

	EnvDBHost               = StringVar("DB_HOST", "PostgreSQL host", nil, true)
	EnvDBPort               = IntVar("DB_PORT", "PostgreSQL port", nil, true)
	EnvDBName               = StringVar("DB_NAME", "Database name", nil, true)
	EnvDBUsername           = StringVar("DB_USERNAME", "Database user", nil, true)
	EnvDBPassword           = StringVar("DB_PASSWORD", "Database password", nil, true)
	EnvDBSSLMode            = StringVar("DB_SSL_MODE", "SSL mode (disable or require)", ptr("disable"), false)
	EnvDBMaxConnections     = IntVar("DB_MAX_CONNECTIONS", "Maximum open database connections", ptr(50), false)
	EnvDBMaxIdleConnections = IntVar("DB_MAX_IDLE_CONNECTIONS", "Maximum idle database connections", ptr(2), false)
	EnvDBRootCertFile       = StringVar("DB_ROOT_CERT_FILE", "Root CA certificate path for SSL", nil, false)
)
