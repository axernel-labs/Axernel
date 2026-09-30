package submissionmcp

import (
	"encoding/json"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

const (
	schemaTypeObject = "object"
	schemaTypeString = "string"
)

type submissionInputSchema struct {
	Type  string                  `json:"type"`
	OneOf []responseVariantSchema `json:"oneOf"`
}

type responseVariantSchema struct {
	Type                 string                    `json:"type"`
	Properties           responseVariantProperties `json:"properties"`
	Required             []string                  `json:"required"`
	AdditionalProperties bool                      `json:"additionalProperties"`
}

type responseVariantProperties struct {
	Kind      responseKindSchema   `json:"kind"`
	Value     json.RawMessage      `json:"value,omitempty"`
	Questions *questionArraySchema `json:"questions,omitempty"`
	Reason    *stringSchema        `json:"reason,omitempty"`
}

type responseKindSchema struct {
	Type string   `json:"type"`
	Enum []string `json:"enum"`
}

type questionArraySchema struct {
	Type     string         `json:"type"`
	MinItems int            `json:"minItems"`
	MaxItems int            `json:"maxItems"`
	Items    questionSchema `json:"items"`
}

type questionSchema struct {
	Type                 string                   `json:"type"`
	Properties           questionSchemaProperties `json:"properties"`
	Required             []string                 `json:"required"`
	AdditionalProperties bool                     `json:"additionalProperties"`
}

type questionSchemaProperties struct {
	ID     stringSchema `json:"id"`
	Prompt stringSchema `json:"prompt"`
}

type stringSchema struct {
	Type      string `json:"type"`
	MinLength int    `json:"minLength,omitempty"`
	MaxLength int    `json:"maxLength,omitempty"`
}

func buildInputSchema(outputSchema json.RawMessage) submissionInputSchema {
	return submissionInputSchema{
		Type: schemaTypeObject,
		OneOf: []responseVariantSchema{
			{
				Type: schemaTypeObject,
				Properties: responseVariantProperties{
					Kind:  responseKindSchema{Type: schemaTypeString, Enum: []string{models.SubmissionKindResult}},
					Value: outputSchema,
				},
				Required:             []string{"kind", "value"},
				AdditionalProperties: false,
			},
			{
				Type: schemaTypeObject,
				Properties: responseVariantProperties{
					Kind: responseKindSchema{Type: schemaTypeString, Enum: []string{models.SubmissionKindNeedsInput}},
					Questions: &questionArraySchema{
						Type:     "array",
						MinItems: 1,
						MaxItems: 10,
						Items: questionSchema{
							Type: schemaTypeObject,
							Properties: questionSchemaProperties{
								ID:     stringSchema{Type: schemaTypeString, MinLength: 1},
								Prompt: stringSchema{Type: schemaTypeString, MinLength: 1},
							},
							Required:             []string{"id", "prompt"},
							AdditionalProperties: false,
						},
					},
				},
				Required:             []string{"kind", "questions"},
				AdditionalProperties: false,
			},
			{
				Type: schemaTypeObject,
				Properties: responseVariantProperties{
					Kind:   responseKindSchema{Type: schemaTypeString, Enum: []string{models.SubmissionKindUnableToComplete}},
					Reason: &stringSchema{Type: schemaTypeString, MinLength: 1, MaxLength: 4096},
				},
				Required:             []string{"kind", "reason"},
				AdditionalProperties: false,
			},
		},
	}
}
