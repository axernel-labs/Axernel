package clientcmd

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	sdk "github.com/Stackdome/Axernel-Strands/sdk/go"
)

func TestApprovalURLStaysOnServer(t *testing.T) {
	server, err := parseServerURL("https://axernel.test")
	if err != nil {
		t.Fatal(err)
	}
	link, err := approvalURL(server, "/cli/approve")
	if err != nil || link != "https://axernel.test/cli/approve" {
		t.Fatalf("expected the same-server approval URL, got %q, %v", link, err)
	}
	for _, path := range []string{"https://other.test/cli/approve", "//other.test/cli/approve", "/%5cother.test"} {
		if _, err := approvalURL(server, path); err == nil {
			t.Errorf("accepted invalid approval path %q", path)
		}
	}
}

func TestCollectLoginRetriesWhilePending(t *testing.T) {
	var polls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request api.CollectCLILoginRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.DeviceCode != "private-code" {
			t.Error("collection did not send the private device code")
		}
		switch polls.Add(1) {
		case 1:
			w.WriteHeader(http.StatusAccepted)
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"token":{"id":"test","name":"Axernel CLI","displayPrefix":"axk_fixture","projectIds":[],"projectGrants":[],"organisationGrants":[],"createdAt":"2026-12-10T00:00:00Z"},"secret":"axk_fixture"}`))
		}
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	client := sdk.NewClient(sdk.ClientSpec{BaseURL: server.URL})
	created, err := collectLogin(ctx, client.API.AuthenticationApi, &api.CLILoginStartResponse{
		DeviceCode: "private-code", PollInterval: 1,
	})
	if err != nil || created.Secret != "axk_fixture" || polls.Load() != 2 {
		t.Fatalf("expected a token after two polls, got %d polls and error %v", polls.Load(), err)
	}
}
