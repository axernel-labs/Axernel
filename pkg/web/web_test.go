package web

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestWeb(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Web console")
}

var _ = Describe("Web console handler", func() {
	serve := func(path string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		return recorder
	}

	It("serves the console page at the root, revalidated on every visit", func() {
		response := serve("/")
		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Body.String()).To(ContainSubstring("<title>Axernel</title>"))
		Expect(response.Header().Get("Cache-Control")).To(Equal("no-cache"))
	})

	It("serves the console page for a deep link so the browser router resolves it", func() {
		Expect(serve("/sessions/abc").Body.String()).To(ContainSubstring("<title>Axernel</title>"))
	})

	It("answers 404 for a missing asset instead of the page", func() {
		Expect(serve("/assets/missing.js").Code).To(Equal(http.StatusNotFound))
	})

	It("forbids framing and content sniffing", func() {
		header := serve("/").Header()
		Expect(header.Get("X-Frame-Options")).To(Equal("DENY"))
		Expect(header.Get("Content-Security-Policy")).To(Equal("frame-ancestors 'none'"))
		Expect(header.Get("X-Content-Type-Options")).To(Equal("nosniff"))
	})

	It("caches hashed assets forever", func() {
		entries, err := fs.ReadDir(distFS, "dist/assets")
		if err != nil || len(entries) == 0 {
			Skip("no console build in pkg/web/dist; run make frontend")
		}
		response := serve("/assets/" + entries[0].Name())
		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Header().Get("Cache-Control")).To(Equal("public, max-age=31536000, immutable"))
	})
})
