package registry

import "github.com/slayer-engine/manufactory/gadgets/assembly"

// AssemblySchema is the JSON schema the profile of every assembly is
// checked against, which a test of an assembly's profile asks for in
// place of a path to it.
func AssemblySchema() []byte { return assembly.Schema() }
