package services

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
	"github.com/google/uuid"
)

type EnvironmentSecretInput = validator.EnvironmentSecretInput

type CreateProjectSecretInput struct {
	Name        string
	Description string
	Data        models.SecretData
}

type UpdateProjectSecretInput struct {
	BaseVersion int
	Name        string
	Description string
	Data        models.SecretData
}

type SecretService interface {
	CreateForProject(ctx context.Context, projectID string, input CreateProjectSecretInput) (*models.ProjectSecret, error)
	ListForProject(
		ctx context.Context,
		projectID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.ProjectSecret], error)
	GetForProject(ctx context.Context, projectID, secretID string) (*models.ProjectSecret, error)
	UpdateForProject(
		ctx context.Context,
		projectID string,
		secretID string,
		input UpdateProjectSecretInput,
	) (*models.ProjectSecret, error)
	DeleteForProject(ctx context.Context, projectID, secretID string) error
	ListVersionsForProject(
		ctx context.Context,
		projectID string,
		secretID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.ProjectSecretVersion], error)
	GetVersionForProject(ctx context.Context, projectID, secretID, versionID string) (*models.ProjectSecretVersion, error)
	PinEnvironmentSecretsForProject(
		ctx context.Context,
		projectID string,
		inputs []EnvironmentSecretInput,
	) ([]models.EnvironmentSecret, error)
	InternalDecryptEnvironmentSecrets(
		ctx context.Context,
		secrets []models.EnvironmentSecret,
	) (map[string]string, error)

	CreateInternal(ctx context.Context, orgID *string, name string, data models.SecretData) (*models.OrganisationSecret, error)
	UpdateInternal(ctx context.Context, orgID *string, secretID string, data models.SecretData) error
	DeleteInternal(ctx context.Context, orgID *string, secretID string) error
	ResolveInternal(ctx context.Context, orgID *string, secretID string, key string) (string, error)
	ResolveInternalData(ctx context.Context, orgID *string, secretID string) (models.SecretData, error)
}

type SecretServiceSpec struct {
	PermissionService         auth.PermissionService
	OrganisationSecretStore   stores.OrganisationSecretStore
	ProjectSecretStore        stores.ProjectSecretStore
	ProjectSecretVersionStore stores.ProjectSecretVersionStore
	EncryptionService         EncryptionService
	Validator                 validator.ProjectSecretValidator
	AtomicExecutor            stores.AtomicExecutor
}

type secretService struct {
	permissions           auth.PermissionService
	organisationSecrets   stores.OrganisationSecretStore
	projectSecrets        stores.ProjectSecretStore
	projectSecretVersions stores.ProjectSecretVersionStore
	encryption            EncryptionService
	validator             validator.ProjectSecretValidator
	atomicExecutor        stores.AtomicExecutor
}

func NewSecretService(spec SecretServiceSpec) SecretService {
	return &secretService{
		permissions:           spec.PermissionService,
		organisationSecrets:   spec.OrganisationSecretStore,
		projectSecrets:        spec.ProjectSecretStore,
		projectSecretVersions: spec.ProjectSecretVersionStore,
		encryption:            spec.EncryptionService,
		validator:             spec.Validator,
		atomicExecutor:        spec.AtomicExecutor,
	}
}

func (s *secretService) CreateForProject(
	ctx context.Context,
	projectID string,
	input CreateProjectSecretInput,
) (*models.ProjectSecret, error) {
	if err := s.permissions.Check(ctx, auth.ProjectScope(projectID), "", auth.SecretCreate); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateCreate(input.Name, input.Data); err != nil {
		return nil, err
	}

	var secret *models.ProjectSecret
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		created, err := s.projectSecrets.Create(txCtx, &models.ProjectSecret{
			ProjectID:   projectID,
			Name:        input.Name,
			Description: input.Description,
		})
		if err != nil {
			return err
		}

		secret, err = s.publishProjectSecretVersion(txCtx, created, input.Data)
		return err
	})
	if err != nil {
		return nil, err
	}
	return secret, nil
}

