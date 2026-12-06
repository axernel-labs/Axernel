package server

import (
	"context"
	"net/http"

	contract "github.com/Stackdome/Axernel-Strands/supervisor"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

func newOpenAPIMiddleware(next http.Handler) (http.Handler, error) {
	document, err := openapi3.NewLoader().LoadFromData(contract.OpenAPI)
	if err != nil {
		return nil, err
	}
	if err := document.Validate(context.Background()); err != nil {
		return nil, err
	}
	document.Servers = nil
	validator, err := gorillamux.NewRouter(document)
	if err != nil {
		return nil, err
	}
	return validate(validator, next), nil
}

func validate(validator routers.Router, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route, params, err := validator.FindRoute(r)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		if err := openapi3filter.ValidateRequest(r.Context(), &openapi3filter.RequestValidationInput{
			Request: r, PathParams: params, Route: route,
			Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
		}); err != nil {
			writeJSON(
				w,
				http.StatusBadRequest,
				map[string]string{"code": "invalid_request", "message": "Request does not match the supervisor API"},
			)
			return
		}
		next.ServeHTTP(w, r)
	})
}
