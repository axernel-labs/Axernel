package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/gateway/bifrost"
	"github.com/Stackdome/Axernel-Strands/internal/modelcredentials"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/worker/modelprovider"
	apiequality "k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type RegisteredModelProvider struct {
	Provider bifrost.ProviderResponse
	Key      bifrost.ProviderKeyResponse
}

type ModelGatewayService interface {
	InternalSynchronizeProvider(ctx context.Context, providerID string) (modelprovider.SyncOutcome, error)
	InternalCheckProviderCredentials(ctx context.Context, providerID string) (retry bool, err error)
	InternalRemoveProvider(ctx context.Context, providerID string) error
	InternalSynchronizePolicy(ctx context.Context, policyID string) error
	InternalEnsureRunVirtualKey(ctx context.Context, input RunVirtualKeyInput) (*bifrost.VirtualKeyResponse, error)
	InternalRevokeRunVirtualKey(ctx context.Context, runID string) error
}

type RunVirtualKeyInput struct {
	RunID          string
	OrganisationID string
	Model          *models.ConfiguredModel
}

type ModelGateway interface {
	FindVirtualKeyByName(ctx context.Context, name string) (*bifrost.VirtualKeyResponse, bool, error)
	CreateVirtualKey(ctx context.Context, input bifrost.CreateVirtualKeyRequest) (*bifrost.VirtualKeyResponse, error)
	DeleteVirtualKey(ctx context.Context, virtualKeyID string) error
	GetCustomer(ctx context.Context, customerID string) (*bifrost.CustomerResponse, error)
	FindCustomerByName(ctx context.Context, customerName string) (*bifrost.CustomerResponse, error)
	CreateCustomer(ctx context.Context, input bifrost.CreateCustomerRequest) (*bifrost.CustomerResponse, error)
	UpdateCustomer(
		ctx context.Context,
		customerID string,
		input bifrost.UpdateCustomerRequest,
	) (*bifrost.CustomerResponse, error)
	GetProvider(ctx context.Context, providerName string) (*bifrost.ProviderResponse, error)
	CreateProvider(ctx context.Context, input bifrost.CreateProviderRequest) (*bifrost.ProviderResponse, error)
	ListProviderKeys(ctx context.Context, providerName string) ([]bifrost.ProviderKeyResponse, error)
	CreateProviderKey(
		ctx context.Context,
		providerName string,
		input bifrost.CreateProviderKeyRequest,
	) (*bifrost.ProviderKeyResponse, error)
	UpdateProviderKey(
		ctx context.Context,
		providerName string,
		keyID string,
		input bifrost.UpdateProviderKeyRequest,
	) (*bifrost.ProviderKeyResponse, error)
	DeleteProvider(ctx context.Context, providerName string) error
	ListPricingOverrides(ctx context.Context, providerName string) ([]bifrost.PricingOverrideResponse, error)
	CreatePricingOverride(
		ctx context.Context,
		input bifrost.PricingOverrideRequest,
	) (*bifrost.PricingOverrideResponse, error)
	UpdatePricingOverride(
		ctx context.Context,
		overrideID string,
		input bifrost.PricingOverrideRequest,
	) (*bifrost.PricingOverrideResponse, error)
	DeletePricingOverride(ctx context.Context, overrideID string) error
}

type ModelCredentialChecker interface {
	CheckAPIKey(ctx context.Context, format models.ModelAPIFormat, baseURL string, apiKey string) modelcredentials.Result
}

type ModelGatewayServiceSpec struct {
	ProvidersStore    stores.ModelProviderStore
	ModelsStore       stores.ConfiguredModelStore
	PoliciesStore     stores.ModelUsagePolicyStore
	SecretService     SecretService
	Gateway           ModelGateway
	CredentialChecker ModelCredentialChecker
	// Lets a provider's base URL be a private network address, such as a model server on the same network.
	AllowPrivateNetwork bool
}

type modelGatewayService struct {
	syncMutex           sync.Mutex
	providersStore      stores.ModelProviderStore
	modelsStore         stores.ConfiguredModelStore
	policiesStore       stores.ModelUsagePolicyStore
	secrets             SecretService
	gateway             ModelGateway
	credentials         ModelCredentialChecker
	allowPrivateNetwork bool
}

