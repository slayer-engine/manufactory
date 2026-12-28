// Package profile holds the schema that every gadget assembly profile is checked by.
package profile

import (
	_ "embed"
	"slices"
)

//go:embed gadget-assembly.schema.json
var schemaRaw []byte

// Schema is the JSON schema every gadget assembly profile is checked
// against. It is a copy: the caller may change it.
func Schema() []byte { return slices.Clone(schemaRaw) }
