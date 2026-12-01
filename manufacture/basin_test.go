package manufacture

import (
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestTidalBasinFactorySpecimensStage(t *testing.T) {
	for _, row := range []struct {
		name, detail         string
		minHeight, maxHeight float64
		minWidth             float64
	}{
		{"yoshino-cherry", "demo", 6, 9, 6},
		{"basin-meadow", "quick", .13, .26, 2.2},
		{"jefferson-memorial", "demo", 36, 39, 50},
		{"mlk-memorial", "quick", 11, 11.7, 44},
	} {
		t.Run(row.name, func(t *testing.T) {
			kind, err := KindNamed(row.name)
			if err != nil {
				t.Fatal(err)
			}
			grown, err := MakeWithComplexity(kind, Sow(30), row.detail)
			if err != nil {
				t.Fatal(err)
			}
			bound := grown.Bounds()
			size := bound.Max.Sub(bound.Min)
			if size.Y < row.minHeight || size.Y > row.maxHeight || size.X < row.minWidth {
				t.Fatalf("unrecognizable specimen size %v", size)
			}
			pieces, err := grown.Things(maths.Local())
			if err != nil || len(pieces) == 0 {
				t.Fatalf("failed to stage surfaces: %d, %v", len(pieces), err)
			}
		})
	}
}

func TestFloweringStudySpecimensStage(t *testing.T) {
	for _, name := range []string{"yoshino-blossom", "fallen-cherry-petals", "jacaranda",
		"japanese-wisteria", "southern-indian-azalea", "brugmansia", "star-magnolia"} {
		t.Run(name, func(t *testing.T) {
			kind, err := KindNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			specimen, err := MakeWithComplexity(kind, Sow(30), "quick")
			if err != nil {
				t.Fatal(err)
			}
			meshes, err := specimen.Things(maths.Local())
			if err != nil || len(meshes) < 2 {
				t.Fatalf("staging %s: %d meshes, %v", name, len(meshes), err)
			}
		})
	}
}

func TestYoshinoCrownQuadruplesBlossoms(t *testing.T) {
	for _, wood := range []bool{false, true} {
		for _, number := range []uint64{8, 9, 30} {
			from := sow(number)
			var one, crown cherrySurfaces
			axis := maths.V(.2, 1, .1).Unit()
			one.umbel(from, maths.V(0, 1, 0), axis, wood, false, 1.9)
			stems := 0
			crown.crownUmbels(from, maths.V(0, 1, 0), axis, wood, false, 1.9, func(maths.Vec) {
				stems++
			})
			want := 4 * (len(one[0]) + len(one[1]) + len(one[2]))
			got := len(crown[0]) + len(crown[1]) + len(crown[2])
			wantStems := 0
			if wood {
				wantStems = 3
			}
			if got != want || stems != wantStems {
				t.Fatalf("seed %d, wood %v: %d petal faces want %d, %d stems", number, wood, got, want, stems)
			}
		}
	}
}
