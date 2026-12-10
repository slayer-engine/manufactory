// Command gen writes names_gen.go from names.list, in the directory it
// is run in, which is where go generate runs it.
package main

import (
	"fmt"
	"os"

	"github.com/slayer-engine/manufactory/registry/internal/namegen"
)

// source and target are the list it reads and the Go file it writes.
const (
	source = "names.list"
	target = "names_gen.go"
)

// packageName is the package of the file it writes.
const packageName = "registry"

// filePermission is the mode of the file it writes.
const filePermission = 0o644

// main generates the file or says why it could not.
func main() {
	if err := generate(); err != nil {
		fmt.Fprintln(os.Stderr, "registry/gen:", err)
		os.Exit(1)
	}
}

// generate reads the list and writes the Go file.
func generate() error {
	list, err := os.Open(source)
	if err != nil {
		return err
	}
	defer list.Close()
	rows, err := namegen.Parse(list)
	if err != nil {
		return err
	}
	code, err := namegen.Generate(rows, packageName)
	if err != nil {
		return err
	}
	return os.WriteFile(target, code, filePermission)
}