type providerRegistration struct {
	Provider bifrost.CreateProviderRequest
	KeyName  string
}

func NewModelGatewayService(spec ModelGatewayServiceSpec) ModelGatewayService {
	return &modelGatewayService{
		providersStore:      spec.ProvidersStore,
		modelsStore:         spec.ModelsStore,
		policiesStore:       spec.PoliciesStore,
		secrets:             spec.SecretService,
		gateway:             spec.Gateway,
		credentials:         spec.CredentialChecker,
		allowPrivateNetwork: spec.AllowPrivateNetwork,
	}
}

func (s *modelGatewayService) InternalSynchronizeProvider(
	ctx context.Context,
	providerID string,
) (modelprovider.SyncOutcome, error) {
	s.syncMutex.Lock()
	defer s.syncMutex.Unlock()

	provider, apiKey, err := s.loadProviderCredentials(ctx, providerID)
	if err != nil {
		return "", err
	}

	registered, syncErr := s.synchronizeProvider(ctx, provider, apiKey)
	recorded, err := s.recordSynchronizationResult(ctx, provider, registered, syncErr)
	switch {
	case err != nil:
		return "", errors.Join(syncErr, err)
	case !recorded:
		return modelprovider.SyncOutcomeChanged, nil
	case isPermanentSyncFailure(syncErr):
		return modelprovider.SyncOutcomeRejected, nil
	case syncErr != nil:
		return "", syncErr
	default:
		return modelprovider.SyncOutcomeSynced, nil
	}
}

func (s *modelGatewayService) InternalCheckProviderCredentials(ctx context.Context, providerID string) (bool, error) {
	provider, apiKey, err := s.loadProviderCredentials(ctx, providerID)
	if err != nil {
		return false, err
	}
	baseURL, err := bifrostProviderBaseURL(provider.BaseURL)
	if err != nil {
		return false, err
	}

	result := s.credentials.CheckAPIKey(ctx, provider.APIFormat, baseURL, apiKey)
	meta.SetStatusCondition(&provider.Status.Conditions, credentialsCondition(provider.Generation, result))
	if _, err := s.providersStore.RecordStatus(ctx, provider.ID, provider.Generation, provider.Status); err != nil {
		return false, err
	}
	return result.Outcome == modelcredentials.Retryable, nil
}

func credentialsCondition(generation int64, result modelcredentials.Result) metav1.Condition {
	condition := metav1.Condition{
		Type:               models.ModelProviderCredentialsVerifiedCondition,
		ObservedGeneration: generation,
	}
	switch result.Outcome {
	case modelcredentials.Accepted:
		condition.Status = metav1.ConditionTrue
		condition.Reason = models.ModelProviderReasonCredentialsAccepted
		condition.Message = "The provider accepted the API key."
	case modelcredentials.Rejected:
		condition.Status = metav1.ConditionFalse
		condition.Reason = models.ModelProviderReasonCredentialsRejected
		condition.Message = "The provider rejected the API key. Replace it with a valid key."
	case modelcredentials.Retryable:
		condition.Status = metav1.ConditionUnknown
		condition.Reason = models.ModelProviderReasonCredentialsCheckRetrying
		condition.Message = "Could not check the API key yet: " + result.Detail + ". Retrying."
	default:
		condition.Status = metav1.ConditionUnknown
		condition.Reason = models.ModelProviderReasonCredentialsUnchecked
		condition.Message = "Could not check the API key: " + result.Detail + "."
	}
	return condition
}

func (s *modelGatewayService) InternalRemoveProvider(ctx context.Context, providerID string) error {
	s.syncMutex.Lock()
	defer s.syncMutex.Unlock()

	providerName := bifrostProviderName(providerID)
	if err := s.removePricingOverrides(ctx, providerName); err != nil {
		return err
	}

	err := s.gateway.DeleteProvider(ctx, providerName)
	if bifrost.IsNotFound(err) {
		return nil
	}
	return err
}

