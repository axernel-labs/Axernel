package services

import "context"

type MCPAccessService interface {
	InternalEnsureRunAccess(ctx context.Context, runID string) (*RunMCPAccess, error)
	InternalRevokeRunAccess(ctx context.Context, runID string) error
}

type RunMCPAccess struct {
	EndpointURL string
	Credential  MCPAccessCredential
}

type MCPAccessCredential struct {
	HeaderName  string
	ValuePrefix string
	Value       string
}
