package errors

import "fmt"

const (
	CodeMCPDiscoveryFailed      Code = "mcp_discovery_failed"
	CodeMCPRegistrationNotReady Code = "mcp_registration_not_ready"
)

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