func (s *modelGatewayService) loadProviderCredentials(
	ctx context.Context,
	providerID string,
) (*models.ModelProvider, string, error) {
	provider, err := s.providersStore.Get(ctx, providerID)
	if err != nil {
		return nil, "", err
	}
	if provider.IsRetired() {
		return nil, "", apperrors.ModelProviderRetired(provider.ID)
	}

	apiKey, err := s.secrets.ResolveInternal(ctx, provider.OrgID, *provider.CredentialSecretID, modelProviderAPIKey)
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
	registration, err := buildProviderRegistration(*provider, s.allowPrivateNetwork)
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

	if err := s.synchronizeModelPrices(ctx, provider.ID, registered.ProviderName); err != nil {
		return nil, err
	}

	return &RegisteredModelProvider{
		Provider: *registered,
		Key:      *key,
	}, nil
}

func (s *modelGatewayService) synchronizeModelPrices(ctx context.Context, providerID, providerName string) error {
	configuredModels, err := s.modelsStore.ListActiveForProvider(ctx, providerID)
	if err != nil {
		return err
	}

	wanted := make([]bifrost.PricingOverrideRequest, 0, len(configuredModels))
	for _, model := range configuredModels {
		override, err := buildPricingOverride(providerName, model)
		if err != nil {
			return err
		}
		wanted = append(wanted, override)
	}

	return s.synchronizePricingOverrides(ctx, providerName, wanted)
}

type pricingOverrideChanges struct {
	toCreate []bifrost.PricingOverrideRequest
	toUpdate []pricingOverrideUpdate
	toDelete []string
}

type pricingOverrideUpdate struct {
	OverrideID string
	Override   bifrost.PricingOverrideRequest
}

func (s *modelGatewayService) removePricingOverrides(ctx context.Context, providerName string) error {
	return s.synchronizePricingOverrides(ctx, providerName, nil)
}

func (s *modelGatewayService) synchronizePricingOverrides(
	ctx context.Context,
	providerName string,
	wanted []bifrost.PricingOverrideRequest,
) error {
	current, err := s.gateway.ListPricingOverrides(ctx, providerName)
	if err != nil {
		return err
	}

	changes := planPricingOverrideChanges(current, wanted)

	for _, overrideID := range changes.toDelete {
		if err := s.deletePricingOverride(ctx, overrideID); err != nil {
			return err
		}
	}
	for _, update := range changes.toUpdate {
		if _, err := s.gateway.UpdatePricingOverride(ctx, update.OverrideID, update.Override); err != nil {
			return err
		}
	}
	for _, override := range changes.toCreate {
		if _, err := s.gateway.CreatePricingOverride(ctx, override); err != nil {
			return err
		}
	}

	return nil
}

func planPricingOverrideChanges(
	current []bifrost.PricingOverrideResponse,
	wanted []bifrost.PricingOverrideRequest,
) pricingOverrideChanges {
	var changes pricingOverrideChanges

	currentByPattern := make(map[string]bifrost.PricingOverrideResponse, len(current))
	for _, existing := range current {
		if _, duplicate := currentByPattern[existing.Pattern]; duplicate {
			changes.toDelete = append(changes.toDelete, existing.ID)
			continue
		}
		currentByPattern[existing.Pattern] = existing
	}

	for _, override := range wanted {
		existing, found := currentByPattern[override.Pattern]
		delete(currentByPattern, override.Pattern)

		switch {
		case !found:
			changes.toCreate = append(changes.toCreate, override)
		case !pricingOverrideMatches(existing, override):
			changes.toUpdate = append(changes.toUpdate, pricingOverrideUpdate{
				OverrideID: existing.ID,
				Override:   override,
			})
		}
	}

	for _, unwanted := range currentByPattern {
		changes.toDelete = append(changes.toDelete, unwanted.ID)
	}

	return changes
}

func (s *modelGatewayService) deletePricingOverride(ctx context.Context, overrideID string) error {
	err := s.gateway.DeletePricingOverride(ctx, overrideID)
	if bifrost.IsNotFound(err) {
		return nil
	}
	return err
}

