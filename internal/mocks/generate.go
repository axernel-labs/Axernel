package mocks

//go:generate -command mockgen go run go.uber.org/mock/mockgen@v0.6.0 -package=mocks
//go:generate mockgen -destination=mock_run_creation_stores.go ../stores SessionStore,AgentVersionStore,AtomicExecutor
//go:generate mockgen -destination=mock_mcp_stores.go ../stores SessionMCPCredentialsStore,MCPConnectionStore,MCPAuthorizationStore
//go:generate mockgen -destination=mock_permission_service.go ../auth PermissionService
