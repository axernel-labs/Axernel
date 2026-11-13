package errors

const CodeMCPDiscoveryFailed Code = "mcp_discovery_failed"

func MCPDiscoveryFailed(cause error) *Error {
	return &Error{
		Code:    CodeMCPDiscoveryFailed,
		Message: "Unable to discover tools from the MCP server.",
		Cause:   cause,
	}
}
