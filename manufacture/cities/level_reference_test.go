package cities

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"os"
	"strings"
	"testing"
)

// The digests below were taken from the drawings as they were before
// there were levellers, at the commit the leveller branched from. A
// design drawn at one level is drawn now by a pass whose leveller is that
// level; it must draw every part, in order, where it stood, bit for bit.

// referenceDrawings are the digests of terraces and towers drawn before
// there were levellers, by what was drawn: a line each, the name and the
// digest apart by a tab.
func referenceDrawings(t *testing.T) map[string]string {
	t.Helper()
	text, err := os.ReadFile("testdata/level-reference.txt")
	if err != nil {
		t.Fatal(err)
	}
	held := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(text)),
		"\n") {
		name, digest, found := strings.Cut(line, "\t")
		if !found {
			t.Fatalf("a reference line with no tab: %q", line)
		}
		held[name] = digest
	}
	return held
}

// digestOf is a hash of drawn parts: each mesh's name and corners, its
// place, its material's name and colours, and its lamp, in order.
func digestOf(t *testing.T, drawn []Rendered, trees []Tree) string {
	t.Helper()
	sum := sha256.New()
	for _, one := range drawn {
		fmt.Fprint(sum, one.Mesh.Name, one.Place, one.Material.Name,
			one.Material.Colour, one.Material.Glow, one.Lamp)
		for _, triangle := range one.Mesh.Triangles {
			write(t, sum, triangle)
		}
	}
	for _, tree := range trees {
		fmt.Fprint(sum, tree)
	}
	return fmt.Sprintf("%x", sum.Sum(nil))
}

// write writes a value to a hash in its bytes.
func write(t *testing.T, sum hash.Hash, value any) {
	t.Helper()
	if err := binary.Write(sum, binary.LittleEndian, value); err != nil {
		t.Fatal(err)
	}
}

// refused is what a digest holds of a drawing that was refused.
func refused(err error) string { return "refused: " + err.Error() }

// terraceDrawing is the digest of a terrace drawn at a level.
func terraceDrawing(t *testing.T, culture string, seed Seed,
	level Detail) string {
	t.Helper()
	design, err := terraceAtDetail(culture, seed, nil, level)
	if err != nil {
		return refused(err)
	}
	drawn, err := design.Rendered(level)
	if err != nil {
		return refused(err)
	}
	return digestOf(t, drawn, nil)
}

// towerDrawing is the digest of a tower drawn at a level, with its trees.
func towerDrawing(t *testing.T, seed Seed, irregularity float64,
	pins Pins, level Detail) string {
	t.Helper()
	tower := towerOf(t, seed, irregularity, pins)
	design, err := tower.Design(level, 0)
	if err != nil {
		return refused(err)
	}
	drawn, err := design.Rendered(level)
	if err != nil {
		return refused(err)
	}
	return digestOf(t, drawn, tower.Trees())
}

// referenceCases are the drawings the digests hold, by name.
func referenceCases(t *testing.T) map[string]func() string {
	planted := true
	cases := map[string]func() string{}
	for _, culture := range []string{"groningen", "portofino", "midwest"} {
		for _, seed := range []Seed{1, 2, 3} {
			for _, level := range []Detail{"hull", "quick", "demo"} {
				name := fmt.Sprintf("terrace %s %d %s", culture, seed,
					level)
				cases[name] = func() string {
					return terraceDrawing(t, culture, seed, level)
				}
			}
		}
	}
	for _, seed := range []Seed{1, 2, 3, 4} {
		for _, level := range []Detail{"hull", "quick"} {
			for _, irregular := range []float64{0, 0.8, 1} {
				name := fmt.Sprintf("tower %d %v %s", seed, irregular,
					level)
				cases[name] = func() string {
					return towerDrawing(t, seed, irregular, Pins{}, level)
				}
			}
			name := fmt.Sprintf("planted tower %d %s", seed, level)
			cases[name] = func() string {
				return towerDrawing(t, seed, 0.5, Pins{Planted: &planted},
					level)
			}
		}
	}
	return cases
}

func TestAConstantLevellerDrawsTerracesAndTowersAsTheyWereDrawn(
	t *testing.T) {
	held := referenceDrawings(t)
	cases := referenceCases(t)
	if len(cases) != len(held) {
		t.Errorf("%d drawings for %d digests", len(cases), len(held))
	}
	for name, drawing := range cases {
		if got := drawing(); got != held[name] {
			t.Errorf("%s: %s, not %s", name, got, held[name])
		}
	}
}
