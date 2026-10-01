package server

import (
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("supervisor authentication middleware", func() {
	DescribeTable("allows only the configured methods and route patterns without a token",
		func(method, path string, expected int) {
			handler := newAuthenticationMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}), "supervisor-token")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(method, path, nil))
			Expect(response.Code).To(Equal(expected))
		},
		Entry("read submissions", http.MethodGet, "/internal/v1/runs/run-1/submissions", http.StatusNoContent),
		Entry("submit", http.MethodPost, "/internal/v1/runs/run-1/submissions", http.StatusNoContent),
		Entry("MCP", http.MethodPost, "/internal/v1/runs/run-1/attempts/1/mcp", http.StatusNoContent),
		Entry("delete submissions", http.MethodDelete, "/internal/v1/runs/run-1/submissions", http.StatusUnauthorized),
		Entry("submission subpath", http.MethodGet, "/internal/v1/runs/run-1/submissions/extra", http.StatusUnauthorized),
		Entry("MCP subpath", http.MethodPost, "/internal/v1/runs/run-1/attempts/1/mcp/extra", http.StatusUnauthorized),
		Entry("run status", http.MethodGet, "/internal/v1/runs/run-1", http.StatusUnauthorized),
		Entry("unknown path", http.MethodGet, "/unknown", http.StatusUnauthorized),
	)

	DescribeTable("checks the supervisor token on protected routes",
		func(authorization string, expected int) {
			handler := newAuthenticationMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}), "supervisor-token")
			request := httptest.NewRequest(http.MethodGet, "/internal/v1/health", nil)
			request.Header.Set("Authorization", authorization)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			Expect(response.Code).To(Equal(expected))
		},
		Entry("valid token", "Bearer supervisor-token", http.StatusNoContent),
		Entry("wrong token", "Bearer another-token", http.StatusUnauthorized),
		Entry("missing bearer scheme", "supervisor-token", http.StatusUnauthorized),
	)
})