func (s *secretService) ListForProject(
	ctx context.Context,
	projectID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ProjectSecret], error) {
	access, err := s.permissions.ListAccess(ctx, auth.ProjectScope(projectID), auth.ResourceSecrets)
	if err != nil {
		return nil, err
	}
	return s.projectSecrets.ListForProject(ctx, projectID, access, params)
}

func (s *secretService) GetForProject(
	ctx context.Context,
	projectID string,
	secretID string,
) (*models.ProjectSecret, error) {
	secret, err := s.projectSecrets.Get(ctx, secretID)
	if err != nil {
		return nil, apperrors.WithNotFoundMessage(err, "Secret not found.")
	}
	if secret.ProjectID != projectID {
		return nil, apperrors.NotFound("Secret not found.")
	}

	if err := s.permissions.Check(ctx, auth.ProjectScope(projectID), secret.ID, auth.SecretRead); err != nil {
		return nil, err
	}
	return secret, nil
}

func (s *secretService) UpdateForProject(
	ctx context.Context,
	projectID string,
	secretID string,
	input UpdateProjectSecretInput,
) (*models.ProjectSecret, error) {
	if err := s.validator.ValidateUpdate(input.Name, input.Data); err != nil {
		return nil, err
	}

	var secret *models.ProjectSecret
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.lockProjectSecret(txCtx, projectID, secretID, auth.SecretWrite)
		if err != nil {
			return err
		}
		if current.CurrentVersion.Version != input.BaseVersion {
			return apperrors.Conflict("secret", current.ID)
		}

		if err := s.projectSecrets.UpdateNameAndDescription(
			txCtx, current.ID, input.Name, input.Description,
		); err != nil {
			return err
		}

		changed, err := s.projectSecretDataChanged(current.CurrentVersion, input.Data)
		if err != nil {
			return err
		}
		if !changed {
			secret, err = s.projectSecrets.Get(txCtx, current.ID)
			return err
		}

		secret, err = s.publishProjectSecretVersion(txCtx, current, input.Data)
		return err
	})
	if err != nil {
		return nil, err
	}
	return secret, nil
}

func (s *secretService) DeleteForProject(ctx context.Context, projectID, secretID string) error {
	return s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		secret, err := s.lockProjectSecret(txCtx, projectID, secretID, auth.SecretDelete)
		if err != nil {
			return err
		}

		bound, err := s.projectSecrets.IsBound(txCtx, secret.ID)
		if err != nil {
			return err
		}
		if bound {
			return apperrors.SecretInUse(secret.ID)
		}
		return s.projectSecrets.Delete(txCtx, secret.ID)
	})
}

func (s *secretService) ListVersionsForProject(
	ctx context.Context,
	projectID string,
	secretID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.ProjectSecretVersion], error) {
	secret, err := s.GetForProject(ctx, projectID, secretID)
	if err != nil {
		return nil, err
	}
	return s.projectSecretVersions.ListForSecret(ctx, secret.ID, params)
}

func (s *secretService) GetVersionForProject(
	ctx context.Context,
	projectID string,
	secretID string,
	versionID string,
) (*models.ProjectSecretVersion, error) {
	secret, err := s.GetForProject(ctx, projectID, secretID)
	if err != nil {
		return nil, err
	}

	version, err := s.projectSecretVersions.Get(ctx, versionID)
	if err != nil {
		return nil, err
	}
	if version.ProjectSecretID != secret.ID {
		return nil, apperrors.NotFound("Secret version not found.")
	}
	return version, nil
}

