package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/handlers"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	supervisorcontract "github.com/Stackdome/Axernel-Strands/supervisor"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

const (
	backendContractPath    = "config/openapi.yaml"
	supervisorContractPath = "supervisor/openapi.yaml"
	maxJSONRequestBytes    = 1 << 20
)

type OpenAPIMiddleware struct {
	router routers.Router
	logger logger.Logger
}

func NewOpenAPIMiddleware(rawSpec []byte, log logger.Logger) (*OpenAPIMiddleware, error) {
	openapi3.SchemaErrorDetailsDisabled = true

	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true
	loader.ReadFromURIFunc = readEmbeddedSupervisorContract

	document, err := loader.LoadFromDataWithPath(rawSpec, &url.URL{Path: backendContractPath})
	if err != nil {
		return nil, err
	}
	if err := document.Validate(context.Background()); err != nil {
		return nil, err
	}

	document.Servers = nil
	router, err := gorillamux.NewRouter(document)
	if err != nil {
		return nil, err
	}

	return &OpenAPIMiddleware{router: router, logger: log}, nil
}

func (m *OpenAPIMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route, pathParams, err := m.router.FindRoute(r)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		multipart := acceptsMultipart(route.Operation)
		if !multipart {
			r.Body = http.MaxBytesReader(w, r.Body, maxJSONRequestBytes)
		}

		err = openapi3filter.ValidateRequest(r.Context(), &openapi3filter.RequestValidationInput{
			Request:    r,
			PathParams: pathParams,
			Route:      route,
			Options: &openapi3filter.Options{
				AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
				ExcludeRequestBody: multipart,
			},
		})
		var sizeError *http.MaxBytesError
		switch {
		case errors.As(err, &sizeError):
			handlers.WriteError(r.Context(), w, m.logger, apperrors.RequestTooLarge(maxJSONRequestBytes))
			return
		case err != nil:
			validationError := apperrors.InvalidRequest(fmt.Sprintf("Failing openapi validation: %s", err))
			handlers.WriteError(r.Context(), w, m.logger, validationError)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func readEmbeddedSupervisorContract(_ *openapi3.Loader, location *url.URL) ([]byte, error) {
	if location.Path != supervisorContractPath {
		return nil, fmt.Errorf("unexpected OpenAPI reference %q", location)
	}
	return supervisorcontract.OpenAPI, nil
}

func acceptsMultipart(operation *openapi3.Operation) bool {
	if operation.RequestBody == nil || operation.RequestBody.Value == nil {
		return false
	}
	return operation.RequestBody.Value.Content.Get("multipart/form-data") != nil
}
