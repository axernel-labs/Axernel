package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestServer(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Server")
}

var _ = Describe("Web console route", func() {
	var router *mux.Router

	BeforeEach(func() {
		router = mux.NewRouter()
		answer := func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("api")) }
		router.PathPrefix("/api/v1").Subrouter().HandleFunc("/config", answer).Methods(http.MethodGet)
		router.HandleFunc("/healthz", answer).Methods(http.MethodGet)
		registerWebConsole(router)
	})

	serve := func(method, path string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
		return recorder
	}

	It("serves the console page for a deep link", func() {
		response := serve(http.MethodGet, "/sessions/abc")
		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Body.String()).To(ContainSubstring("<title>Axernel</title>"))
	})

	It("leaves an unknown API path to the API's 404", func() {
		response := serve(http.MethodGet, "/api/v1/unknown")
		Expect(response.Code).To(Equal(http.StatusNotFound))
		Expect(response.Body.String()).NotTo(ContainSubstring("<title>Axernel</title>"))
	})

	It("never answers a health path with the console page", func() {
		response := serve(http.MethodHead, "/healthz")
		Expect(response.Code).NotTo(Equal(http.StatusOK))
		Expect(response.Header().Get("Content-Type")).NotTo(ContainSubstring("text/html"))
	})

	It("refuses a write to a console path", func() {
		Expect(serve(http.MethodPost, "/sessions").Code).To(Equal(http.StatusMethodNotAllowed))
	})
})
