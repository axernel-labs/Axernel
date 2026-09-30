package submissionmcp

import (
	"encoding/json"
	"fmt"

	contract "github.com/Stackdome/Axernel-Strands/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/getkin/kin-openapi/openapi3"
)

func buildInputSchema(outputSchema json.RawMessage) (map[string]any, error) {
	// Load a fresh document so mutations remain local to this run.
	document, err := openapi3.NewLoader().LoadFromData(contract.OpenAPI)
	if err != nil {
		return nil, fmt.Errorf("load submission contract: %w", err)
	}

	submissionSchema := document.Components.Schemas["SubmissionCandidate"]
	inlineSubmissionSchemaReferences(submissionSchema)

	encodedSchema, err := json.Marshal(submissionSchema)
	if err != nil {
		return nil, fmt.Errorf("encode submission schema: %w", err)
	}
	var toolSchema map[string]any
	if err := json.Unmarshal(encodedSchema, &toolSchema); err != nil {
		return nil, fmt.Errorf("decode submission schema object: %w", err)
	}
	toolSchema["type"] = "object"

	// Can either be:
	// - kind result, which has a value property, whose schema is the output schema (which is stored in 'outputSchema')
	// - kind needs_input, which has a questions property.
	// - kind unable_to_complete, which has a reason property.
	outcomeSchemas := toolSchema["oneOf"].([]any)
	for _, outcomeSchema := range outcomeSchemas {
		outcome := outcomeSchema.(map[string]any)
		properties := outcome["properties"].(map[string]any)

		kind := properties["kind"].(map[string]any)
		allowedKinds := kind["enum"].([]any)
		if allowedKinds[0] == models.SubmissionKindResult {
			properties["value"] = outputSchema
			break
		}
	}
	return toolSchema, nil
}

func inlineSubmissionSchemaReferences(reference *openapi3.SchemaRef) {
	// The loader resolved Value already. Clearing Ref serializes that definition
	// instead of a reference such as {"$ref":"#/components/schemas/Question"}.
	reference.Ref = ""
	resolvedSchema := reference.Value

	for _, outcome := range resolvedSchema.OneOf {
		inlineSubmissionSchemaReferences(outcome)
	}
	for _, property := range resolvedSchema.Properties {
		inlineSubmissionSchemaReferences(property)
	}
	if resolvedSchema.Items != nil {
		inlineSubmissionSchemaReferences(resolvedSchema.Items)
	}
}