func (s *secretService) PinEnvironmentSecretsForProject(
	ctx context.Context,
	projectID string,
	inputs []EnvironmentSecretInput,
) ([]models.EnvironmentSecret, error) {
	pinned := make([]models.EnvironmentSecret, 0, len(inputs))
	for _, input := range inputs {
		secret, err := s.projectSecrets.Get(ctx, input.SecretID)
		if apperrors.IsNotFound(err) || (err == nil && secret.ProjectID != projectID) {
			return nil, apperrors.InvalidRequest(fmt.Sprintf(
				"Secret %q for environment variable %q was not found in this project.", input.SecretID, input.Variable,
			))
		}
		if err != nil {
			return nil, err
		}

		if err := s.permissions.Check(ctx, auth.ProjectScope(projectID), secret.ID, auth.SecretExecute); err != nil {
			return nil, err
		}

		version, err := s.resolveProjectSecretVersion(ctx, secret, input.Version)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(version.Keys, input.Key) {
			return nil, apperrors.InvalidRequest(fmt.Sprintf(
				"Secret %q version %d has no key %q.", secret.Name, version.Version, input.Key,
			))
		}

		pinned = append(pinned, models.EnvironmentSecret{
			Variable:        input.Variable,
			SecretID:        secret.ID,
			SecretVersionID: version.ID,
			Version:         int32(version.Version),
			Key:             input.Key,
		})
	}
	return pinned, nil
}

func (s *secretService) InternalDecryptEnvironmentSecrets(
	ctx context.Context,
	secrets []models.EnvironmentSecret,
) (map[string]string, error) {
	values := make(map[string]string, len(secrets))
	for _, secret := range secrets {
		version, err := s.projectSecretVersions.Get(ctx, secret.SecretVersionID)
		if err != nil {
			return nil, err
		}

		data, err := s.decryptData(version.ID, version.EncryptedData)
		if err != nil {
			return nil, apperrors.Internal("Unable to resolve secret.", err)
		}

		value, exists := data[secret.Key]
		if !exists {
			return nil, apperrors.Internal(
				"Unable to resolve secret.",
				fmt.Errorf("secret version %s has no key %q", version.ID, secret.Key),
			)
		}
		values[secret.Variable] = value
	}
	return values, nil
}

func (s *secretService) lockProjectSecret(
	ctx context.Context,
	projectID string,
	secretID string,
	permission auth.Permission,
) (*models.ProjectSecret, error) {
	secret, err := s.projectSecrets.GetForUpdate(ctx, secretID)
	if err != nil {
		return nil, apperrors.WithNotFoundMessage(err, "Secret not found.")
	}
	if secret.ProjectID != projectID {
		return nil, apperrors.NotFound("Secret not found.")
	}

	if err := s.permissions.Check(ctx, auth.ProjectScope(projectID), secret.ID, permission); err != nil {
		return nil, err
	}
	return secret, nil
}

func (s *secretService) resolveProjectSecretVersion(
	ctx context.Context,
	secret *models.ProjectSecret,
	requestedVersion *int32,
) (*models.ProjectSecretVersion, error) {
	if requestedVersion != nil {
		version, err := s.projectSecretVersions.GetByVersion(ctx, secret.ID, int(*requestedVersion))
		if apperrors.IsNotFound(err) {
			return nil, apperrors.InvalidRequest(fmt.Sprintf(
				"Secret %q has no version %d.", secret.Name, *requestedVersion,
			))
		}
		return version, err
	}

	return secret.CurrentVersion, nil
}

func (s *secretService) projectSecretDataChanged(
	version *models.ProjectSecretVersion,
	data models.SecretData,
) (bool, error) {
	if data == nil {
		return false, nil
	}

	current, err := s.decryptData(version.ID, version.EncryptedData)
	if err != nil {
		return false, apperrors.Internal("Unable to update secret.", err)
	}
	return !maps.Equal(current, data), nil
}

func (s *secretService) publishProjectSecretVersion(
	ctx context.Context,
	secret *models.ProjectSecret,
	data models.SecretData,
) (*models.ProjectSecret, error) {
	versionNumber := 1
	if secret.CurrentVersion != nil {
		versionNumber = secret.CurrentVersion.Version + 1
	}

	version := &models.ProjectSecretVersion{
		ID:              uuid.NewString(),
		ProjectSecretID: secret.ID,
		Version:         versionNumber,
		Keys:            data.Keys(),
	}
	encryptedData, err := s.encryptData(version.ID, data)
	if err != nil {
		return nil, apperrors.Internal("Unable to save secret.", err)
	}
	version.EncryptedData = encryptedData

	if _, err := s.projectSecretVersions.Create(ctx, version); err != nil {
		return nil, err
	}
	if err := s.projectSecrets.SetCurrentVersion(ctx, secret.ID, version.ID); err != nil {
		return nil, err
	}
	return s.projectSecrets.Get(ctx, secret.ID)
}

