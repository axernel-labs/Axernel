package server

import (
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("supervisor authentication middleware", func() {
	It("rejects a request without a token", func() {
		handler := authenticate(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}), "supervisor-token")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/internal/v1/runs/run-1/submissions", nil))
		Expect(response.Code).To(Equal(http.StatusUnauthorized))
	})

	DescribeTable("checks the supervisor token on protected routes",
		func(authorization string, expected int) {
			handler := authenticate(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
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
