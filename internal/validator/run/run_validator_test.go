package run_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/mocks"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
	runvalidator "github.com/Stackdome/Axernel-Strands/internal/validator/run"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

func TestRunValidator(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Run Validator")
}

var _ = Describe("RunValidator", func() {
	var (
		ctx       context.Context
		runsStore *mocks.MockRunStore
		subject   validator.RunValidator
	)

	BeforeEach(func() {
		ctx = context.Background()
		runsStore = mocks.NewMockRunStore(gomock.NewController(GinkgoT()))
		subject = runvalidator.NewRunValidator(runvalidator.RunValidatorSpec{RunStore: runsStore})
	})

	Describe("timeout override", func() {
		It("accepts an omitted override", func() {
			Expect(subject.ValidateTimeoutMinutes(nil)).To(Succeed())
		})

		DescribeTable("accepts a positive override", func(minutes int32) {
			Expect(subject.ValidateTimeoutMinutes(&minutes)).To(Succeed())
		}, Entry("one minute", int32(1)), Entry("longer duration", int32(120)))

		DescribeTable("rejects a nonpositive override", func(minutes *int32) {
			err := subject.ValidateTimeoutMinutes(minutes)
			expectErrorCode(err, apperrors.CodeInvalidRequest)
		}, Entry("zero", ptr.To[int32](0)), Entry("negative", ptr.To[int32](-1)))
	})

	Describe("request structure", func() {
		DescribeTable("requires an idempotency key", func(key string) {
			err := subject.ValidateCreateInput(ctx, "session-1", key, taskInput(`{"task":"Review"}`), nil)
			expectErrorCode(err, apperrors.CodeInvalidRequest)
		}, Entry("empty", ""), Entry("blank", " \t\n"))

		It("requires task data or a reply", func() {
			err := subject.ValidateCreateInput(ctx, "session-1", "request-1", validator.RunInput{}, nil)
			expectErrorCode(err, apperrors.CodeInvalidRequest)
		})

		It("rejects task data and a reply supplied together", func() {
			input := taskInput(`{"task":"Review"}`)
			input.Reply = validReply()
			err := subject.ValidateCreateInput(ctx, "session-1", "request-1", input, nil)
			expectErrorCode(err, apperrors.CodeInvalidRequest)
		})
	})

	Describe("task data", func() {
		DescribeTable("accepts valid JSON without a schema", func(data string) {
			Expect(subject.ValidateCreateInput(ctx, "session-1", "request-1", taskInput(data), nil)).To(Succeed())
		},
			Entry("object", `{"task":"Review"}`),
			Entry("array", `[1,2]`),
			Entry("null", `null`),
		)

		DescribeTable("rejects malformed JSON", func(data string) {
			err := subject.ValidateCreateInput(ctx, "session-1", "request-1", taskInput(data), nil)
			expectErrorCode(err, apperrors.CodeInvalidRequest)
		},
			Entry("truncated", `{"task":`),
			Entry("whitespace only", " \n"),
			Entry("trailing value", `{} {}`),
		)

		It("accepts data matching the pinned input schema, including local references", func() {
			schema := json.RawMessage(`{
				"type":"object",
				"properties":{"task":{"$ref":"#/$defs/task"}},
				"required":["task"],
				"$defs":{"task":{"type":"string"}}
			}`)
			input := taskInput(`{"task":"Review"}`)
			Expect(subject.ValidateCreateInput(ctx, "session-1", "request-1", input, schema)).To(Succeed())
		})

		It("rejects data missing a schema-required property", func() {
			schema := json.RawMessage(`{"type":"object","required":["task"]}`)
			err := subject.ValidateCreateInput(ctx, "session-1", "request-1", taskInput(`{}`), schema)
			expectErrorCode(err, apperrors.CodeInvalidRequest)
		})

		DescribeTable("classifies an unusable stored schema as an internal error", func(schema string) {
			err := subject.ValidateCreateInput(ctx, "session-1", "request-1", taskInput(`{}`), json.RawMessage(schema))
			expectErrorCode(err, apperrors.CodeInternal)
		},
			Entry("invalid JSON", `{`),
			Entry("invalid schema keyword", `{"type":"not-a-type"}`),
			Entry("external reference cannot be loaded", `{"$ref":"https://example.invalid/schema"}`),
		)
	})

	Describe("reply fields", func() {
		DescribeTable("rejects malformed replies before querying the store", func(change func(*models.RunReply)) {
			reply := validReply()
			change(reply)
			err := subject.ValidateCreateInput(ctx, "session-1", "request-1", validator.RunInput{Reply: reply}, nil)
			expectErrorCode(err, apperrors.CodeInvalidRequest)
		},
			Entry("blank target", func(reply *models.RunReply) { reply.ToRunID = " " }),
			Entry("no answers", func(reply *models.RunReply) { reply.Answers = nil }),
			Entry("too many answers", func(reply *models.RunReply) { reply.Answers = make([]models.RunReplyAnswer, 129) }),
			Entry("blank question ID", func(reply *models.RunReply) { reply.Answers[0].QuestionID = " " }),
			Entry("blank answer", func(reply *models.RunReply) { reply.Answers[0].Value = " \t" }),
			Entry("duplicate question ID", func(reply *models.RunReply) {
				reply.Answers = append(reply.Answers, reply.Answers[0])
			}),
		)
	})

	Describe("reply target and questions", func() {
		var (
			target *models.Run
			input  validator.RunInput
		)

		BeforeEach(func() {
			target = completedNeedsInputRun()
			input = validator.RunInput{Reply: validReply()}
		})

		It("accepts an answer to a question in a completed needs-input run", func() {
			runsStore.EXPECT().Get(ctx, "run-1").Return(target, nil)
			Expect(subject.ValidateCreateInput(ctx, "session-1", "request-1", input, nil)).To(Succeed())
		})

		It("does not apply the task input schema to replies", func() {
			runsStore.EXPECT().Get(ctx, "run-1").Return(target, nil)
			schema := json.RawMessage(`{"type":"object","required":["task"]}`)
			Expect(subject.ValidateCreateInput(ctx, "session-1", "request-1", input, schema)).To(Succeed())
		})

		It("accepts the runner's limit of 128 answers", func() {
			input.Reply.Answers = nil
			target.Status.Submission.NeedsInput.Questions = nil
			for index := range 128 {
				id := fmt.Sprintf("question-%d", index)
				input.Reply.Answers = append(input.Reply.Answers, models.RunReplyAnswer{QuestionID: id, Value: "answer"})
				target.Status.Submission.NeedsInput.Questions = append(
					target.Status.Submission.NeedsInput.Questions, models.RunQuestion{ID: id, Prompt: "Question?"},
				)
			}
			runsStore.EXPECT().Get(ctx, "run-1").Return(target, nil)
			Expect(subject.ValidateCreateInput(ctx, "session-1", "request-1", input, nil)).To(Succeed())
		})

		It("returns not-found for a target belonging to another session", func() {
			target.SessionID = "session-2"
			runsStore.EXPECT().Get(ctx, "run-1").Return(target, nil)
			err := subject.ValidateCreateInput(ctx, "session-1", "request-1", input, nil)
			expectErrorCode(err, apperrors.CodeNotFound)
		})

		DescribeTable("propagates store errors", func(storeError error) {
			runsStore.EXPECT().Get(ctx, "run-1").Return(nil, storeError)
			err := subject.ValidateCreateInput(ctx, "session-1", "request-1", input, nil)
			Expect(errors.Is(err, storeError)).To(BeTrue())
		},
			Entry("missing run", apperrors.NotFound("Run not found.")),
			Entry("database failure", errors.New("database unavailable")),
			Entry("cancelled lookup", context.Canceled),
		)

		DescribeTable("rejects a target that cannot receive a reply", func(change func(*models.Run)) {
			change(target)
			runsStore.EXPECT().Get(ctx, "run-1").Return(target, nil)
			err := subject.ValidateCreateInput(ctx, "session-1", "request-1", input, nil)
			expectErrorCode(err, apperrors.CodeInvalidRequest)
		},
			Entry("no completion condition", func(run *models.Run) { run.Status.Conditions = nil }),
			Entry("processing incomplete", func(run *models.Run) { run.Status.Conditions[0].Status = metav1.ConditionFalse }),
			Entry("failed processing", func(run *models.Run) {
				run.Status.Conditions = append(run.Status.Conditions,
					metav1.Condition{Type: models.RunFailedCondition, Status: metav1.ConditionTrue})
			}),
			Entry("no submission", func(run *models.Run) { run.Status.Submission = nil }),
			Entry("result outcome", func(run *models.Run) {
				run.Status.Submission = &models.RunSubmission{Result: &models.RunResult{Value: json.RawMessage(`{}`)}}
			}),
			Entry("unable-to-complete outcome", func(run *models.Run) {
				run.Status.Submission = &models.RunSubmission{
					UnableToComplete: &models.RunUnableToComplete{Reason: "Unavailable"},
				}
			}),
		)

		It("rejects an answer to an unknown question", func() {
			input.Reply.Answers[0].QuestionID = "unknown"
			runsStore.EXPECT().Get(ctx, "run-1").Return(target, nil)
			err := subject.ValidateCreateInput(ctx, "session-1", "request-1", input, nil)
			expectErrorCode(err, apperrors.CodeInvalidRequest)
			Expect(err.Error()).To(ContainSubstring(`Question "unknown"`))
		})
	})
})

func taskInput(data string) validator.RunInput {
	return validator.RunInput{Data: json.RawMessage(data)}
}

func validReply() *models.RunReply {
	return &models.RunReply{
		ToRunID: "run-1",
		Answers: []models.RunReplyAnswer{{QuestionID: "repository", Value: "example/project"}},
	}
}

func completedNeedsInputRun() *models.Run {
	return &models.Run{
		ID: "run-1", SessionID: "session-1",
		Status: models.RunStatus{
			Phase:      models.RunCompleted,
			Conditions: []metav1.Condition{{Type: models.RunCompletedCondition, Status: metav1.ConditionTrue}},
			Submission: &models.RunSubmission{NeedsInput: &models.RunNeedsInput{
				Questions: []models.RunQuestion{{ID: "repository", Prompt: "Which repository?"}},
			}},
		},
	}
}

func expectErrorCode(err error, code apperrors.Code) {
	GinkgoHelper()
	Expect(err).To(HaveOccurred())
	var applicationError *apperrors.Error
	Expect(errors.As(err, &applicationError)).To(BeTrue())
	Expect(applicationError.Code).To(Equal(code))
}