func (s *modelGatewayService) synchronizeProviderKey(
	ctx context.Context,
	registration providerRegistration,
	apiKey string,
) (*bifrost.ProviderKeyResponse, error) {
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
	key *bifrost.ProviderKeyResponse,
	apiKey string,
) (*bifrost.ProviderKeyResponse, error) {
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
) (bool, error) {
	condition := metav1.Condition{
		Type:               models.ModelProviderGatewaySyncedCondition,
		ObservedGeneration: provider.Generation,
	}

	switch {
	case isPermanentSyncFailure(syncErr):
		condition.Status = metav1.ConditionFalse
		condition.Reason = models.ModelProviderReasonSyncRejected
		condition.Message = syncRejectionMessage(syncErr)
	case syncErr != nil:
		condition.Status = metav1.ConditionFalse
		condition.Reason = models.ModelProviderReasonSyncFailed
		condition.Message = "Gateway synchronization failed and will be retried."
	default:
		provider.Status.GatewayProviderName = registered.Provider.ProviderName
		provider.Status.GatewayKeyID = registered.Key.ID
		condition.Status = metav1.ConditionTrue
		condition.Reason = models.ModelProviderReasonSynced
		condition.Message = "Provider configuration synchronized with the gateway."
	}

	meta.SetStatusCondition(&provider.Status.Conditions, condition)
	return s.providersStore.RecordStatus(ctx, provider.ID, provider.Generation, provider.Status)
}

func (s *modelGatewayService) findProviderKey(
	ctx context.Context,
	providerName string,
	keyName string,
) (*bifrost.ProviderKeyResponse, error) {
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
) (*bifrost.ProviderResponse, error) {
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

func (s *modelGatewayService) InternalSynchronizePolicy(
	ctx context.Context,
	policyID string,
) error {
	s.syncMutex.Lock()
	defer s.syncMutex.Unlock()

	policy, err := s.policiesStore.Get(ctx, policyID)
	if err != nil {
		return err
	}

	customer, syncErr := s.synchronizePolicy(ctx, policy)
	statusErr := s.recordPolicySynchronizationResult(ctx, policy, customer, syncErr)
	return errors.Join(syncErr, statusErr)
}

func (s *modelGatewayService) synchronizePolicy(
	ctx context.Context,
	policy *models.ModelUsagePolicy,
) (*bifrost.CustomerResponse, error) {
	customer, err := s.ensurePolicyCustomer(ctx, policy)
	if err != nil {
		return nil, err
	}

	return s.synchronizeCustomerBudget(ctx, policy, customer)
}

func (s *modelGatewayService) ensurePolicyCustomer(
	ctx context.Context,
	policy *models.ModelUsagePolicy,
) (*bifrost.CustomerResponse, error) {
	if policy.Status.GatewayCustomerID != "" {
		return s.gateway.GetCustomer(ctx, policy.Status.GatewayCustomerID)
	}

	customerName := bifrostCustomerName(policy.OrgID)
	customer, err := s.gateway.FindCustomerByName(ctx, customerName)
	if err != nil {
		return nil, err
	}
	if customer != nil {
		return customer, nil
	}

	customer, err = s.gateway.CreateCustomer(ctx, bifrost.CreateCustomerRequest{
		CustomerName: customerName,
	})
	if !bifrost.IsAlreadyExists(err) {
		return customer, err
	}

	existing, lookupErr := s.gateway.FindCustomerByName(ctx, customerName)
	if lookupErr != nil {
		return nil, lookupErr
	}
	if existing != nil {
		return existing, nil
	}

	return nil, err
}

func (s *modelGatewayService) InternalEnsureRunVirtualKey(
	ctx context.Context,
	input RunVirtualKeyInput,
) (*bifrost.VirtualKeyResponse, error) {
	expected, err := s.buildRunVirtualKeyRequest(ctx, input)
	if err != nil {
		return nil, err
	}

	current, err := s.ensureVirtualKey(ctx, expected)
	if err != nil {
		return nil, err
	}

	if err := verifyRunVirtualKey(current, expected); err != nil {
		return nil, err
	}

	return current, nil
}

func (s *modelGatewayService) InternalRevokeRunVirtualKey(
	ctx context.Context,
	runID string,
) error {
	name := bifrostRunVirtualKeyName(runID)

	key, found, err := s.gateway.FindVirtualKeyByName(ctx, name)
	switch {
	case err != nil:
		return fmt.Errorf("find virtual key for run %s: %w", runID, err)
	case !found:
		return nil
	}

	err = s.gateway.DeleteVirtualKey(ctx, key.ID)
	switch {
	case err == nil:
		return nil
	case bifrost.IsNotFound(err):
		return nil
	default:
		return fmt.Errorf("revoke virtual key for run %s: %w", runID, err)
	}
}

func (s *modelGatewayService) buildRunVirtualKeyRequest(
	ctx context.Context,
	input RunVirtualKeyInput,
) (bifrost.CreateVirtualKeyRequest, error) {
	provider, err := s.providersStore.Get(ctx, input.Model.ProviderID)
	if err != nil {
		return bifrost.CreateVirtualKeyRequest{}, err
	}

	if !provider.IsGatewaySynced() {
		return bifrost.CreateVirtualKeyRequest{}, fmt.Errorf(
			"model provider %s is awaiting gateway synchronization", provider.ID,
		)
	}

	budgetCustomerID, err := s.organisationBudgetCustomerID(ctx, input.OrganisationID)
	if err != nil {
		return bifrost.CreateVirtualKeyRequest{}, err
	}

	return bifrost.CreateVirtualKeyRequest{
		VirtualKeyName: bifrostRunVirtualKeyName(input.RunID),
		CustomerID:     budgetCustomerID,
		ProviderConfigs: []bifrost.VirtualKeyProviderRequest{
			{
				ProviderName:   provider.Status.GatewayProviderName,
				AllowedModels:  []string{input.Model.ModelID},
				ProviderKeyIDs: []string{provider.Status.GatewayKeyID},
			},
		},
	}, nil
}

func (s *modelGatewayService) organisationBudgetCustomerID(
	ctx context.Context,
	orgID string,
) (*string, error) {
	policy, err := s.policiesStore.GetForOrganisation(ctx, orgID)
	switch {
	case apperrors.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, err
	case !policy.IsGatewaySynced():
		return nil, fmt.Errorf("model usage policy %s is awaiting gateway synchronization", policy.ID)
	default:
		return &policy.Status.GatewayCustomerID, nil
	}
}

func (s *modelGatewayService) ensureVirtualKey(
	ctx context.Context,
	expected bifrost.CreateVirtualKeyRequest,
) (*bifrost.VirtualKeyResponse, error) {
	key, found, err := s.gateway.FindVirtualKeyByName(ctx, expected.VirtualKeyName)
	if err != nil {
		return nil, err
	}
	if found {
		return key, nil
	}

	key, createErr := s.gateway.CreateVirtualKey(ctx, expected)
	if !bifrost.IsAlreadyExists(createErr) {
		return key, createErr
	}

	key, found, err = s.gateway.FindVirtualKeyByName(ctx, expected.VirtualKeyName)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, createErr
	}

	return key, nil
}

