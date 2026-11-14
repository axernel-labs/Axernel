package errors

import "fmt"

const (
	CodeMCPDiscoveryFailed               Code = "mcp_discovery_failed"
	CodeMCPRegistrationNotReady          Code = "mcp_registration_not_ready"
	CodeMCPAuthorizationAlreadyConnected Code = "mcp_authorization_already_connected"
	CodeMCPAuthorizationChanged          Code = "mcp_authorization_changed"
	CodeMCPOAuthConsentAlreadyGranted    Code = "mcp_oauth_consent_already_granted"
)

func MCPAuthorizationAlreadyConnected(authorizationID string) *Error {
	return &Error{
		Code:    CodeMCPAuthorizationAlreadyConnected,
		Message: fmt.Sprintf("MCP authorization %q is already connected.", authorizationID),
	}
}

func MCPAuthorizationChanged(authorizationID string) *Error {
	return &Error{
		Code:    CodeMCPAuthorizationChanged,
		Message: fmt.Sprintf("MCP authorization %q changed while connecting; retry the request.", authorizationID),
	}
}

func MCPOAuthConsentAlreadyGranted() *Error {
	return &Error{
		Code:    CodeMCPOAuthConsentAlreadyGranted,
		Message: "OAuth consent has already been granted; verify the authorization to complete the connection.",
	}
}

func MCPRegistrationNotReady(name string, state string) *Error {
	return &Error{
		Code: CodeMCPRegistrationNotReady,
		Message: fmt.Sprintf(
			"MCP registration %q is not ready; observed state is %q.",
			name,
			state,
		),
	}
}

func MCPDiscoveryFailed(cause error) *Error {
	return &Error{
		Code:    CodeMCPDiscoveryFailed,
		Message: "Unable to discover tools from the MCP server.",
		Cause:   cause,
	}
}
