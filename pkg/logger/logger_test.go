package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestLogger(t *testing.T) {
	t.Setenv("LOG_FORMAT", "json")
	RegisterFailHandler(Fail)
	RunSpecs(t, "Logger")
}

var _ = Describe("Logger", func() {
	It("combines child and context fields without changing the parent", func() {
		var output bytes.Buffer
		parent := NewLoggerWithWriter(&output)
		child := parent.WithField(FieldComponent, "worker-manager")
		ctx := WithContextFields(context.Background(), map[string]any{"run_id": "run-1"})
		child.Error(ctx, "reconcile failed: %s", "temporary")
		parent.Info(context.Background(), "ready")

		lines := bytes.Split(bytes.TrimSpace(output.Bytes()), []byte("\n"))
		Expect(lines).To(HaveLen(2))
		var failure map[string]any
		Expect(json.Unmarshal(lines[0], &failure)).To(Succeed())
		Expect(failure).To(HaveKeyWithValue("component", "worker-manager"))
		Expect(failure).To(HaveKeyWithValue("run_id", "run-1"))
		Expect(failure).To(HaveKeyWithValue("msg", "reconcile failed: temporary"))
		var ready map[string]any
		Expect(json.Unmarshal(lines[1], &ready)).To(Succeed())
		Expect(ready).NotTo(HaveKey("component"))
		Expect(ready).NotTo(HaveKey("run_id"))
	})
})