func (s *modelGatewayService) synchronizeCustomerBudget(
	ctx context.Context,
	policy *models.ModelUsagePolicy,
	customer *bifrost.CustomerResponse,
) (*bifrost.CustomerResponse, error) {
	budget := bifrost.BudgetRequest{
		MaxLimitUSD:   policy.MaxLimitUSD,
		ResetDuration: policy.ResetDuration,
	}

	switch len(customer.Budgets) {
	case 0:
	case 1:
		current := customer.Budgets[0]
		if current.MaxLimitUSD == policy.MaxLimitUSD &&
			current.ResetDuration == policy.ResetDuration {
			return customer, nil
		}
		budget.ID = current.ID
	default:
		return nil, fmt.Errorf(
			"Bifrost customer %s has multiple budgets; expected one Axernel-managed budget",
			customer.ID,
		)
	}

	budgets := []bifrost.BudgetRequest{budget}
	updated, err := s.gateway.UpdateCustomer(ctx, customer.ID, bifrost.UpdateCustomerRequest{
		Budgets: &budgets,
	})
	if err != nil {
		return nil, err
	}
	if len(updated.Budgets) != 1 {
		return nil, fmt.Errorf("Bifrost customer %s did not return its synchronized budget", customer.ID)
	}

	return updated, nil
}

