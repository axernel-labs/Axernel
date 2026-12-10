package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/Stackdome/Axernel-Strands/cmd/environment"
	contract "github.com/Stackdome/Axernel-Strands/config"
	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

const (
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 10 * time.Second
)

var publicPaths = []string{
	"^/api/v1/auth/",
	"^/api/v1/config$",
	`^/api/oauth/client-metadata\.json$`,
	"^/api/oauth/callback$",
}

type apiServer struct {
	httpServer   *http.Server
	authDisabled bool
	logger       logger.Logger
}

func newAPIServer(env *environment.Env) (*apiServer, error) {
	handler, err := newAPIHandler(env)
	if err != nil {
		return nil, err
	}

	return &apiServer{
		httpServer: &http.Server{
			Addr:              env.Config.Server.BindAddress,
			Handler:           recoverPanics(handler, env.Logger),
			ReadHeaderTimeout: readHeaderTimeout,
		},
		authDisabled: env.Config.Server.AuthDisabled,
		logger:       env.Logger,
	}, nil
}

func newAPIHandler(env *environment.Env) (http.Handler, error) {
	router := newRouter(env)
	openAPI, err := NewOpenAPIMiddleware(contract.OpenAPI, env.Logger)
	if err != nil {
		return nil, fmt.Errorf("load OpenAPI contract: %w", err)
	}
	router.Use(openAPI.Middleware)

	api, err := authenticatedAPI(router, env)
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isAPIPath(r.URL.Path) {
			api.ServeHTTP(w, r)
			return
		}
		router.ServeHTTP(w, r)
	}), nil
}

func authenticatedAPI(router http.Handler, env *environment.Env) (http.Handler, error) {
	if env.Config.Server.AuthDisabled {
		if env.Name != environment.DevelopmentEnvironment {
			return nil, fmt.Errorf("authentication bypass is only allowed in development")
		}
		return withoutAuthentication(router), nil
	}
	return http.NewCrossOriginProtection().Handler(setupAuthenticationMiddleware(router, env)), nil
}

func setupAuthenticationMiddleware(router http.Handler, env *environment.Env) http.Handler {
	authenticator := accessTokenAuthenticator{
		accessTokens: auth.NewAccessTokenService([]byte(env.Config.JWTSecret)),
		logger:       env.Logger,
	}
	authentication := newAuthSelectHandler(authSelectHandlerSpec{
		PublicPaths:        publicPaths,
		MainHandler:        router,
		DefaultAuthHandler: newJWTAuthnHandler(router, authenticator),
	})
	authentication.add(newJWTCookieAuthnHandler(router, authenticator), canAuthenticateWithCookie)
	authentication.add(newAPITokenAuthnHandler(router, apiTokenAuthenticator{
		apiTokens: env.APITokenAuthenticator,
		logger:    env.Logger,
	}), canAuthenticateWithAPIToken)
	return authentication
}

func (s *apiServer) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.httpServer.Addr)
	if err != nil {
		return err
	}

	if s.authDisabled {
		s.logger.Warn(ctx, "backend listening on %s; authentication disabled", listener.Addr())
	} else {
		s.logger.Info(ctx, "backend listening on %s", listener.Addr())
	}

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
