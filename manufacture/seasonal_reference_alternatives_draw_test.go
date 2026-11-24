//go:build draw && darwin && arm64

package manufacture

import (
	_ "embed"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"testing"
)

//go:embed testdata/chaparral-f11-alternates-arm64.txt
var chaparralAlternates string

// referenceAccepted keeps the original record and accepts the separately
// captured pre-retirement value for six chaparral cases only.
func referenceAccepted(name string, seed uint64, detail, got, original string) bool {
	if got == original {
		return true
	}
	if name != "chaparral-brush" {
		return false
	}
	for _, line := range strings.Split(chaparralAlternates, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 4 && fields[0] == name && fields[1] == strconv.FormatUint(seed, 10) && fields[2] == detail && fields[3] == got {
			return true
		}
	}
	return false
}

func TestChaparralReferenceAlternatesAreNarrow(t *testing.T) {
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(chaparralAlternates), "\n") {
		row := strings.Fields(line)
		if len(row) != 4 || row[0] != "chaparral-brush" || (row[1] != "5" && row[1] != "11") || (row[2] != "clumps" && row[2] != "quick" && row[2] != "demo") {
			t.Fatalf("unexpected alternate %q", line)
		}
		if raw, err := hex.DecodeString(row[3]); err != nil || len(raw) != 32 {
			t.Fatalf("invalid alternate digest %q", row[3])
		}
		key := row[1] + " " + row[2]
		if seen[key] {
			t.Fatalf("duplicate alternate %s", key)
		}
		seen[key] = true
		seed, _ := strconv.ParseUint(row[1], 10, 64)
		if !referenceAccepted(row[0], seed, row[2], row[3], "original") ||
			referenceAccepted(row[0], seed, row[2], strings.Repeat("0", 64), "original") ||
			referenceAccepted("other", seed, row[2], row[3], "original") {
			t.Fatalf("alternate did not constrain %s", key)
		}
	}
	if len(seen) != 6 {
		t.Fatalf("got %d chaparral alternatives, want 6", len(seen))
	}
}

// TestExistingVegetationGeometry exercises the unchanged nine-kind record
// independently of the catalogue-wide population gate.
func TestExistingVegetationGeometry(t *testing.T) {
	raw, err := os.ReadFile("testdata/vegetation-reference-arm64.txt")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		row := strings.Fields(line)
		if len(row) != 4 {
			t.Fatalf("invalid vegetation record %q", line)
		}
		key := strings.Join(row[:3], " ")
		if seen[key] {
			t.Fatalf("duplicate vegetation record %s", key)
		}
		seen[key] = true
		seed, err := strconv.ParseUint(row[1], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(row[0]+"_"+row[1]+"_"+row[2], func(t *testing.T) {
			referenceSpecimen(t, row[0], seed, row[2], row[3], "")
		})
	}
	if len(seen) != 72 {
		t.Fatalf("got %d vegetation cases, want 72", len(seen))
	}
}