func (s *modelGatewayService) recordPolicySynchronizationResult(
	ctx context.Context,
	policy *models.ModelUsagePolicy,
	customer *bifrost.CustomerResponse,
	syncErr error,
) error {
	condition := metav1.Condition{
		Type:               models.ModelUsagePolicyGatewaySyncedCondition,
		ObservedGeneration: policy.Generation,
	}

	switch {
	case syncErr != nil:
		condition.Status = metav1.ConditionFalse
		condition.Reason = models.ModelUsagePolicyReasonSyncFailed
		condition.Message = "Gateway synchronization failed."
	default:
		policy.Status.GatewayCustomerID = customer.ID
		policy.Status.GatewayBudgetID = customer.Budgets[0].ID
		condition.Status = metav1.ConditionTrue
		condition.Reason = models.ModelUsagePolicyReasonSynced
		condition.Message = "Model usage policy synchronized with the gateway."
	}

	meta.SetStatusCondition(&policy.Status.Conditions, condition)
	updated, err := s.policiesStore.RecordGatewaySyncStatus(ctx, policy.ID, policy.Generation, policy.Status)
	if err != nil {
		return err
	}
	if !updated {
		return fmt.Errorf("model usage policy %s changed or was removed during gateway synchronization", policy.ID)
	}

	return nil
}
func verifyProviderRegistration(actual bifrost.ProviderResponse, expected bifrost.CreateProviderRequest) error {
	switch {
	case actual.ProviderName != expected.ProviderName:
		return providerRegistrationMismatch(expected.ProviderName, "name")
	case actual.NetworkConfig.BaseURL != expected.NetworkConfig.BaseURL:
		return providerRegistrationMismatch(expected.ProviderName, "base URL")
	case actual.CustomProviderConfig == nil:
		return providerRegistrationMismatch(expected.ProviderName, "API format")
	case actual.CustomProviderConfig.BaseProviderType != expected.CustomProviderConfig.BaseProviderType:
		return providerRegistrationMismatch(expected.ProviderName, "API format")
	case actual.IgnoreProviderCost != expected.IgnoreProviderCost:
		return providerRegistrationMismatch(expected.ProviderName, "provider-cost setting")
	default:
		return nil
	}
}

func isPermanentSyncFailure(err error) bool {
	return bifrost.IsRejected(err) ||
		apperrors.IsCode(err, apperrors.CodeInvalidConfiguration) ||
		apperrors.IsCode(err, apperrors.CodeInvalidRequest)
}

func syncRejectionMessage(err error) string {
	message := "The gateway rejected the synchronization request"
	var apiError *bifrost.APIError
	var applicationError *apperrors.Error
	switch {
	case errors.As(err, &apiError) && apiError.UpstreamMessage() != "":
		message += ": " + strings.TrimSuffix(apiError.UpstreamMessage(), ".")
	case errors.As(err, &applicationError):
		message += ": " + strings.TrimSuffix(applicationError.Message, ".")
	}
	return fmt.Sprintf(
		"%s. Checked again every %d minutes.",
		message,
		int(modelprovider.PeriodicReconcileInterval.Minutes()),
	)
}

func providerRegistrationMismatch(providerName string, field string) error {
	return &apperrors.Error{
		Code:    apperrors.CodeInvalidConfiguration,
		Message: fmt.Sprintf("Bifrost provider %q has a different %s than expected.", providerName, field),
	}
}

func buildProviderRegistration(provider models.ModelProvider, allowPrivateNetwork bool) (providerRegistration, error) {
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
				BaseURL:             baseURL,
				AllowPrivateNetwork: allowPrivateNetwork,
			},
			CustomProviderConfig: bifrost.CustomProviderConfig{
				BaseProviderType: baseProvider,
			},
			IgnoreProviderCost: true,
		},
		KeyName: bifrostProviderKeyName(providerName),
	}, nil
}

func buildPricingOverride(providerName string, model models.ConfiguredModel) (bifrost.PricingOverrideRequest, error) {
	pricing := model.Spec.Pricing

	input, err := perTokenPrice(pricing.InputPerMillionTokens)
	if err != nil {
		return bifrost.PricingOverrideRequest{}, err
	}
	output, err := perTokenPrice(pricing.OutputPerMillionTokens)
	if err != nil {
		return bifrost.PricingOverrideRequest{}, err
	}
	cacheRead, err := optionalPerTokenPrice(pricing.CacheReadPerMillionTokens)
	if err != nil {
		return bifrost.PricingOverrideRequest{}, err
	}
	cacheWrite, err := optionalPerTokenPrice(pricing.CacheWritePerMillionTokens)
	if err != nil {
		return bifrost.PricingOverrideRequest{}, err
	}

	return bifrost.PricingOverrideRequest{
		Name:         bifrostPricingOverrideName(model.ID),
		ScopeKind:    bifrost.PricingScopeProvider,
		ProviderName: providerName,
		MatchType:    bifrost.PricingMatchExact,
		Pattern:      model.ModelID,
		RequestTypes: []bifrost.RequestType{bifrost.RequestTypeChatCompletion, bifrost.RequestTypeResponses},
		Patch: bifrost.PricingPatch{
			InputCostPerToken:           input,
			OutputCostPerToken:          output,
			CacheReadInputTokenCost:     cacheRead,
			CacheCreationInputTokenCost: cacheWrite,
		},
	}, nil
}

