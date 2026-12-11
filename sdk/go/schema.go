package axernel

import (
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
)

// Schema is a JSON Schema document.
type Schema map[string]any

// SchemaOf describes T as a JSON Schema. Fields without omitempty are required, and a jsonschema tag becomes
// the field's description. It panics when T cannot be written as JSON, for example when it has a func field.
func SchemaOf[T any]() Schema {
	schema, err := schemaOf[T]()
	if err != nil {
		panic(fmt.Sprintf("axernel: schema of %T: %v", *new(T), err))
	}
	return schema
}

func schemaOf[T any]() (Schema, error) {
	generated, err := jsonschema.For[T](nil)
	if err != nil {
		return nil, err
	}
	document, err := json.Marshal(generated)
	if err != nil {
		return nil, err
	}
	var schema Schema
	return schema, json.Unmarshal(document, &schema)
}

// copy is deep, because a schema nests maps and lists.
func (s Schema) copy() Schema {
	if s == nil {
		return nil
	}
	document, _ := json.Marshal(s)
	var copied Schema
	_ = json.Unmarshal(document, &copied)
	return copied
}
