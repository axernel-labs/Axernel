package errors

import "fmt"

const (
	CodeMCPAuthorizationInUse            Code = "mcp_authorization_in_use"
	CodeMCPAuthorizationDeleting         Code = "mcp_authorization_deleting"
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

func MCPCredentialsRefused(cause error) *Error {
	return &Error{
		Code:    CodeMCPDiscoveryFailed,
		Message: "The MCP server refused the credentials.",
		Cause:   cause,
	}
}

func MCPAuthorizationRequired(cause error) *Error {
	return &Error{
		Code:    CodeMCPDiscoveryFailed,
		Message: "The MCP server requires authorization.",
		Cause:   cause,
	}
}

func MCPAuthorizationDeleting(authorizationID string) *Error {
	return &Error{
		Code:    CodeMCPAuthorizationDeleting,
		Message: fmt.Sprintf("MCP authorization %q is being deleted.", authorizationID),
	}
}

func MCPAuthorizationInUse(authorizationID string) *Error {
	return &Error{
		Code:    CodeMCPAuthorizationInUse,
		Message: fmt.Sprintf("MCP authorization %q is used by an unfinished run.", authorizationID),
	}
}

func MCPOAuthAddressBlocked(cause error) *Error {
	return &Error{
		Code:    CodeInvalidRequest,
		Message: "The MCP gateway blocks OAuth to private network addresses, so the server was not contacted. Use a public address.",
		Cause:   cause,
	}
}

func MCPOAuthStartFailed(cause error) *Error {
	return &Error{
		Code:    CodeOAuthProviderFailed,
		Message: "The MCP server's authorization server refused the connection. Check the endpoint URL and OAuth settings.",
		Cause:   cause,
	}
}
