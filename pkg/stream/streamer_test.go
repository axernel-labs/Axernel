package stream_test

import (
	"context"
	"errors"
	"iter"
	"testing"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/stream"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestStream(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Record Streaming")
}

var _ = Describe("replaying and following a stream", func() {
	var records []stream.Record[string]
	var source *testSource
	var spec stream.StreamerSpec[string]

	BeforeEach(func() {
		records = nil
		source = &testSource{
			read: func(_ context.Context, after int64, limit int) ([]stream.Record[string], error) {
				var page []stream.Record[string]
				for _, record := range records {
					if record.Cursor > after && len(page) < limit {
						page = append(page, record)
					}
				}
				return page, nil
			},
			completed: func(context.Context) (bool, error) { return true, nil },
		}
		spec = stream.StreamerSpec[string]{Source: source, BatchSize: 2, PollInterval: time.Millisecond}
	})

	It("replays multiple pages after the supplied cursor without waiting between pages", func(ctx SpecContext) {
		records = []stream.Record[string]{
			{Cursor: 1, Value: "already seen"},
			{Cursor: 3, Value: "a"},
			{Cursor: 5, Value: "b"},
			{Cursor: 8, Value: "c"},
		}
		spec.PollInterval = time.Hour
		received, err := collectRecords(stream.NewStreamer(spec).Stream(ctx, 1))
		Expect(err).NotTo(HaveOccurred())
		Expect(received).To(Equal(records[1:]))
	}, SpecTimeout(time.Second))

	It("finishes an empty completed stream", func(ctx SpecContext) {
		received, err := collectRecords(stream.NewStreamer(spec).Stream(ctx, 0))
		Expect(err).NotTo(HaveOccurred())
		Expect(received).To(BeEmpty())
	}, SpecTimeout(time.Second))

	It("polls for records while the source remains open", func(ctx SpecContext) {
		checks := 0
		var waitingSince time.Time
		source.completed = func(context.Context) (bool, error) {
			checks++
			if checks == 1 {
				waitingSince = time.Now()
				records = []stream.Record[string]{{Cursor: 4, Value: "arrived while following"}}
				return false, nil
			}
			return true, nil
		}
		var received []stream.Record[string]
		for record, err := range stream.NewStreamer(spec).Stream(ctx, 0) {
			Expect(err).NotTo(HaveOccurred())
			Expect(time.Since(waitingSince)).To(BeNumerically(">=", spec.PollInterval))
			received = append(received, record)
		}
		Expect(received).To(Equal(records))
	}, SpecTimeout(time.Second))

	It("drains all pages written between an empty read and observing completion", func(ctx SpecContext) {
		spec.PollInterval = time.Hour
		source.completed = func(context.Context) (bool, error) {
			records = []stream.Record[string]{{Cursor: 2, Value: "a"}, {Cursor: 4, Value: "b"}, {Cursor: 6, Value: "c"}}
			return true, nil
		}
		received, err := collectRecords(stream.NewStreamer(spec).Stream(ctx, 0))
		Expect(err).NotTo(HaveOccurred())
		Expect(received).To(Equal(records))
	}, SpecTimeout(time.Second))

	It("stops polling promptly when the caller cancels", func(ctx SpecContext) {
		callerCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		waiting := make(chan struct{})
		source.completed = func(context.Context) (bool, error) {
			close(waiting)
			return false, nil
		}
		spec.PollInterval = time.Hour
		done := make(chan error, 1)
		go func() {
			_, err := collectRecords(stream.NewStreamer(spec).Stream(callerCtx, 0))
			done <- err
		}()
		Eventually(waiting).Should(BeClosed())
		cancel()
		Eventually(done).Should(Receive(MatchError(context.Canceled)))
	}, SpecTimeout(time.Second))

	It("does not read when the caller is already cancelled", func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		source.read = func(context.Context, int64, int) ([]stream.Record[string], error) {
			Fail("cancelled stream must not read")
			return nil, nil
		}
		_, err := collectRecords(stream.NewStreamer(spec).Stream(ctx, 0))
		Expect(err).To(MatchError(context.Canceled))
	})

	It("checks cancellation between records in a batch", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		records = []stream.Record[string]{{Cursor: 1, Value: "a"}, {Cursor: 2, Value: "b"}}
		var received []stream.Record[string]
		var streamError error
		for record, err := range stream.NewStreamer(spec).Stream(ctx, 0) {
			if err != nil {
				streamError = err
				break
			}
			received = append(received, record)
			cancel()
		}
		Expect(streamError).To(MatchError(context.Canceled))
		Expect(received).To(Equal(records[:1]))
	})

	It("returns read errors without sending records", func() {
		failure := errors.New("source unavailable")
		source.read = func(context.Context, int64, int) ([]stream.Record[string], error) { return nil, failure }
		received, err := collectRecords(stream.NewStreamer(spec).Stream(context.Background(), 0))
		Expect(err).To(MatchError(failure))
		Expect(received).To(BeEmpty())
	})

	It("returns completion-check errors", func() {
		failure := errors.New("completion unavailable")
		source.completed = func(context.Context) (bool, error) { return false, failure }
		_, err := collectRecords(stream.NewStreamer(spec).Stream(context.Background(), 0))
		Expect(err).To(MatchError(failure))
	})

	It("stops when the consumer breaks and permits replay from its last cursor", func(ctx SpecContext) {
		records = []stream.Record[string]{{Cursor: 1, Value: "a"}, {Cursor: 3, Value: "b"}, {Cursor: 5, Value: "c"}}
		streamer := stream.NewStreamer(spec)
		var received []stream.Record[string]
		for record, err := range streamer.Stream(ctx, 0) {
			Expect(err).NotTo(HaveOccurred())
			received = append(received, record)
			break
		}
		Expect(received).To(Equal(records[:1]))

		replayed, err := collectRecords(streamer.Stream(ctx, received[0].Cursor))
		Expect(err).NotTo(HaveOccurred())
		Expect(replayed).To(Equal(records[1:]))
	}, SpecTimeout(time.Second))

	DescribeTable("rejects configuration that would prevent bounded polling", func(batchSize int, interval time.Duration) {
		spec.BatchSize = batchSize
		spec.PollInterval = interval
		_, err := collectRecords(stream.NewStreamer(spec).Stream(context.Background(), 0))
		Expect(err).To(MatchError("stream batch size and poll interval must be positive"))
	}, Entry("zero batch", 0, time.Millisecond), Entry("negative batch", -1, time.Millisecond),
		Entry("zero interval", 2, time.Duration(0)), Entry("negative interval", 2, -time.Millisecond))
})

type testSource struct {
	read      func(context.Context, int64, int) ([]stream.Record[string], error)
	completed func(context.Context) (bool, error)
}

func (s *testSource) ReadAfter(ctx context.Context, after int64, limit int) ([]stream.Record[string], error) {
	return s.read(ctx, after, limit)
}

func (s *testSource) Completed(ctx context.Context) (bool, error) {
	return s.completed(ctx)
}

func collectRecords[T any](records iter.Seq2[stream.Record[T], error]) ([]stream.Record[T], error) {
	var collected []stream.Record[T]
	for record, err := range records {
		if err != nil {
			return collected, err
		}
		collected = append(collected, record)
	}
	return collected, nil
}
