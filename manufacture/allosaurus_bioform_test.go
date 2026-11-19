package manufacture

import (
	"github.com/janearc/slayer/maths"
	"math"
	"testing"
)

func TestAllosaurusPlantedFootWorldContact(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		for _, start := range []float64{0, 2} {
			if side > 0 {
				start += 1
			}
			_, _, _, first := allosaurusLeg(start, side)
			anchor := first.X + start*(.56/1.2)
			for _, dt := range []float64{.2, .5, 1.0, 1.19} {
				_, _, _, foot := allosaurusLeg(start+dt, side)
				worldX := foot.X + (start+dt)*(.56/1.2)
				if math.Abs(worldX-anchor) > 1e-10 {
					t.Fatalf("side %g planted x %.9f != %.9f", side, worldX, anchor)
				}
				if math.Abs(foot.Y-.095) > 1e-10 {
					t.Fatalf("side %g stance foot raised: %g", side, foot.Y)
				}
			}
		}
	}
	_, _, _, swing := allosaurusLeg(1.6, -1)
	if swing.Y <= .095 {
		t.Fatal("swing foot did not lift")
	}
}
func TestAllosaurusRejectsNonfiniteTime(t *testing.T) {
	for _, bad := range []float64{math.NaN(), math.Inf(1)} {
		if _, err := AllosaurusStudy(bad, maths.Local()); err == nil {
			t.Fatalf("accepted %g", bad)
		}
	}
}
