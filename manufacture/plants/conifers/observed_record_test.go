package conifers_test

import (
	_ "embed"
	"fmt"
	"strings"
	"testing"

	"github.com/janearc/slayer/manufacture"
	"github.com/janearc/slayer/maths"
)

//go:embed testdata/observed-hulls.tsv
var observedRecord string

// TestObservedConifersMatchRecordedHulls checks the new rows through the
// conifer constructor, including crown envelope and coarse material colours.
func TestObservedConifersMatchRecordedHulls(t *testing.T) {
	book := bookOf(t)
	authored := authoredNames()
	var out strings.Builder
	for _, name := range book.Species() {
		if authored[name] {
			continue
		}
		fmt.Fprintf(&out, "%s\t%s\n", name, observedHull(t, book, name))
	}
	if out.String() != observedRecord {
		t.Fatalf("observed conifer catalogue differs:\n%s", out.String())
	}
}

func observedHull(t *testing.T, book *manufacture.PlantBook, name string) string {
	t.Helper()
	plant, err := book.New(manufacture.PlantOptions{Species: name})
	if err != nil {
		t.Fatal(err)
	}
	made, err := manufacture.MakeWithComplexity(plant, manufacture.Sow(17), "hull")
	if err != nil {
		t.Fatal(err)
	}
	things, err := made.Things(maths.Subspace{})
	if err != nil {
		t.Fatal(err)
	}
	return manufacture.Digest(things, nil)
}
