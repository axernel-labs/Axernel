package handlers

import (
	"net/http"
	"os"
	"testing"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gopkg.in/yaml.v3"
)

func TestHandlers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Handlers")
}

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
