package axernel_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	axernel "github.com/axernel-labs/axernel/sdk/go"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestSDK(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Go SDK")
}

var _ = Describe("Go SDK", func() {
	It("closes the caller's request body and resends the same body on retry", func(ctx SpecContext) {
		server := startFakeServer()
		server.createRun.respondWith(badGateway, runCreated)
		body := newRecordedBody(`{"input": "hello"}`)

		server.sendRunRequest(ctx, body)

		Eventually(body.closed.Load).Should(BeTrue())
		Expect(server.createRun.uniqueBodies()).To(ConsistOf(`{"input": "hello"}`))
	})

	It("retries a failed run creation with the same request", func(ctx SpecContext) {
		server := startFakeServer()
		server.createRun.respondWith(badGateway, runCreated)
		session := server.openSession(ctx)

		createRun(ctx, session, axernel.RunParams{Input: "Why is the sky blue?"})

		Expect(server.createRun.timesCalled()).To(Equal(2))
		Expect(server.createRun.uniqueIdempotencyKeys()).To(HaveLen(1))
		Expect(server.createRun.uniqueBodies()).To(HaveLen(1))
	})

	It("does not retry a failed session creation", func(ctx SpecContext) {
		server := startFakeServer()
		server.createSession.respondWith(badGateway)

		_, err := server.project().Sessions.Create(ctx, axernel.SessionParams{AgentVersionID: "version-1"})

		Expect(err).To(MatchError(badGatewayError))
		Expect(server.createSession.timesCalled()).To(Equal(1))
	})

	It("keeps the server's error code for a status the API spec does not list", func(ctx SpecContext) {
		server := startFakeServer()
		server.createSession.respondWith(databaseUnavailable)

		_, err := server.project().Sessions.Create(ctx, axernel.SessionParams{AgentVersionID: "version-1"})

		Expect(err).To(MatchError(&axernel.Error{
			StatusCode: http.StatusServiceUnavailable,
			Code:       "database_unavailable",
			Message:    "The database is unavailable.",
		}))
	})

	It("gives up after two retries", func(ctx SpecContext) {
		server := startFakeServer()
		server.getSession.respondWith(badGateway)

		_, err := server.project().Sessions.Get(ctx, "session-1")

		Expect(err).To(MatchError(badGatewayError))
		Expect(server.getSession.timesCalled()).To(Equal(3))
	})

	It("gives each run its own idempotency key", func(ctx SpecContext) {
		server := startFakeServer()
		session := server.openSession(ctx)

		createRun(ctx, session, axernel.RunParams{})
		createRun(ctx, session, axernel.RunParams{})

		Expect(server.createRun.uniqueIdempotencyKeys()).To(HaveLen(2))
	})

	It("uses the caller's idempotency key when there is one", func(ctx SpecContext) {
		server := startFakeServer()
		session := server.openSession(ctx)

		createRun(ctx, session, axernel.RunParams{IdempotencyKey: "order-42"})

		Expect(server.createRun.uniqueIdempotencyKeys()).To(ConsistOf("order-42"))
	})

	It("waits until the server has finished with a cancelled run", func(ctx SpecContext) {
		server := startFakeServer()
		server.getRun.respondWith(runCancelledButUnfinished, runCancelledAndFinished)
		run := createRun(ctx, server.openSession(ctx), axernel.RunParams{})

		run, err := run.Wait(ctx)

		Expect(err).NotTo(HaveOccurred())
		Expect(run.CompletedAt).NotTo(BeNil())
		Expect(server.getRun.timesCalled()).To(Equal(2))
	}, SpecTimeout(10*time.Second))

	It("withholds the submitted result when publishing the artifact fails", func(ctx SpecContext) {
		server := startFakeServer()
		server.getRun.respondWith(fakeResponse{status: http.StatusOK, body: runJSON(`{
			"phase": "Failed",
			"submission": {"result": {"value": "Report ready"}},
			"failure": {"code": "artifact_unavailable", "message": "Missing report.pdf"}
		}`)})
		session := server.openSession(ctx)

		run, err := session.Runs.Get(ctx, "run-1")

		Expect(err).NotTo(HaveOccurred())
		Expect(run.Failure).NotTo(BeNil())
		Expect(run.Failure.Code).To(Equal("artifact_unavailable"))
		Expect(run.Result).To(BeNil())
	})

	It("replays events when a run finishes while the stream is opening", func(ctx SpecContext) {
		server := startFakeServer()
		server.runEvents.respondWith(streamNotReady, secondEventThenEnd)
		server.getRun.respondWith(fakeResponse{status: http.StatusOK, body: runJSON(`{
			"phase": "Completed", "completedAt": "2026-12-11T00:00:05Z",
			"submission": {"result": {"value": "Done"}}
		}`)})
		run := createRun(ctx, server.openSession(ctx), axernel.RunParams{})

		texts, err := readEvents(ctx, run)

		Expect(err).NotTo(HaveOccurred())
		Expect(texts).To(Equal([]string{"second"}))
		Expect(server.runEvents.timesCalled()).To(Equal(2))
	}, SpecTimeout(10*time.Second))

	It("continues the events after the last one when the connection is lost", func(ctx SpecContext) {
		server := startFakeServer()
		server.runEvents.respondWith(firstEventThenConnectionLost, secondEventThenEnd)
		run := createRun(ctx, server.openSession(ctx), axernel.RunParams{})

		texts, err := readEvents(ctx, run)

		Expect(err).NotTo(HaveOccurred())
		Expect(texts).To(Equal([]string{"first", "second"}))
		Expect(server.runEvents.lastEventIDs).To(Equal([]string{"", "first-id"}))
	}, SpecTimeout(10*time.Second))

	It("stops reading events when the caller breaks", func(ctx SpecContext) {
		server := startFakeServer()
		server.runEvents.respondWith(firstEventThenConnectionLost)
		run := createRun(ctx, server.openSession(ctx), axernel.RunParams{})

		for event, err := range run.Events(ctx) {
			Expect(err).NotTo(HaveOccurred())
			Expect(event.Text).To(Equal("first"))
			break
		}

		Expect(server.runEvents.timesCalled()).To(Equal(1))
		Expect(server.getRun.timesCalled()).To(BeZero())
	})

	It("ends the events of a run that never started", func(ctx SpecContext) {
		server := startFakeServer()
		server.runEvents.respondWith(streamNotReady)
		server.getRun.respondWith(runCancelledAndFinished)
		run := createRun(ctx, server.openSession(ctx), axernel.RunParams{})

		texts, err := readEvents(ctx, run)

		Expect(err).NotTo(HaveOccurred())
		Expect(texts).To(BeEmpty())
		Expect(server.runEvents.timesCalled()).To(Equal(2))
	}, SpecTimeout(10*time.Second))

	It("reports unavailable events when execution started before the run failed", func(ctx SpecContext) {
		server := startFakeServer()
		server.runEvents.respondWith(streamNotReady)
		server.getRun.respondWith(fakeResponse{status: http.StatusOK, body: runJSON(`{
			"phase": "Failed",
			"executionStartedAt": "2026-12-11T00:00:01Z",
			"completedAt": "2026-12-11T00:00:05Z"
		}`)})
		run := createRun(ctx, server.openSession(ctx), axernel.RunParams{})

		_, err := readEvents(ctx, run)

		Expect(err).To(MatchError(ContainSubstring("stream_not_ready")))
		Expect(server.runEvents.timesCalled()).To(Equal(2))
	}, SpecTimeout(10*time.Second))

	It("returns an unreadable stream error without reconnecting", func(ctx SpecContext) {
		server := startFakeServer()
		server.runEvents.respondWith(
			fakeResponse{status: http.StatusOK, body: "event: stream.error\ndata: {\n\n"},
			secondEventThenEnd,
		)
		run := createRun(ctx, server.openSession(ctx), axernel.RunParams{})

		_, err := readEvents(ctx, run)

		Expect(err).To(MatchError(ContainSubstring("invalid stream.error payload")))
		Expect(server.runEvents.timesCalled()).To(Equal(1))
		Expect(server.getRun.timesCalled()).To(BeZero())
	})

	It("stops the events with an error when the sandbox is gone", func(ctx SpecContext) {
		server := startFakeServer()
		server.runEvents.respondWith(sandboxGone)
		run := createRun(ctx, server.openSession(ctx), axernel.RunParams{})

		_, err := readEvents(ctx, run)

		Expect(err).To(MatchError(ContainSubstring("stream_source_lost")))
		Expect(server.runEvents.timesCalled()).To(Equal(1))
	}, SpecTimeout(10*time.Second))
})

var badGatewayError = &axernel.Error{StatusCode: http.StatusBadGateway, Message: "Bad Gateway"}

func createRun(ctx context.Context, session *axernel.Session, params axernel.RunParams) *axernel.Run {
	GinkgoHelper()
	run, err := session.Runs.Create(ctx, params)
	Expect(err).NotTo(HaveOccurred())
	return run
}

func readEvents(ctx context.Context, run *axernel.Run) (texts []string, err error) {
	for event, err := range run.Events(ctx) {
		if err != nil {
			return texts, err
		}
		texts = append(texts, event.Text)
	}
	return texts, nil
}
