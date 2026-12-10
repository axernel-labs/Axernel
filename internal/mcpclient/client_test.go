package mcpclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestMCPClient(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "MCP Client")
}

var _ = Describe("Client", func() {
	var client *Client

	BeforeEach(func() {
		client = NewClient(ClientSpec{HTTPClient: &http.Client{}})
	})

	It("reports that the MCP server refused the credentials", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		DeferCleanup(server.Close)

		_, err := client.DiscoverTools(context.Background(), server.URL, map[string]string{"Authorization": "Bearer wrong"})

		Expect(errors.Is(err, ErrCredentialsRefused)).To(BeTrue())
	})

	It("does not report refused credentials when the MCP server cannot be reached", func() {
		server := httptest.NewServer(http.NotFoundHandler())
		server.Close()

		_, err := client.DiscoverTools(context.Background(), server.URL, nil)

		Expect(err).To(HaveOccurred())
		Expect(errors.Is(err, ErrCredentialsRefused)).To(BeFalse())
	})
})
