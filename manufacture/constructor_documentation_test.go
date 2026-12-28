// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestPublicFunctionsHaveDocumentation keeps the public construction API
// discoverable through go doc as new recipes and helpers are added.
//
//	tests: parser.ParseFile
//	behaviour: every exported function here has a doc comment that begins with its name
//	ft:id=manufacture.constructor_documentation.public_functions_have_documentation
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestPublicFunctionsHaveDocumentation(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
			strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), entry.Name(), nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("%s: %v", entry.Name(), err)
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Recv != nil || !function.Name.IsExported() {
				continue
			}
			found++
			if function.Doc == nil || !strings.HasPrefix(function.Doc.Text(), function.Name.Name+" ") {
				t.Errorf("%s: public function %s needs a Go documentation comment",
					entry.Name(), function.Name.Name)
			}
		}
	}
	if found == 0 {
		t.Fatal("no public manufacture functions were inspected")
	}
}

// TestDirectSceneConstructorsHaveDocumentation covers the public functions
// used when a scene builds its own geometry and media.
//
//	tests: parser.ParseFile
//	behaviour: in four scrith packages every exported function has a doc comment beginning with its name
//	ft:id=manufacture.constructor_documentation.direct_scene_constructors_have_documentation
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestDirectSceneConstructorsHaveDocumentation(t *testing.T) {
	for _, packagePath := range []string{
		"github.com/slayer-engine/scrith/mesh",
		"github.com/slayer-engine/scrith/scene/shape",
		"github.com/slayer-engine/scrith/scene/medium",
		"github.com/slayer-engine/scrith/scene/thing",
	} {
		t.Run(packagePath, func(t *testing.T) {
			output, err := exec.Command("go", "list", "-f", "{{.Dir}}", packagePath).CombinedOutput()
			if err != nil {
				t.Fatalf("locate %s: %v: %s", packagePath, err, output)
			}
			directory := strings.TrimSpace(string(output))
			entries, err := os.ReadDir(directory)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, entry := range entries {
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
					strings.HasSuffix(entry.Name(), "_test.go") {
					continue
				}
				path := directory + "/" + entry.Name()
				file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
				if err != nil {
					t.Fatalf("%s: %v", path, err)
				}
				for _, declaration := range file.Decls {
					function, ok := declaration.(*ast.FuncDecl)
					if !ok || function.Recv != nil ||
						!function.Name.IsExported() {
						continue
					}
					found++
					if function.Doc == nil || !strings.HasPrefix(function.Doc.Text(), function.Name.Name+" ") {
						t.Errorf("%s: constructor %s needs a Go documentation comment",
							path, function.Name.Name)
					}
				}
			}
			if found == 0 {
				t.Fatal("no direct scene constructors were inspected")
			}
		})
	}
}
