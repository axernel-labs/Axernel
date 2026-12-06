package server

import (
	"net/http"
	"regexp"
)

type selectFunc func(r *http.Request) bool

type authSelection struct {
	handler http.Handler
	selects selectFunc
}

type authSelectHandlerSpec struct {
	PublicPaths        []string
	MainHandler        http.Handler
	DefaultAuthHandler http.Handler
}

type authSelectHandler struct {
	publicPaths    []*regexp.Regexp
	selections     []authSelection
	mainHandler    http.Handler
	defaultHandler http.Handler
}

func newAuthSelectHandler(spec authSelectHandlerSpec) *authSelectHandler {
	publicPaths := make([]*regexp.Regexp, len(spec.PublicPaths))
	for i, expression := range spec.PublicPaths {
		publicPaths[i] = regexp.MustCompile(expression)
	}
	return &authSelectHandler{
		publicPaths:    publicPaths,
		mainHandler:    spec.MainHandler,
		defaultHandler: spec.DefaultAuthHandler,
	}
}

func (h *authSelectHandler) add(handler http.Handler, selects selectFunc) {
	h.selections = append(h.selections, authSelection{handler: handler, selects: selects})
}

func (h *authSelectHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for _, path := range h.publicPaths {
		if path.MatchString(r.URL.Path) {
			h.mainHandler.ServeHTTP(w, r)
			return
		}
	}
	for _, selection := range h.selections {
		if selection.selects(r) {
			selection.handler.ServeHTTP(w, r)
			return
		}
	}
	h.defaultHandler.ServeHTTP(w, r)
}
