package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/presenters"
	"github.com/axernel-labs/axernel/internal/services"
	"github.com/axernel-labs/axernel/internal/stores"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gopkg.in/yaml.v3"
)

func TestHandlers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Handlers")
}

var _ = Describe("Session MCP defaults", func() {
	It("returns reusable authorization IDs and only the connection ID for inline headers", func() {
		authorizationID := "authorization-1"
		secretID := "private-header-secret"
		session := services.SessionWithActivity{
			MCPDefaults: []models.SessionMCPCredentials{
				{ConnectionID: "connection-1", AuthorizationID: &authorizationID},
				{ConnectionID: "connection-2", HeadersSecretID: &secretID},
			},
		}

		response := httptest.NewRecorder()
		Expect(writeJSON(response, http.StatusOK, presenters.PresentSession(session))).To(Succeed())
		Expect(response.Body.String()).NotTo(ContainSubstring(secretID))

		var body map[string]json.RawMessage
		Expect(json.Unmarshal(response.Body.Bytes(), &body)).To(Succeed())
		Expect(body["mcpDefaults"]).To(MatchJSON(`[
			{"connectionId":"connection-1","authorizationId":"authorization-1"},
			{"connectionId":"connection-2"}
		]`))
	})

	It("returns an empty array when a session has no defaults", func() {
		session := services.SessionWithActivity{MCPDefaults: []models.SessionMCPCredentials{}}
		response := httptest.NewRecorder()
		Expect(writeJSON(response, http.StatusOK, presenters.PresentSession(session))).To(Succeed())

		var body map[string]json.RawMessage
		Expect(json.Unmarshal(response.Body.Bytes(), &body)).To(Succeed())
		Expect(body["mcpDefaults"]).To(MatchJSON(`[]`))
	})

	It("omits defaults from the session list", func() {
		sessions := &stores.PaginatedResult[services.SessionWithActivity]{
			Items: []services.SessionWithActivity{{Session: models.Session{ID: "session-1"}}},
		}
		response := httptest.NewRecorder()
		Expect(writeJSON(response, http.StatusOK, presenters.PresentSessionList(sessions))).To(Succeed())

		var body struct {
			Items []map[string]json.RawMessage `json:"items"`
		}
		Expect(json.Unmarshal(response.Body.Bytes(), &body)).To(Succeed())
		Expect(body.Items).To(HaveLen(1))
		Expect(body.Items[0]).NotTo(HaveKey("mcpDefaults"))
	})
})

var _ = Describe("API error codes", func() {
	It("lists in the OpenAPI contract every code a client can receive", func() {
		allCodes := []apperrors.Code{
			apperrors.CodeAccountExists, apperrors.CodeAlreadyExists, apperrors.CodeArtifactNotReady,
			apperrors.CodeArtifactSourceMismatch, apperrors.CodeArtifactSourceUnavailable,
			apperrors.CodeComputeInstanceClaimMismatch, apperrors.CodeComputeInstanceUnavailable,
			apperrors.CodeConfiguredModelInUse, apperrors.CodeConfiguredModelRetired, apperrors.CodeConflict,
			apperrors.CodeDatabaseUnavailable, apperrors.CodeFileTooLarge, apperrors.CodeForbidden,
			apperrors.CodeInputRequestSuperseded, apperrors.CodeInputRequired, apperrors.CodeInternal,
			apperrors.CodeInvalidConfiguration, apperrors.CodeInvalidRequest, apperrors.CodeLastOrganisationAdmin,
			apperrors.CodeMCPAuthorizationAlreadyConnected, apperrors.CodeMCPAuthorizationChanged,
			apperrors.CodeMCPAuthorizationDeleting, apperrors.CodeMCPAuthorizationInUse,
			apperrors.CodeMCPDiscoveryFailed, apperrors.CodeMCPOAuthConsentAlreadyGranted,
			apperrors.CodeMCPRegistrationNotReady, apperrors.CodeModelProviderInUse,
			apperrors.CodeModelProviderRetired, apperrors.CodeNotFound, apperrors.CodeOAuthEmailUnverified,
			apperrors.CodeOAuthProviderFailed, apperrors.CodeOAuthStateExpired, apperrors.CodeOAuthStateInvalid,
			apperrors.CodeReferencedResourceMissing, apperrors.CodeRequestTooLarge, apperrors.CodeSecretInUse,
			apperrors.CodeSessionClosed, apperrors.CodeSessionComputeInstanceMismatch,
			apperrors.CodeSessionHasUnfinishedRun, apperrors.CodeSignupDisabled, apperrors.CodeStreamNotReady,
			apperrors.CodeStreamSourceLost, apperrors.CodeStreamUnavailable, apperrors.CodeUnauthenticated,
		}

		// WriteError replaces the code of any 500 with internal_error, so only
		// codes with another status reach a client.
		var sentToClients []string
		for _, code := range allCodes {
			if errorStatusCode(code) != http.StatusInternalServerError {
				sentToClients = append(sentToClients, string(code))
			}
		}

		Expect(contractErrorCodes()).To(ContainElements(sentToClients))
	})
})

func contractErrorCodes() []string {
	raw, err := os.ReadFile("../../config/openapi.yaml")
	Expect(err).NotTo(HaveOccurred())

	var contract struct {
		Components struct {
			Schemas struct {
				APIError struct {
					Properties struct {
						Code struct {
							Enum []string `yaml:"enum"`
						} `yaml:"code"`
					} `yaml:"properties"`
				} `yaml:"APIError"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	Expect(yaml.Unmarshal(raw, &contract)).To(Succeed())
	return contract.Components.Schemas.APIError.Properties.Code.Enum
}
