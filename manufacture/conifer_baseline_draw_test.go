//go:build draw && darwin && arm64

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestConifersKeepPreProfileOutput checks the actual 6ac6dc56 output. This
// witness does not replace the independently maintained catalogue records.
//
//	tests: MakeWithComplexity, referenceDigest
//	behaviour: four conifers with their original finish match their output recorded before profiles, in eight cases each
//	ft:id=manufacture.conifer_baseline_draw.conifers_keep_pre_profile_output
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestConifersKeepPreProfileOutput(t *testing.T) {
	file, err := os.Open("testdata/conifer-pre-profile-6ac6dc56-arm64.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	names := map[string]int{"spruce": 0, "norway": 0, "coast-redwood": 0, "giant-sequoia": 0}
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		fields := strings.Fields(scan.Text())
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if len(fields) != 4 {
			t.Fatalf("invalid baseline: %q", scan.Text())
		}
		if _, found := names[fields[0]]; !found {
			t.Fatalf("unknown baseline kind %q", fields[0])
		}
		number, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		names[fields[0]]++
		t.Run(fields[0]+"_"+fields[1]+"_"+fields[2], func(t *testing.T) {
			kind, err := defaultConiferProfiles.NewConifer(fields[0])
			if err != nil {
				t.Fatal(err)
			}
			// Compare the original finish against the historical witness. Each
			// selection owns its materials. Current finishes have separate records.
			var materials looks
			switch row := kind.how.(type) {
			case conifer:
				materials = row.dressed
			case physicalSpruce:
				materials = row.legacy.dressed
			default:
				t.Fatalf("unexpected conifer maker %T", row)
			}
			for _, slot := range []slot{body, leaf} {
				materials[slot].Gloss, materials[slot].Satin = 0, 0
			}
			made, err := MakeWithComplexity(kind, Sow(number), fields[2])
			if err != nil {
				t.Fatal(err)
			}
			if got := referenceDigest(t, made); got != fields[3] {
				t.Errorf("historical finish digest %s, want %s", got, fields[3])
			}
		})
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	for name, n := range names {
		if n != 8 {
			t.Errorf("%s has %d baseline cases, want 8", name, n)
		}
	}
}
