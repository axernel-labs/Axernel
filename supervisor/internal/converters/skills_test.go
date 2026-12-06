package converters_test

import (
	"context"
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

var _ = Describe("skill source contract", func() {
	var schema *openapi3.Schema
	archive := `{"archive":{"path":"/axernel/skill-bundles/uploaded-skills.zip","sha256":"` + strings.Repeat("a", 64) + `"}}`

	BeforeEach(func() {
		document, err := openapi3.NewLoader().LoadFromData(contract.OpenAPI)
		Expect(err).NotTo(HaveOccurred())
		Expect(document.Validate(context.Background())).To(Succeed())
		schema = document.Components.Schemas["SkillSource"].Value
	})

	DescribeTable(
		"preserves source details through conversion and presentation",
		func(body string, expected models.SkillSource) {
			var value any
			Expect(json.Unmarshal([]byte(body), &value)).To(Succeed())
			Expect(schema.VisitJSON(value)).To(Succeed())
			var source api.SkillSource
			Expect(json.Unmarshal([]byte(body), &source)).To(Succeed())
			assignment, err := converters.ToRunAssignment(api.AssignRunRequest{
				Spec: api.RunSpec{
					Input: api.RunInput{DataInput: &api.DataInput{Data: map[string]interface{}{"task": "review"}}},
					Agent: api.AgentSpec{Skills: []api.SkillSource{source}},
				},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(assignment.Spec.Agent.Skills).To(Equal([]models.SkillSource{expected}))

			response, err := presenters.PresentRun(models.Run{Spec: assignment.Spec})
			Expect(err).NotTo(HaveOccurred())
			encoded, err := json.Marshal(response.Spec.Agent.Skills[0])
			Expect(err).NotTo(HaveOccurred())
			Expect(encoded).To(MatchJSON(body))
		},
		Entry("archive", archive, models.SkillSource{Archive: &models.SkillArchive{
			Path: "/axernel/skill-bundles/uploaded-skills.zip", SHA256: strings.Repeat("a", 64),
		}}),
		Entry(
			"archive without hash",
			`{"archive":{"path":"/axernel/skill-bundles/skills.zip"}}`,
			models.SkillSource{Archive: &models.SkillArchive{
				Path: "/axernel/skill-bundles/skills.zip",
			}},
		),
		Entry(
			"Git branch and subdirectory",
			`{"git":{"url":"https://github.com/acme/skills.git","ref":"main","path":"skills"}}`,
			models.SkillSource{Git: &models.GitSkillSource{
				URL: "https://github.com/acme/skills.git", Ref: "main", Path: "skills",
			}},
		),
		Entry(
			"SSH-style GitHub URL",
			`{"git":{"url":"ssh://git@github.com/acme/skills.git","ref":"main"}}`,
			models.SkillSource{Git: &models.GitSkillSource{
				URL: "ssh://git@github.com/acme/skills.git", Ref: "main",
			}},
		),
		Entry(
			"SCP-style GitHub URL",
			`{"git":{"url":"git@github.com:acme/skills.git","ref":"main"}}`,
			models.SkillSource{Git: &models.GitSkillSource{
				URL: "git@github.com:acme/skills.git", Ref: "main",
			}},
		),
		Entry(
			"Git tag and repository root",
			`{"git":{"url":"https://github.com/acme/skills.git","ref":"v1.2.0"}}`,
			models.SkillSource{Git: &models.GitSkillSource{
				URL: "https://github.com/acme/skills.git", Ref: "v1.2.0",
			}},
		),
	)

	DescribeTable(
		"rejects invalid source entries",
		func(body string) {
			var value any
			Expect(json.Unmarshal([]byte(body), &value)).To(Succeed())
			Expect(schema.VisitJSON(value)).NotTo(Succeed())
		},
		Entry("neither source", `{}`),
		Entry(
			"relative archive path",
			strings.Replace(archive, "/axernel/skill-bundles/uploaded-skills.zip", "uploaded-skills.zip", 1),
		),
		Entry(
			"both sources",
			strings.TrimSuffix(archive, "}")+`,"git":{"url":"https://github.com/acme/skills.git","ref":"main"}}`,
		),
		Entry("redundant skill name", strings.TrimSuffix(archive, "}")+`,"name":"review"}`),
		Entry("empty archive hash", `{"archive":{"path":"/axernel/skill-bundles/skills.zip","sha256":""}}`),
		Entry("missing Git ref", `{"git":{"url":"https://github.com/acme/skills.git"}}`),
		Entry("non-GitHub repository", `{"git":{"url":"https://gitlab.com/acme/skills.git","ref":"main"}}`),
		Entry("non-HTTPS Git URL", `{"git":{"url":"http://github.com/acme/skills.git","ref":"main"}}`),
		Entry("empty Git path", `{"git":{"url":"https://github.com/acme/skills.git","ref":"main","path":""}}`),
	)
})
