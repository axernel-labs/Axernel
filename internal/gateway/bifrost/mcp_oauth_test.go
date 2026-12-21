package bifrost_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/axernel-labs/axernel/internal/gateway/bifrost"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestBifrostGateway(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Bifrost Gateway")
}

var _ = Describe("ForwardMCPOAuthCallback", func() {
	It("keeps the authorization code and state out of a transport error", func() {
		unreachable := httptest.NewServer(http.NotFoundHandler())
		unreachable.Close()
		client := bifrost.NewClient(bifrost.ClientSpec{AdminURL: unreachable.URL, HTTPClient: &http.Client{}})

		_, err := client.ForwardMCPOAuthCallback(context.Background(), "code=private-code&state=private-state")

		Expect(err).To(HaveOccurred())
		Expect(err.Error()).NotTo(ContainSubstring("private-code"))
		Expect(err.Error()).NotTo(ContainSubstring("private-state"))
		Expect(err.Error()).NotTo(ContainSubstring("/api/oauth/callback"))
	})
})

var _ = Describe("StartMCPOAuth", func() {
	It("recognises a private address the gateway blocked", func() {
		gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			body := `{"error":{"message":"OAuth discovery failed: blocked connection to non-public address 10.0.0.1"}}`
			_, _ = w.Write([]byte(body))
		}))
		defer gateway.Close()
		client := bifrost.NewClient(bifrost.ClientSpec{AdminURL: gateway.URL, HTTPClient: gateway.Client()})

		_, err := client.StartMCPOAuth(context.Background(), bifrost.StartMCPOAuthRequest{})

		Expect(bifrost.IsPrivateAddressBlocked(err)).To(BeTrue())
	})
})
