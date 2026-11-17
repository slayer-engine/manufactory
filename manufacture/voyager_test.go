package manufacture

import (
	"reflect"
	"testing"

	"github.com/janearc/slayer/research"
)

func TestVoyagerTwinsShareACompleteDetailedAssembly(t *testing.T) {
	one := mustMake(t, "voyager-1", 17)
	two := mustMake(t, "voyager-2", 17)
	if len(one.parts) < 100 {
		t.Fatalf("Voyager has %d parts; want a multi-subsystem model", len(one.parts))
	}
	if faces := one.faces(); faces < 3000 {
		t.Fatalf("Voyager has %d faces; want visible assembly detail", faces)
	}
	if !reflect.DeepEqual(one.skins(), two.skins()) || !reflect.DeepEqual(one.groups, two.groups) {
		t.Fatal("identical Voyager twins diverged in geometry or materials")
	}
	for material, skin := range one.skins() {
		if _, err := skin.meshed(); err != nil {
			var prefix surface
			ordinal := 0
			for index, piece := range one.parts {
				if piece.of != material {
					continue
				}
				prefix = append(prefix, piece.skin()...)
				ordinal++
				if _, prefixErr := prefix.meshed(); prefixErr != nil {
					t.Fatalf("Voyager material slot %d first fails at part %d (%T; material ordinal %d): %v", material, index, piece.shape, ordinal, prefixErr)
				}
			}
			t.Fatalf("Voyager material slot %d is not a valid scene mesh: %v", material, err)
		}
	}
	row, err := kindNamed("voyager-1")
	if err != nil {
		t.Fatal(err)
	}
	demo, err := MakeWithComplexity(row, sow(17), "demo")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Voyager per twin: %d pieces, %d standard faces, %d demo faces", len(one.parts), one.faces(), demo.faces())
	if len(demo.parts) != len(one.parts) || demo.faces() > 100000 {
		t.Fatalf("demo representation has %d parts and %d faces; want the same assembly under the 100k-face draw limit", len(demo.parts), demo.faces())
	}
	for _, name := range []string{
		"voyager-hga-diameter-metres",
		"voyager-magnetometer-boom-metres",
		"voyager-radio-antennas-metres",
		"voyager-rtg-boom-metres",
		"voyager-science-boom-metres",
		"voyager-bus-diameter-metres",
	} {
		if value := research.Value(name); value <= 0 {
			t.Errorf("source dimension %q is missing: %v", name, value)
		}
	}
}
