package modelcredentials

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Stackdome/Axernel-Strands/internal/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestModelCredentials(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Model Credentials")
}

var _ = Describe("Checker", func() {
	var localChecker *Checker

	BeforeEach(func() {
		localChecker = NewChecker(CheckerSpec{AllowPrivateNetwork: true})
	})

	answering := func(status int) *httptest.Server {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}))
		DeferCleanup(server.Close)
		return server
	}

	DescribeTable("classifies the provider's answer",
		func(status int, expected Outcome) {
			server := answering(status)
			result := localChecker.CheckAPIKey(context.Background(), models.ModelAPIFormatOpenAIChatCompletions, server.URL, "key")
			Expect(result.Outcome).To(Equal(expected))
		},
		Entry("401 rejects the key", http.StatusUnauthorized, Rejected),
		Entry("403 rejects the key", http.StatusForbidden, Rejected),
		Entry("400 accepts the key", http.StatusBadRequest, Accepted),
		Entry("422 accepts the key", http.StatusUnprocessableEntity, Accepted),
		Entry("429 is retried", http.StatusTooManyRequests, Retryable),
		Entry("503 is retried", http.StatusServiceUnavailable, Retryable),
		Entry("404 cannot be checked", http.StatusNotFound, Uncheckable),
		Entry("a redirect cannot be checked", http.StatusFound, Uncheckable),
	)

	DescribeTable("sends an empty request with the key where the API format expects it",
		func(format models.ModelAPIFormat, path string, header string, value string) {
			var received *http.Request
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				received = r
				w.WriteHeader(http.StatusBadRequest)
			}))
			DeferCleanup(server.Close)

			localChecker.CheckAPIKey(context.Background(), format, server.URL, "secret-key")

			Expect(received.Method).To(Equal(http.MethodPost))
			Expect(received.URL.Path).To(Equal(path))
			Expect(received.Header.Get(header)).To(Equal(value))
		},
		Entry("OpenAI chat completions", models.ModelAPIFormatOpenAIChatCompletions, "/v1/chat/completions", "Authorization", "Bearer secret-key"),
		Entry("Anthropic messages", models.ModelAPIFormatAnthropicMessages, "/v1/messages", "x-api-key", "secret-key"),
	)

	It("retries a provider it cannot reach", func() {
		server := answering(http.StatusOK)
		server.Close()

		result := localChecker.CheckAPIKey(context.Background(), models.ModelAPIFormatOpenAIChatCompletions, server.URL, "key")

		Expect(result.Outcome).To(Equal(Retryable))
	})

	It("cannot check a provider whose TLS certificate is not trusted", func() {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
		}))
		DeferCleanup(server.Close)

		result := localChecker.CheckAPIKey(context.Background(), models.ModelAPIFormatOpenAIChatCompletions, server.URL, "key")

		Expect(result.Outcome).To(Equal(Uncheckable))
	})

	It("never contacts a link-local address", func() {
		result := localChecker.CheckAPIKey(context.Background(), models.ModelAPIFormatOpenAIChatCompletions, "http://169.254.169.254", "key")

		Expect(result.Outcome).To(Equal(Uncheckable))
		Expect(result.Detail).To(ContainSubstring("not checked"))
	})

	It("does not contact a private address unless allowed", func() {
		requests := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			requests++
			w.WriteHeader(http.StatusBadRequest)
		}))
		DeferCleanup(server.Close)
		publicOnly := NewChecker(CheckerSpec{})

		result := publicOnly.CheckAPIKey(context.Background(), models.ModelAPIFormatOpenAIChatCompletions, server.URL, "key")

		Expect(result.Outcome).To(Equal(Uncheckable))
		Expect(result.Detail).To(ContainSubstring("not checked"))
		Expect(requests).To(BeZero())
	})
})
