package presenters_test

import (
	"encoding/json"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/pkg/stream"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/presenters"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("presenting stream records", func() {
	DescribeTable(
		"maps each event variant and replaces only its transport sequence",
		func(fields string) {
			input := fmt.Sprintf(
				`{"protocolVersion":2,"runId":"run-1","runAttempt":2,"sequence":1,`+
					`"timestamp":"2026-10-05T08:00:00Z",%s}`,
				fields,
			)
			event, err := models.DecodeRunnerEvent([]byte(input))
			Expect(err).NotTo(HaveOccurred())
			response, err := presenters.PresentRunEvent(stream.Record[models.RunnerEventRecord]{Cursor: 105, Value: event})
			Expect(err).NotTo(HaveOccurred())
			encoded, err := json.Marshal(response)
			Expect(err).NotTo(HaveOccurred())
			Expect(encoded).To(MatchJSON(fmt.Sprintf(

				`{"runId":"run-1","runAttempt":2,"sequence":105,"timestamp":"2026-10-05T08:00:00Z",%s}`,
				fields,
			)))
			Expect(event.Envelope().Sequence).To(Equal(uint64(1)))
		},
		Entry("session ready", `"type":"session.ready","sessionId":"session-1","mode":"resumed"`),
		Entry("execution started", `"type":"execution.started"`),
		Entry("assistant message", `"type":"assistant.message","text":"Report created.","truncated":false`),
		Entry("assistant reasoning", `"type":"assistant.reasoning","text":"Checking the source.","truncated":true`),
		Entry("tool started", `"type":"tool.started","toolCallId":"call-1","toolName":"shell"`),
		Entry("tool succeeded", `"type":"tool.completed","toolCallId":"call-1","toolName":"shell","status":"succeeded"`),
		Entry("tool failed", `"type":"tool.completed","toolCallId":"call-1","toolName":"shell","status":"failed"`),
		Entry("execution completed", `"type":"execution.finished","status":"completed","sessionId":"session-1"`),
		Entry("needs input", `"type":"execution.finished","status":"needs_input","sessionId":"session-1"`),
		Entry("unable to complete", `"type":"execution.finished","status":"unable_to_complete","sessionId":"session-1"`),
		Entry(
			"execution failed",
			`"type":"execution.finished","status":"failed",`+
				`"error":{"code":"MODEL_FAILED","message":"Model unavailable."}`,
		),
		Entry("execution cancelled", `"type":"execution.finished","status":"cancelled","reason":"Cancellation requested."`),
	)

	DescribeTable(
		"also accepts event values",
		func(event models.RunnerEventRecord) {
			response, err := presenters.PresentRunEvent(stream.Record[models.RunnerEventRecord]{Cursor: 105, Value: event})
			Expect(err).NotTo(HaveOccurred())
			Expect(response.Sequence).To(Equal(int64(105)))
			Expect(response.Type).To(Equal(string(event.Envelope().Type)))
		},
		Entry(
			"progress",
			models.RunnerProgressEvent{RunnerEventEnvelope: models.RunnerEventEnvelope{Type: models.RunnerEventExecutionStarted}},
		),
		Entry(
			"tool completion",
			models.RunnerToolCompletedEvent{
				RunnerEventEnvelope: models.RunnerEventEnvelope{Type: models.RunnerEventToolCompleted},
				Status:              models.RunnerToolSucceeded,
			},
		),
		Entry(
			"execution completion",
			models.RunnerExecutionFinishedEvent{
				RunnerEventEnvelope: models.RunnerEventEnvelope{Type: models.RunnerEventExecutionFinished},
				Status:              models.RunnerExecutionCompleted,
			},
		),
	)

	It("reports unsupported event implementations", func() {
		_, err := presenters.PresentRunEvent(stream.Record[models.RunnerEventRecord]{Value: unsupportedEvent{}})
		Expect(err).To(MatchError(ContainSubstring("unsupported runner event record")))
	})

	DescribeTable(
		"preserves redacted audit payloads and uses the database cursor",
		func(fields string) {
			input := fmt.Sprintf(
				`{"auditVersion":1,"runId":"run-1","runAttempt":2,"sequence":1,`+
					`"timestamp":"2026-10-05T08:00:00Z","toolCallId":"call-1","toolName":"shell",%s}`,
				fields,
			)
			var audit models.RunnerAuditRecord
			Expect(json.Unmarshal([]byte(input), &audit)).To(Succeed())
			response, err := presenters.PresentAuditRecord(stream.Record[models.RunnerAuditRecord]{Cursor: 208, Value: audit})
			Expect(err).NotTo(HaveOccurred())
			encoded, err := json.Marshal(response)
			Expect(err).NotTo(HaveOccurred())
			Expect(encoded).To(MatchJSON(fmt.Sprintf(
				`{"runId":"run-1","runAttempt":2,"sequence":208,`+
					`"timestamp":"2026-10-05T08:00:00Z","toolCallId":"call-1","toolName":"shell",%s}`, fields)))
			Expect(audit.Sequence).To(Equal(uint64(1)))
		},
		Entry("input", `"type":"tool.input","payload":{"text":"Authorization: [REDACTED]","truncated":false}`),
		Entry("successful output", `"type":"tool.output","status":"succeeded","payload":{"text":"","truncated":false}`),
		Entry(
			"failed truncated output",
			`"type":"tool.output","status":"failed","payload":{"text":"Permission denied","truncated":true}`,
		),
	)

	It("returns an error for missing required audit payload fields", func() {
		_, err := presenters.PresentAuditRecord(stream.Record[models.RunnerAuditRecord]{Cursor: 208})
		Expect(err).To(MatchError("audit record 208 is missing payload text or truncation flag"))
	})
})

type unsupportedEvent struct{ models.RunnerEventEnvelope }

func (e unsupportedEvent) Envelope() models.RunnerEventEnvelope { return e.RunnerEventEnvelope }
