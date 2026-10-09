//go:build integration

package integration

import (
	"encoding/json"
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"net"
	"net/http/httptest"

	"github.com/inference-gateway/tokenless/gateway"
)

type mockModel struct {
	server  *httptest.Server
	gateway *gateway.Server
	BaseURL string
}

func startModel(scenarioPath string) (*mockModel, error) {
	scenarios, err := gateway.LoadFile(scenarioPath)
	if err != nil {
		return nil, fmt.Errorf("load model scenario: %w", err)
	}
	// Listen beyond loopback so the sandbox can reach this host process.
	listener, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		return nil, fmt.Errorf("listen for model requests: %w", err)
	}
	handler := gateway.New(scenarios)
	server := httptest.NewUnstartedServer(handler)
	server.Listener = listener
	server.Start()

	port := listener.Addr().(*net.TCPAddr).Port
	return &mockModel{
		server:  server,
		gateway: handler,
		BaseURL: fmt.Sprintf("http://host.docker.internal:%d/v1", port),
	}, nil
}

func (m *mockModel) Close() {
	// A killed runner can leave a stalled request connected through Docker.
	m.server.CloseClientConnections()
	m.server.Close()
}

func (m *mockModel) ReportRequestsOnFailure() {
	if !CurrentSpecReport().Failed() {
		return
	}
	requests, err := json.MarshalIndent(m.gateway.Requests(), "", "  ")
	Expect(err).NotTo(HaveOccurred())
	AddReportEntry("model requests", string(requests), ReportEntryVisibilityAlways)
}

func startScenario(scenarioPath string) *mockModel {
	GinkgoHelper()
	model, err := startModel(scenarioPath)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(model.Close)
	DeferCleanup(model.ReportRequestsOnFailure)
	return model
}
