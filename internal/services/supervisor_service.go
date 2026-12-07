package services

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	supervisor "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/Stackdome/Axernel-Strands/supervisor/sdk"
)

const supervisorReadinessTimeout = 3 * time.Second

type SupervisorService interface {
	OpenCheckpoint(ctx context.Context, instance *models.ComputeInstance, runID string) (io.ReadCloser, error)
	OpenEvents(
		ctx context.Context,
		instance *models.ComputeInstance,
		runID string,
		afterSequence int64,
	) (*sdk.Stream[supervisor.RunEvent], error)
	OpenAudit(
		ctx context.Context,
		instance *models.ComputeInstance,
		runID string,
		afterSequence int64,
	) (*sdk.Stream[supervisor.AuditRecord], error)
	CheckReady(ctx context.Context, instance *models.ComputeInstance) error
	GetRun(ctx context.Context, instance *models.ComputeInstance, runID string) (*supervisor.Run, bool, error)
	CancelRun(ctx context.Context, instance *models.ComputeInstance, runID string) (*supervisor.Run, bool, error)
	AssignRun(
		ctx context.Context,
		instance *models.ComputeInstance,
		runID string,
		assignment supervisor.AssignRunRequest,
	) (*supervisor.Run, error)
}

type SupervisorEndpointProvider interface {
	GetServiceEndpoint(ctx context.Context, instance *models.ComputeInstance, port int) (compute.Endpoint, error)
}

type SupervisorServiceSpec struct {
	ComputeProvider      SupervisorEndpointProvider
	SessionsStore        stores.SessionStore
	OrganisationResolver auth.OrganisationResolver
	SecretService        SecretService
	HTTPClient           *http.Client
}

type supervisorService struct {
	computeProvider      SupervisorEndpointProvider
	sessionsStore        stores.SessionStore
	organisationResolver auth.OrganisationResolver
	secrets              SecretService
	httpClient           *http.Client
}

func NewSupervisorService(spec SupervisorServiceSpec) SupervisorService {
	return &supervisorService{
		computeProvider:      spec.ComputeProvider,
		sessionsStore:        spec.SessionsStore,
		organisationResolver: spec.OrganisationResolver,
		secrets:              spec.SecretService,
		httpClient:           spec.HTTPClient,
	}
}

func (s *supervisorService) CheckReady(ctx context.Context, instance *models.ComputeInstance) error {
	client, err := s.clientForInstance(ctx, instance)
	if err != nil {
		return err
	}
	readinessCtx, cancel := context.WithTimeout(ctx, supervisorReadinessTimeout)
	defer cancel()
	_, _, err = client.API.DefaultApi.GetSupervisorStatus(readinessCtx).Execute()
	if err != nil {
		return fmt.Errorf("check supervisor readiness for instance %s: %w", instance.ID, err)
	}
	return nil
}

func (s *supervisorService) GetRun(
	ctx context.Context,
	instance *models.ComputeInstance,
	runID string,
) (*supervisor.Run, bool, error) {
	client, err := s.clientForInstance(ctx, instance)
	if err != nil {
		return nil, false, err
	}
	run, response, err := client.API.DefaultApi.GetRun(ctx, runID).Execute()
	if response != nil && response.StatusCode == http.StatusNotFound {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get supervisor run %s: %w", runID, err)
	}
	return run, true, nil
}

func (s *supervisorService) CancelRun(
	ctx context.Context,
	instance *models.ComputeInstance,
	runID string,
) (*supervisor.Run, bool, error) {
	client, err := s.clientForInstance(ctx, instance)
	if err != nil {
		return nil, false, err
	}

	run, response, err := client.API.DefaultApi.CancelRun(ctx, runID).Execute()
	if response != nil && response.StatusCode == http.StatusNotFound {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("cancel supervisor run %s: %w", runID, err)
	}

	return run, true, nil
}

func (s *supervisorService) AssignRun(
	ctx context.Context,
	instance *models.ComputeInstance,
	runID string,
	assignment supervisor.AssignRunRequest,
) (*supervisor.Run, error) {
	client, err := s.clientForInstance(ctx, instance)
	if err != nil {
		return nil, err
	}
	run, _, err := client.API.DefaultApi.AssignRun(ctx, runID).AssignRunRequest(assignment).Execute()
	if err != nil {
		return nil, fmt.Errorf("assign supervisor run %s: %w", runID, err)
	}
	return run, nil
}

func (s *supervisorService) clientForInstance(
	ctx context.Context,
	instance *models.ComputeInstance,
) (*sdk.Client, error) {
	reference := instance.Spec.SupervisorToken
	if reference == nil {
		return nil, fmt.Errorf("compute instance %s has no supervisor token reference", instance.ID)
	}
	session, err := s.sessionsStore.Get(ctx, instance.Spec.SessionID)
	if err != nil {
		return nil, err
	}
	organisationID, err := s.organisationResolver.OrganisationID(ctx, session.ProjectID)
	if err != nil {
		return nil, err
	}
	token, err := s.secrets.ResolveInternal(ctx, &organisationID, reference.SecretID, reference.SecretKeyName)
	if err != nil {
		return nil, err
	}

	endpoint, err := s.computeProvider.GetServiceEndpoint(ctx, instance, supervisorPort)
	if err != nil {
		return nil, err
	}
	client := sdk.NewClient(sdk.ClientSpec{
		BaseURL:    endpoint.URL,
		Token:      token,
		HTTPClient: s.httpClient,
	})
	for name, values := range endpoint.Headers {
		if strings.EqualFold(name, "Authorization") {
			return nil, fmt.Errorf("compute endpoint authorization conflicts with supervisor authorization")
		}
		client.API.GetConfig().AddDefaultHeader(name, strings.Join(values, ","))
	}
	return client, nil
}

func (s *supervisorService) OpenCheckpoint(
	ctx context.Context,
	instance *models.ComputeInstance,
	runID string,
) (io.ReadCloser, error) {
	client, err := s.clientForInstance(ctx, instance)
	if err != nil {
		return nil, err
	}
	return client.OpenCheckpoint(ctx, runID)
}

func (s *supervisorService) OpenEvents(
	ctx context.Context,
	instance *models.ComputeInstance,
	runID string,
	afterSequence int64,
) (*sdk.Stream[supervisor.RunEvent], error) {
	client, err := s.clientForInstance(ctx, instance)
	if err != nil {
		return nil, err
	}

	stream, err := client.StreamEvents(ctx, runID, afterSequence)
	if err != nil {
		return nil, fmt.Errorf(
			"open events for run %s on compute instance %s: %w",
			runID,
			instance.ID,
			err,
		)
	}
	return stream, nil
}

func (s *supervisorService) OpenAudit(
	ctx context.Context,
	instance *models.ComputeInstance,
	runID string,
	afterSequence int64,
) (*sdk.Stream[supervisor.AuditRecord], error) {
	client, err := s.clientForInstance(ctx, instance)
	if err != nil {
		return nil, err
	}

	stream, err := client.StreamAudit(ctx, runID, afterSequence)
	if err != nil {
		return nil, fmt.Errorf(
			"open audit for run %s on compute instance %s: %w",
			runID,
			instance.ID,
			err,
		)
	}
	return stream, nil
}
