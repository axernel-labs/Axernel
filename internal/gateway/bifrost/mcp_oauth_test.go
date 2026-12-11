package bifrost_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Stackdome/Axernel-Strands/internal/gateway/bifrost"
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