func perTokenPrice(perMillionTokens string) (float64, error) {
	price, err := strconv.ParseFloat(perMillionTokens, 64)
	if err != nil {
		return 0, fmt.Errorf("parse model price %q: %w", perMillionTokens, err)
	}
	return price / 1_000_000, nil
}

func optionalPerTokenPrice(perMillionTokens *string) (*float64, error) {
	if perMillionTokens == nil {
		return nil, nil
	}

	price, err := perTokenPrice(*perMillionTokens)
	if err != nil {
		return nil, err
	}
	return &price, nil
}

func pricingOverrideMatches(current bifrost.PricingOverrideResponse, wanted bifrost.PricingOverrideRequest) bool {
	patch, err := current.Patch()
	return err == nil &&
		current.Name == wanted.Name &&
		current.ScopeKind == wanted.ScopeKind &&
		current.MatchType == wanted.MatchType &&
		slices.Equal(current.RequestTypes, wanted.RequestTypes) &&
		apiequality.Semantic.DeepEqual(patch, wanted.Patch)
}

func bifrostPricingOverrideName(configuredModelID string) string {
	return "axernel-model-" + configuredModelID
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

func bifrostCustomerName(orgID string) string {
	return "axernel-org-" + orgID
}

func bifrostRunVirtualKeyName(runID string) string {
	return "axernel-run-" + runID
}

func verifyRunVirtualKey(current *bifrost.VirtualKeyResponse, expected bifrost.CreateVirtualKeyRequest) error {
	switch {
	case current.VirtualKeyName != expected.VirtualKeyName:
		return runVirtualKeyMismatch(expected.VirtualKeyName, "name")
	case !current.IsActive:
		return runVirtualKeyMismatch(expected.VirtualKeyName, "active state")
	case !budgetCustomerMatches(current.CustomerID, expected.CustomerID):
		return runVirtualKeyMismatch(expected.VirtualKeyName, "customer")
	case current.AllowAllProviders || len(current.ProviderConfigs) != 1:
		return runVirtualKeyMismatch(expected.VirtualKeyName, "provider access")
	case current.Value == "":
		return runVirtualKeyMismatch(expected.VirtualKeyName, "credential")
	}

	actualAccess := current.ProviderConfigs[0]
	expectedAccess := expected.ProviderConfigs[0]

	switch {
	case actualAccess.ProviderName != expectedAccess.ProviderName:
		return runVirtualKeyMismatch(expected.VirtualKeyName, "provider")
	case !slices.Equal(actualAccess.AllowedModels, expectedAccess.AllowedModels):
		return runVirtualKeyMismatch(expected.VirtualKeyName, "allowed models")
	case actualAccess.AllowAllKeys || len(actualAccess.Keys) != 1:
		return runVirtualKeyMismatch(expected.VirtualKeyName, "provider-key access")
	case actualAccess.Keys[0].KeyID != expectedAccess.ProviderKeyIDs[0]:
		return runVirtualKeyMismatch(expected.VirtualKeyName, "provider key")
	default:
		return nil
	}
}

func budgetCustomerMatches(currentCustomerID, wantedCustomerID *string) bool {
	if currentCustomerID == nil {
		// Key was created before the organisation had a policy; the run stays uncapped.
		return true
	}
	return wantedCustomerID != nil && *currentCustomerID == *wantedCustomerID
}

func runVirtualKeyMismatch(name string, field string) error {
	return apperrors.ModelGatewayAccessInvalid(fmt.Sprintf(
		"Run virtual key %q has an unexpected %s.", name, field,
	))
}
