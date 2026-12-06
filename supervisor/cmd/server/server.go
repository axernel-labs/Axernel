package server

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
)

type ServerSpec struct {
	APIToken          string
	SupervisorService services.SupervisorService
	RunService        services.RunService
	RunStreamService  services.RunStreamService
	SubmissionService services.SubmissionService
}

type Server struct {
	httpServer *http.Server
}

func NewBackendServer(listenAddress string, spec ServerSpec) (*Server, error) {
	if err := validateServerSpec(spec); err != nil {
		return nil, err
	}
	validated, err := newOpenAPIMiddleware(backendRoutes(spec))
	if err != nil {
		return nil, err
	}
	return &Server{httpServer: &http.Server{
		Addr:    listenAddress,
		Handler: authenticate(validated, spec.APIToken),
	}}, nil
}

func NewRunnerServer(listenAddress string, spec ServerSpec) (*Server, error) {
	if err := validateServerSpec(spec); err != nil {
		return nil, err
	}
	validated, err := newOpenAPIMiddleware(runnerRoutes(spec))
	if err != nil {
		return nil, err
	}
	return &Server{httpServer: &http.Server{
		Addr:    listenAddress,
		Handler: validated,
	}}, nil
}

func validateServerSpec(spec ServerSpec) error {
	if spec.SupervisorService == nil || spec.RunService == nil || spec.SubmissionService == nil || spec.RunStreamService == nil ||
		spec.APIToken == "" {
		return errors.New(
			"supervisor service, run service, stream service, submission service, and supervisor API token are required",
		)
	}
	return nil
}

func (s *Server) Listen() (net.Listener, error) {
	return net.Listen("tcp", s.httpServer.Addr)
}

func (s *Server) Serve(listener net.Listener) error {
	err := s.httpServer.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) Close() error {
	return s.httpServer.Close()
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.httpServer.Handler.ServeHTTP(w, r)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
