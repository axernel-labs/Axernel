package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/Stackdome/Axernel-Strands/internal/bifrost"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type RegisteredModelProvider struct {
	Provider bifrost.Provider
	Key      bifrost.ProviderKey
}

type ModelGatewayService interface {
	InternalSynchronizeProvider(ctx context.Context, providerID string) error
}

type ModelProviderGateway interface {
	GetProvider(ctx context.Context, providerName string) (*bifrost.Provider, error)
	CreateProvider(ctx context.Context, input bifrost.CreateProviderRequest) (*bifrost.Provider, error)
	ListProviderKeys(ctx context.Context, providerName string) ([]bifrost.ProviderKey, error)
	CreateProviderKey(
		ctx context.Context,
		providerName string,
		input bifrost.CreateProviderKeyRequest,
	) (*bifrost.ProviderKey, error)
	UpdateProviderKey(
		ctx context.Context,
		providerName string,
		keyID string,
		input bifrost.UpdateProviderKeyRequest,
	) (*bifrost.ProviderKey, error)
}

type ModelGatewayServiceSpec struct {
	ProvidersStore stores.ModelProviderStore
	SecretService  SecretService
	Gateway        ModelProviderGateway
}

type modelGatewayService struct {
	syncMutex      sync.Mutex
	providersStore stores.ModelProviderStore
	secrets        SecretService
	gateway        ModelProviderGateway
}

func NewModelGatewayService(spec ModelGatewayServiceSpec) ModelGatewayService {
	return &modelGatewayService{
		providersStore: spec.ProvidersStore,
		secrets:        spec.SecretService,
		gateway:        spec.Gateway,
	}
}

func (s *modelGatewayService) InternalSynchronizeProvider(
	ctx context.Context,
	providerID string,
) error {
	s.syncMutex.Lock()
	defer s.syncMutex.Unlock()

	provider, apiKey, err := s.loadProviderCredentials(ctx, providerID)
	if err != nil {
		return err
	}

	registered, syncErr := s.synchronizeProvider(ctx, provider, apiKey)
	statusErr := s.recordSynchronizationResult(ctx, provider, registered, syncErr)
	return errors.Join(syncErr, statusErr)
}

func (s *modelGatewayService) loadProviderCredentials(
	ctx context.Context,
	providerID string,
) (*models.ModelProvider, string, error) {
	provider, err := s.providersStore.Get(ctx, providerID)
	if err != nil {
		return nil, "", err
	}

	apiKey, err := s.secrets.ResolveInternal(ctx, provider.OrgID, provider.CredentialSecretID, modelProviderAPIKey)
	if err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, "", apperrors.InvalidRequest("Model provider credentials must contain a nonempty apiKey.")
	}

	return provider, apiKey, nil
}

func (s *modelGatewayService) synchronizeProvider(
	ctx context.Context,
	provider *models.ModelProvider,
	apiKey string,
) (*RegisteredModelProvider, error) {
	registration, err := buildProviderRegistration(*provider)
	if err != nil {
		return nil, err
	}

	registered, err := s.ensureProvider(ctx, registration.Provider)
	if err != nil {
		return nil, err
	}

	if err := verifyProviderRegistration(*registered, registration.Provider); err != nil {
		return nil, err
	}

	key, err := s.synchronizeProviderKey(ctx, registration, apiKey)
	if err != nil {
		return nil, err
	}

	return &RegisteredModelProvider{
		Provider: *registered,
		Key:      *key,
	}, nil
}

func (s *modelGatewayService) synchronizeProviderKey(
	ctx context.Context,
	registration providerRegistration,
	apiKey string,
) (*bifrost.ProviderKey, error) {
	providerName := registration.Provider.ProviderName
	key, err := s.findProviderKey(ctx, providerName, registration.KeyName)
	if err != nil {
		return nil, err
	}
	if key != nil {
		return s.updateProviderCredential(ctx, providerName, key, apiKey)
	}

	key, err = s.gateway.CreateProviderKey(ctx, providerName, bifrost.CreateProviderKeyRequest{
		KeyName: registration.KeyName,
		Value:   bifrost.ProviderKeyValue{Value: apiKey},
		Models:  []string{bifrost.AllModels},
		Weight:  1,
	})
	if !bifrost.IsAlreadyExists(err) {
		return key, err
	}

	existing, lookupErr := s.findProviderKey(ctx, providerName, registration.KeyName)
	if lookupErr != nil {
		return nil, lookupErr
	}
	if existing != nil {
		return s.updateProviderCredential(ctx, providerName, existing, apiKey)
	}
	return nil, err
}

func (s *modelGatewayService) updateProviderCredential(
	ctx context.Context,
	providerName string,
	key *bifrost.ProviderKey,
	apiKey string,
) (*bifrost.ProviderKey, error) {
	return s.gateway.UpdateProviderKey(ctx, providerName, key.ID, bifrost.UpdateProviderKeyRequest{
		KeyName: key.KeyName,
		Value:   bifrost.ProviderKeyValue{Value: apiKey},
		Models:  key.Models,
		Weight:  key.Weight,
		Enabled: key.Enabled,
	})
}

