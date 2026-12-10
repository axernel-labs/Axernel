package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

const (
	cliLoginLifetime      = 10 * time.Minute
	cliLoginPollInterval  = 5 * time.Second
	cliLoginCodeAttempts  = 3
	cliLoginTokenName     = "Axernel CLI"
	cliLoginTokenLifetime = 30 * 24 * time.Hour
)

type CLILoginService interface {
	Start(ctx context.Context) (StartedCLILogin, error)
	Approve(ctx context.Context, userCode string, scope models.CLILoginScope) error
	Decline(ctx context.Context, userCode string) error
	// Collect returns a nil token while approval is pending.
	Collect(ctx context.Context, deviceCode string) (*CreatedAPIToken, error)
}

type StartedCLILogin struct {
	UserCode     string
	DeviceCode   string
	ExpiresIn    int32
	PollInterval int32
}

type CLILoginServiceSpec struct {
	Attempts          stores.CLILoginAttemptStore
	PermissionService auth.PermissionService
	TokenValidator    validator.APITokenValidator
	APITokens         APITokenService
	AtomicExecutor    stores.AtomicExecutor
}

type cliLoginService struct {
	attempts       stores.CLILoginAttemptStore
	permissions    auth.PermissionService
	tokenValidator validator.APITokenValidator
	apiTokens      APITokenService
	atomicExecutor stores.AtomicExecutor
}

func NewCLILoginService(spec CLILoginServiceSpec) CLILoginService {
	return &cliLoginService{
		attempts:       spec.Attempts,
		permissions:    spec.PermissionService,
		tokenValidator: spec.TokenValidator,
		apiTokens:      spec.APITokens,
		atomicExecutor: spec.AtomicExecutor,
	}
}

func (s *cliLoginService) Start(ctx context.Context) (StartedCLILogin, error) {
	now := time.Now().UTC()
	if err := s.attempts.DeleteExpired(ctx, now); err != nil {
		return StartedCLILogin{}, err
	}

	for range cliLoginCodeAttempts {
		userCode := rand.Text()[:10]
		userCode = userCode[:5] + "-" + userCode[5:]
		deviceCode := rand.Text()
		err := s.attempts.Create(ctx, models.CLILoginAttempt{
			UserCodeHash:   hashCLIUserCode(userCode),
			DeviceCodeHash: hashCLILoginCode(deviceCode),
			ExpiresAt:      now.Add(cliLoginLifetime),
		})
		if apperrors.IsCode(err, apperrors.CodeAlreadyExists) {
			continue
		}
		if err != nil {
			return StartedCLILogin{}, err
		}
		return StartedCLILogin{
			UserCode:     userCode,
			DeviceCode:   deviceCode,
			ExpiresIn:    int32(cliLoginLifetime / time.Second),
			PollInterval: int32(cliLoginPollInterval / time.Second),
		}, nil
	}
	return StartedCLILogin{}, apperrors.Internal("Could not allocate CLI login codes.", nil)
}

func (s *cliLoginService) Approve(ctx context.Context, userCode string, scope models.CLILoginScope) error {
	identity, err := auth.RequireSession(ctx)
	if err != nil {
		return err
	}
	if err := s.permissions.Check(ctx, auth.OrganisationScope(scope.OrganisationID), "", auth.PersonalTokenCreate); err != nil {
		return err
	}
	if err := s.tokenValidator.Validate(ctx, models.APIToken{
		Name:               cliLoginTokenName,
		OwnerUserID:        identity.Principal.ID,
		OrgID:              scope.OrganisationID,
		ProjectScopes:      projectScopeRows(scope.ProjectIDs),
		ProjectGrants:      scope.ProjectGrants,
		OrganisationGrants: scope.OrganisationGrants,
	}); err != nil {
		return err
	}
	return s.attempts.RecordApproval(ctx, hashCLIUserCode(userCode), models.CLILoginApproval{
		UserID: identity.Principal.ID,
		Scope:  scope,
	})
}

func (s *cliLoginService) Decline(ctx context.Context, userCode string) error {
	if _, err := auth.RequireSession(ctx); err != nil {
		return err
	}
	return s.attempts.RecordDecline(ctx, hashCLIUserCode(userCode), time.Now().UTC())
}

func (s *cliLoginService) Collect(ctx context.Context, deviceCode string) (*CreatedAPIToken, error) {
	deviceCodeHash := hashCLILoginCode(deviceCode)
	var created *CreatedAPIToken
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		attempt, err := s.attempts.GetForUpdate(txCtx, deviceCodeHash)
		if err != nil {
			return err
		}
		if attempt.DeclinedAt != nil {
			return apperrors.Forbidden("CLI login was declined.")
		}
		if attempt.Approval == nil {
			return nil
		}

		created, err = s.apiTokens.CreateForCLILogin(txCtx, *attempt.Approval)
		if err != nil {
			return err
		}
		return s.attempts.Delete(txCtx, deviceCodeHash)
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// rand.Text draws from the base32 alphabet, so any other character the
// person typed is a separator.
func hashCLIUserCode(code string) string {
	return hashCLILoginCode(strings.Map(keepBase32, strings.ToUpper(code)))
}

func keepBase32(r rune) rune {
	if ('A' <= r && r <= 'Z') || ('2' <= r && r <= '7') {
		return r
	}
	return -1
}

func hashCLILoginCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}
