package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/Stackdome/Axernel-Strands/cmd/environment"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

const (
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 10 * time.Second
)

type apiServer struct {
	httpServer *http.Server
	logger     logger.Logger
}

func newAPIServer(env *environment.Env) (*apiServer, error) {
	if env.Name != environment.DevelopmentEnvironment {
		return nil, fmt.Errorf("authentication bypass is only allowed in development")
	}
	if !env.Config.Server.AuthDisabled {
		return nil, fmt.Errorf("authentication is not implemented")
	}

	return &apiServer{
		httpServer: &http.Server{
			Addr:              env.Config.Server.BindAddress,
			Handler:           withoutAuthentication(newRouter(env)),
			ReadHeaderTimeout: readHeaderTimeout,
		},
		logger: env.Logger,
	}, nil
}

func (s *apiServer) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.httpServer.Addr)
	if err != nil {
		return err
	}

	s.logger.Info(ctx, "backend listening on %s; authentication disabled", listener.Addr())

	stopped := make(chan error, 1)
	go func() {
		err := s.httpServer.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		stopped <- err
	}()

	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		return s.shutdown(stopped)
	}
}

func (s *apiServer) shutdown(stopped <-chan error) error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	shutdownErr := s.httpServer.Shutdown(ctx)
	if shutdownErr != nil {
		shutdownErr = errors.Join(shutdownErr, s.httpServer.Close())
	}

	return errors.Join(shutdownErr, <-stopped)
}