func (s *modelGatewayService) recordSynchronizationResult(
	ctx context.Context,
	provider *models.ModelProvider,
	registered *RegisteredModelProvider,
	syncErr error,
) error {
	condition := metav1.Condition{
		Type:               models.ModelProviderGatewaySyncedCondition,
		ObservedGeneration: provider.Generation,
	}

	switch {
	case syncErr != nil:
		condition.Status = metav1.ConditionFalse
		condition.Reason = models.ModelProviderReasonSyncFailed
		condition.Message = "Gateway synchronization failed."
	default:
		provider.Status.GatewayProviderName = registered.Provider.ProviderName
		provider.Status.GatewayKeyID = registered.Key.ID
		condition.Status = metav1.ConditionTrue
		condition.Reason = models.ModelProviderReasonSynced
		condition.Message = "Provider configuration synchronized with the gateway."
	}

	meta.SetStatusCondition(&provider.Status.Conditions, condition)
	updated, err := s.providersStore.RecordGatewaySyncStatus(ctx, provider.ID, provider.Generation, provider.Status)
	if err != nil {
		return err
	}
	if !updated {
		return fmt.Errorf("model provider %s changed or was removed during gateway synchronization", provider.ID)
	}

	return nil
}

func (s *modelGatewayService) findProviderKey(
	ctx context.Context,
	providerName string,
	keyName string,
) (*bifrost.ProviderKey, error) {
	keys, err := s.gateway.ListProviderKeys(ctx, providerName)
	if err != nil {
		return nil, err
	}

	for _, key := range keys {
		if key.KeyName == keyName {
			return &key, nil
		}
	}
	return nil, nil
}

func (s *modelGatewayService) ensureProvider(
	ctx context.Context,
	expected bifrost.CreateProviderRequest,
) (*bifrost.Provider, error) {
	provider, err := s.gateway.GetProvider(ctx, expected.ProviderName)

	switch {
	case err == nil:
		return provider, nil
	case !bifrost.IsNotFound(err):
		return nil, err
	}

	provider, err = s.gateway.CreateProvider(ctx, expected)

	switch {
	case err == nil:
		return provider, nil
	case bifrost.IsAlreadyExists(err):
		return s.gateway.GetProvider(ctx, expected.ProviderName)
	default:
		return nil, err
	}
}

func verifyProviderRegistration(actual bifrost.Provider, expected bifrost.CreateProviderRequest) error {
	switch {
	case actual.ProviderName != expected.ProviderName:
		return providerRegistrationMismatch(expected.ProviderName, "name")
	case actual.NetworkConfig.BaseURL != expected.NetworkConfig.BaseURL:
		return providerRegistrationMismatch(expected.ProviderName, "base URL")
	case actual.CustomProviderConfig == nil:
		return providerRegistrationMismatch(expected.ProviderName, "API format")
	case actual.CustomProviderConfig.BaseProviderType != expected.CustomProviderConfig.BaseProviderType:
		return providerRegistrationMismatch(expected.ProviderName, "API format")
	default:
		return nil
	}
}

func providerRegistrationMismatch(providerName string, field string) error {
	return &apperrors.Error{
		Code:    apperrors.CodeInvalidConfiguration,
		Message: fmt.Sprintf("Bifrost provider %q has a different %s than expected.", providerName, field),
	}
}

type providerRegistration struct {
	Provider bifrost.CreateProviderRequest
	KeyName  string
}

func buildProviderRegistration(provider models.ModelProvider) (providerRegistration, error) {
	baseProvider, err := bifrostBaseProvider(provider.APIFormat)
	if err != nil {
		return providerRegistration{}, err
	}

	baseURL, err := bifrostProviderBaseURL(provider.BaseURL)
	if err != nil {
		return providerRegistration{}, err
	}

	providerName := bifrostProviderName(provider.ID)

	return providerRegistration{
		Provider: bifrost.CreateProviderRequest{
			ProviderName: providerName,
			NetworkConfig: bifrost.ProviderNetworkConfig{
				BaseURL: baseURL,
			},
			CustomProviderConfig: bifrost.CustomProviderConfig{
				BaseProviderType: baseProvider,
			},
		},
		KeyName: bifrostProviderKeyName(providerName),
	}, nil
}

func bifrostBaseProvider(format models.ModelAPIFormat) (bifrost.BaseProvider, error) {
	switch format {
	case models.ModelAPIFormatOpenAIChatCompletions:
		return bifrost.BaseProviderOpenAI, nil
	case models.ModelAPIFormatAnthropicMessages:
		return bifrost.BaseProviderAnthropic, nil
	default:
		return "", apperrors.InvalidRequest("Model provider API format is not supported by Bifrost.")
	}
}

// Bifrost appends /v1 to its endpoints. We remove it here so that we avoid a suffix like '/v1/v1'.
func bifrostProviderBaseURL(baseURL string) (string, error) {
	address, err := url.Parse(baseURL)
	if err != nil {
		return "", apperrors.InvalidRequest("Model provider base URL is invalid.")
	}

	providerPath := strings.TrimRight(address.Path, "/")
	providerPath = strings.TrimSuffix(providerPath, "/v1")

	if providerPath != address.Path {
		address.Path = providerPath
		address.RawPath = ""
	}

	return address.String(), nil
}

func bifrostProviderKeyName(providerName string) string {
	return providerName + "-credential"
}

func bifrostProviderName(providerID string) string {
	return "axernel-" + providerID
}
