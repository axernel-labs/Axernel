package agent

import (
	"bytes"
	"encoding/json"
	"fmt"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	agentInputSchemaID  = "urn:axernel:input-schema"
	agentOutputSchemaID = "urn:axernel:output-schema"
)

func validateSchemas(spec models.AgentSpec) error {
	if err := validateSchema(spec.OutputSchema, agentOutputSchemaID); err != nil {
		return invalidSchema("Output", err)
	}

	if len(spec.InputSchema) > 0 {
		if err := validateSchema(spec.InputSchema, agentInputSchemaID); err != nil {
			return invalidSchema("Input", err)
		}
	}
	return nil
}

func validateSchema(raw json.RawMessage, schemaID string) error {
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("decode schema: %w", err)
	}
	if _, ok := document.(map[string]any); !ok {
		return fmt.Errorf("schema must be a JSON object")
	}

	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(jsonschema.SchemeURLLoader{})
	if err := compiler.AddResource(schemaID, document); err != nil {
		return fmt.Errorf("register schema: %w", err)
	}
	if _, err := compiler.Compile(schemaID); err != nil {
		return fmt.Errorf("compile schema: %w", err)
	}
	return nil
}

func invalidSchema(name string, cause error) error {
	return &apperrors.Error{
		Code:    apperrors.CodeInvalidRequest,
		Message: name + " schema is invalid.",
		Cause:   cause,
	}
}
