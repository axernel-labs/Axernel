package validator

import (
	"context"
	"encoding/json"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type AgentValidator interface {
	ValidateSpec(ctx context.Context, spec models.AgentSpec) error
	ValidateModelSettings(settings models.AgentModelSettings, model models.ConfiguredModel) error
}

type MCPConnectionValidator interface {
	Validate(ctx context.Context, connection models.MCPConnection) error
	ValidateClientSecret(authentication models.MCPAuthentication, clientSecret *string) error
}

type MCPAuthorizationValidator interface {
	Validate(
		ctx context.Context,
		authorization models.MCPAuthorization,
		headers map[string]string,
	) error
}

type RunValidator interface {
	ValidateTimeoutMinutes(timeoutMinutes *int32) error
	ValidateCreateInput(
		ctx context.Context,
		sessionID string,
		idempotencyKey string,
		input models.RunInput,
		inputSchema json.RawMessage,
	) error
}
