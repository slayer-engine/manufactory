package manufacture

import (
	"errors"
	"slices"
	"testing"

	"github.com/janearc/slayer/manufacture/cities"
	"github.com/janearc/slayer/maths"
)

// overlapTolerance is how far two parts' boxes may sink into each other,
// in metres, before they are said to overlap.
const overlapTolerance = 1e-9

func TestTheScavengedClusterIsOneGoodOfSeveralKindsAndTethers(t *testing.T) {
	made := mustMake(t, "scavenged-cluster", 1)
	if got := len(made.slots()); got < 5 {
		t.Errorf("%d materials, want those of three kinds and the tether",
			got)
	}
	tethered := false
	for _, look := range made.dressed {
		tethered = tethered || look.Name == "cities lashing"
	}
	if !tethered {
		t.Error("no material of the cluster is the tether's")
	}
	if size := made.Bounds().Max.Sub(made.Bounds().Min); size.Len() < 20 {
		t.Errorf("the cluster spans only %v", size)
	}
}

func TestTheClustersPartsAreFromTheListAndDoNotOverlap(t *testing.T) {
	laid, err := laidOut(sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	if len(laid.parts) != laid.plan.Count {
		t.Fatalf("%d parts, want %d", len(laid.parts), laid.plan.Count)
	}
	for _, part := range laid.parts {
		if !slices.Contains(laid.plan.Kinds, part.kind) {
			t.Errorf("a part is a %s, which the list does not name", part.kind)
		}
	}
	for first, one := range laid.cluster.Joins {
		for _, other := range laid.cluster.Joins[first+1:] {
			if cities.Overlap(laid.parts[one.Piece].piece.At(one.Offset),
				laid.parts[other.Piece].piece.At(other.Offset),
				overlapTolerance) {
				t.Fatalf("parts %d and %d overlap", one.Piece, other.Piece)
			}
		}
	}
}

func TestTheSameSeedMakesTheSameScavengedCluster(t *testing.T) {
	first, err := laidOut(sow(4), "quick")
	if err != nil {
		t.Fatal(err)
	}
	again, _ := laidOut(sow(4), "quick")
	other, _ := laidOut(sow(5), "quick")
	if first.report() != again.report() {
		t.Error("seed 4 made two clusters")
	}
	for index := range first.cluster.Joins {
		if first.cluster.Joins[index].Offset !=
			again.cluster.Joins[index].Offset {
			t.Fatalf("part %d docked in two places", index)
		}
	}
	if first.report() == other.report() &&
		first.cluster.Centre == other.cluster.Centre {
		t.Error("two seeds made one cluster")
	}
}

// The occupants and the density of the cluster of the orbit set are
// logged, for the set's comment and the report.
func TestTheClusterSaysWhoLivesInIt(t *testing.T) {
	laid, err := laidOut(sow(11), "quick")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(laid.report())
	for _, join := range laid.cluster.Joins {
		part := laid.parts[join.Piece]
		t.Logf("%s at %v, box %v, %.0f m^3", part.kind, join.Offset,
			part.piece.At(join.Offset), part.piece.Volume)
	}
	have := laid.plan.Interior.Occupancy(laid.cluster.Volume)
	if !(have.Occupants > 0 && have.Density() > 0) {
		t.Errorf("the cluster holds %v", have)
	}
}

func TestAPartEnclosesTheVolumeOfItsSolids(t *testing.T) {
	for name, between := range map[string][2]float64{
		"yurt": {40, 80}, "winnebago": {60, 90}, "alfa-hero": {1, 1e6}} {
		part, err := partOf(name, 1, "quick")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if part.piece.Volume < between[0] || part.piece.Volume > between[1] {
			t.Errorf("%s encloses %v m^3, want %v to %v", name,
				part.piece.Volume, between[0], between[1])
		}
	}
}

func TestAPartOfAPartIsRefusedAndSoIsAnUnknownKind(t *testing.T) {
	if _, err := partOf(scavengedKind, 1, "quick"); err == nil {
		t.Error("a cluster was made a part of a cluster")
	}
	if _, err := partOf("no-such-kind", 1, "quick"); err == nil {
		t.Error("a kind nobody has was made a part")
	}
	if _, err := partOf("yurt", 1, "no such level"); err == nil {
		t.Error("a part was made at a level nobody names")
	}
}

func TestAScavengedClusterNeedsASownSeed(t *testing.T) {
	if _, err := (scavengedRow{}).made(seed{}); !errors.Is(err, errGood) {
		t.Errorf("an unsown seed made a cluster: %v", err)
	}
}

func TestOnlyAPartInTheSizeRangeFits(t *testing.T) {
	plan := cities.Plan{SizeLeast: 3, SizeMost: 120}
	of := func(size float64) cities.Piece {
		return cities.Piece{Box: maths.Box{Max: maths.V(1, size, 2)}}
	}
	for size, want := range map[float64]bool{2: false, 3: true, 50: true,
		120: true, 121: false} {
		if got := fitsSize(plan, of(size)); got != want {
			t.Errorf("a part %v m long fits: %v, want %v", size, got, want)
		}
	}
}
