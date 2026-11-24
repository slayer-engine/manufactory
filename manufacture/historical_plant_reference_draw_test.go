//go:build draw && darwin && arm64

package manufacture

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestHistoricalPlantGeometry preserves the directly registered specimens
// captured before plant names moved into checked profile books.
func TestHistoricalPlantGeometry(t *testing.T) {
	file, err := os.Open("testdata/historical-plants-reference-arm64.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scan := bufio.NewScanner(file)
	seen := map[string]bool{}
	for scan.Scan() {
		fields := strings.Fields(scan.Text())
		if len(fields) != 4 {
			t.Fatalf("invalid historical plant record: %q", scan.Text())
		}
		key := strings.Join(fields[:3], " ")
		if seen[key] {
			t.Fatalf("duplicate historical plant record %s", key)
		}
		seen[key] = true
		seed, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(fields[0]+"_"+fields[1]+"_"+fields[2], func(t *testing.T) {
			referenceSpecimen(t, fields[0], seed, fields[2], fields[3], "")
		})
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	names, err := os.ReadFile("testdata/historical-plants-names.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range strings.Fields(string(names)) {
		for _, seed := range []string{"5", "11"} {
			for _, detail := range []string{"hull", "clumps", "quick", "demo"} {
				key := strings.Join([]string{name, seed, detail}, " ")
				if !seen[key] {
					t.Errorf("missing historical plant record %s", key)
				}
			}
		}
	}
	if len(strings.Fields(string(names))) != 12 || len(seen) != 96 {
		t.Fatalf("historical plant population: got %d names and %d records", len(strings.Fields(string(names))), len(seen))
	}
}