func (s *secretService) CreateInternal(
	ctx context.Context,
	orgID *string,
	name string,
	data models.SecretData,
) (*models.OrganisationSecret, error) {
	secret := &models.OrganisationSecret{
		ID:       uuid.NewString(),
		OrgID:    orgID,
		Name:     name,
		Internal: true,
		Keys:     data.Keys(),
	}

	encryptedData, err := s.encryptData(secret.ID, data)
	if err != nil {
		return nil, apperrors.Internal("Unable to create secret.", err)
	}
	secret.EncryptedData = encryptedData

	if err := s.organisationSecrets.Create(ctx, secret); err != nil {
		return nil, err
	}
	return secret, nil
}

func (s *secretService) UpdateInternal(
	ctx context.Context,
	orgID *string,
	secretID string,
	data models.SecretData,
) error {
	secret, err := s.getInternal(ctx, orgID, secretID)
	if err != nil {
		return err
	}

	encryptedData, err := s.encryptData(secret.ID, data)
	if err != nil {
		return apperrors.Internal("Unable to update secret.", err)
	}
	return s.organisationSecrets.UpdateData(ctx, secret.ID, encryptedData, data.Keys())
}

func (s *secretService) DeleteInternal(
	ctx context.Context,
	orgID *string,
	secretID string,
) error {
	secret, err := s.organisationSecrets.Get(ctx, secretID)
	if apperrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	if !secret.Internal || !sameSecretOwner(secret.OrgID, orgID) {
		return apperrors.NotFound("Resource not found.")
	}

	return s.organisationSecrets.Delete(ctx, secret.ID)
}

func (s *secretService) ResolveInternal(ctx context.Context, orgID *string, secretID string, key string) (string, error) {
	data, err := s.ResolveInternalData(ctx, orgID, secretID)
	if err != nil {
		return "", err
	}

	value, exists := data[key]
	if !exists {
		return "", apperrors.NotFound("The requested credential key was not found.")
	}
	return value, nil
}

func (s *secretService) ResolveInternalData(
	ctx context.Context,
	orgID *string,
	secretID string,
) (models.SecretData, error) {
	secret, err := s.getInternal(ctx, orgID, secretID)
	if err != nil {
		return nil, err
	}

	data, err := s.decryptData(secret.ID, secret.EncryptedData)
	if err != nil {
		return nil, apperrors.Internal("Unable to resolve secret.", err)
	}
	return data, nil
}

func (s *secretService) getInternal(
	ctx context.Context,
	orgID *string,
	secretID string,
) (*models.OrganisationSecret, error) {
	secret, err := s.organisationSecrets.Get(ctx, secretID)
	if err != nil {
		return nil, err
	}
	if !secret.Internal || !sameSecretOwner(secret.OrgID, orgID) {
		return nil, apperrors.NotFound("Resource not found.")
	}
	return secret, nil
}

func (s *secretService) encryptData(bindingID string, data models.SecretData) ([]byte, error) {
	plaintext, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("encode secret data: %w", err)
	}

	encryptedData, err := s.encryption.Encrypt(plaintext, []byte(bindingID))
	if err != nil {
		return nil, fmt.Errorf("encrypt secret data: %w", err)
	}
	return encryptedData, nil
}

func (s *secretService) decryptData(bindingID string, encryptedData []byte) (models.SecretData, error) {
	plaintext, err := s.encryption.Decrypt(encryptedData, []byte(bindingID))
	if err != nil {
		return nil, fmt.Errorf("decrypt secret data: %w", err)
	}

	var data models.SecretData
	if err := json.Unmarshal(plaintext, &data); err != nil {
		return nil, fmt.Errorf("decode secret data: %w", err)
	}
	return data, nil
}

func sameSecretOwner(firstOrgID, secondOrgID *string) bool {
	if firstOrgID == nil || secondOrgID == nil {
		return firstOrgID == nil && secondOrgID == nil
	}
	return *firstOrgID == *secondOrgID
}
