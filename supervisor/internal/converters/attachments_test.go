package converters_test

import (
	"encoding/json"
	"strings"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	contract "github.com/Stackdome/Axernel-Strands/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/converters"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/presenters"
	"github.com/getkin/kin-openapi/openapi3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("attachment metadata contract", func() {
	DescribeTable("preserves optional metadata through conversion and presentation", func(metadata string) {
		body := `{"name":"design.md","path":"/workspace/attachments/design.md","mediaType":"text/markdown"` + metadata + `}`
		document, err := openapi3.NewLoader().LoadFromData(contract.OpenAPI)
		Expect(err).NotTo(HaveOccurred())
		var value any
		Expect(json.Unmarshal([]byte(body), &value)).To(Succeed())
		Expect(document.Components.Schemas["PreparedAttachment"].Value.VisitJSON(value)).To(Succeed())

		var attachment api.PreparedAttachment
		Expect(json.Unmarshal([]byte(body), &attachment)).To(Succeed())
		assignment, err := converters.ToRunAssignment(api.AssignRunRequest{
			Spec: api.RunSpec{Input: api.RunInput{DataInput: &api.DataInput{
				Data: map[string]any{"task": "review"}, Attachments: []api.PreparedAttachment{attachment},
			}}},
		})
		Expect(err).NotTo(HaveOccurred())
		response, err := presenters.PresentRun(models.Run{Spec: assignment.Spec})
		Expect(err).NotTo(HaveOccurred())
		encoded, err := json.Marshal(response.Spec.Input.DataInput.Attachments[0])
		Expect(err).NotTo(HaveOccurred())
		Expect(encoded).To(MatchJSON(body))
	},
		Entry("omitted size and hash", ""),
		Entry("explicit zero size", `,"sizeBytes":0`),
		Entry("hash only", `,"sha256":"`+strings.Repeat("a", 64)+`"`),
		Entry("size and hash", `,"sizeBytes":1200,"sha256":"`+strings.Repeat("a", 64)+`"`),
	)
})
