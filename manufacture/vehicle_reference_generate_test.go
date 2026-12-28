//go:build darwin && arm64

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

// TestWriteVehicleReference writes the trucks' reference rows when
// VEHICLE_REFERENCE_OUT names a file, and is skipped otherwise, as the
// stage lights' are. The rows are an authored record: regenerate them
// only when a truck's authored geometry deliberately changes, and say
// so in the change.
//
//	tests: truckRows, MakeWithComplexity, referenceDigest
//	behaviour: when VEHICLE_REFERENCE_OUT names a file, truck digests and refusals are written to it
//	ft:id=manufacture.vehicle_reference_generate.write_vehicle_reference
//	ft:role=correctness
//	ft:inputs=seeded-rng;env-gated
//	ft:objective=none
//	added: 2026-11-14
func TestWriteVehicleReference(t *testing.T) {
	path := os.Getenv("VEHICLE_REFERENCE_OUT")
	if path == "" {
		t.Skip("set VEHICLE_REFERENCE_OUT to write the rows")
	}
	var names []string
	for name := range truckRows() {
		names = append(names, name)
	}
	sort.Strings(names)
	var out strings.Builder
	for _, name := range names {
		kind, err := KindNamed(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, seed := range []uint64{5, 11} {
			for _, level := range Complexities() {
				made, err := MakeWithComplexity(kind, Sow(seed), level)
				if err != nil {
					fmt.Fprintf(&out, "%s %d %s REFUSED %s\n", name,
						seed, level, err.Error())
					continue
				}
				fmt.Fprintf(&out, "%s %d %s %s\n", name, seed, level,
					referenceDigest(t, made))
			}
		}
	}
	text := out.String()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
