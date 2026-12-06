package sdk_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestSDK(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Supervisor SDK")
}

type openClientStream func(context.Context, *sdk.Client) (io.Closer, error)

var _ = Describe("supervisor SDK streams", func() {
	DescribeTable("returns before the server finishes its response",
		func(ctx SpecContext, endpoint string, open openClientStream) {
			release := make(chan struct{})
			defer close(release)
			received := make(chan *http.Request, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				received <- r
				w.Header().Set("Content-Type", "text/event-stream")
				w.WriteHeader(http.StatusOK)
				w.(http.Flusher).Flush()
				select {
				case <-release:
				case <-r.Context().Done():
				}
			}))
			DeferCleanup(server.Close)

			client := sdk.NewClient(sdk.ClientSpec{
				BaseURL:    server.URL,
				Token:      "test-token",
				HTTPClient: &http.Client{Timeout: 2 * time.Second},
			})

			// The server cannot finish until this test returns.
			body, err := open(ctx, client)
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(body.Close)
			Expect(body).NotTo(BeNil())
			request := <-received
			Expect(request.URL.Path).To(Equal("/internal/v1/runs/test/" + endpoint))
			Expect(request.Header.Get("Accept")).To(Equal("text/event-stream"))
			Expect(request.Header.Get("Authorization")).To(Equal("Bearer test-token"))
			Expect(request.Header.Get("Last-Event-ID")).To(Equal("2"))
		},
		Entry("events", "events", openClientStream(func(ctx context.Context, client *sdk.Client) (io.Closer, error) {
			return client.StreamEvents(ctx, "test", 2)
		}), SpecTimeout(5*time.Second)),
		Entry("audit", "audit", openClientStream(func(ctx context.Context, client *sdk.Client) (io.Closer, error) {
			return client.StreamAudit(ctx, "test", 2)
		}), SpecTimeout(5*time.Second)),
	)

	It("keeps HTTP error decoding for a rejected stream", func(ctx SpecContext) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"code":"unauthorized","message":"Authentication required."}`)
		}))
		DeferCleanup(server.Close)
		client := sdk.NewClient(sdk.ClientSpec{BaseURL: server.URL})

		body, err := client.StreamEvents(ctx, "test", 0)
		Expect(err).To(HaveOccurred())
		Expect(body).To(BeNil())
		Expect(err).To(BeAssignableToTypeOf(&sdk.Error{}))
		failure := err.(*sdk.Error)
		Expect(failure.StatusCode).To(Equal(http.StatusUnauthorized))
		Expect(failure.Response).To(Equal(api.APIError{
			Code: "unauthorized", Message: "Authentication required.",
		}))
	}, SpecTimeout(5*time.Second))
	DescribeTable(
		"reports a stream failure",
		func(ctx SpecContext, frames, expectedError string) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = io.WriteString(w, frames)
			}))
			DeferCleanup(server.Close)
			client := sdk.NewClient(sdk.ClientSpec{BaseURL: server.URL})

			stream, err := client.StreamEvents(ctx, "test", 0)
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(stream.Close)
			var streamError error
			for _, err := range stream.Events() {
				streamError = err
				break
			}
			Expect(streamError).To(MatchError(ContainSubstring(expectedError)))
		},
		Entry("EOF without stream.end", "", "unexpected EOF", SpecTimeout(5*time.Second)),
		Entry(
			"malformed data",
			"event: assistant.message\ndata: {\n\n",
			"decode assistant.message event",
			SpecTimeout(5*time.Second),
		),
		Entry(
			"stream.error",
			"event: stream.error\ndata: {\"code\":\"unavailable\",\"message\":\"Capture failed.\"}\n\n",
			"Capture failed.",
			SpecTimeout(5*time.Second),
		),
	)

})
