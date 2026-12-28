package garments_test

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
	"github.com/slayer-engine/manufactory/manufacture/clothing/garments"
	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// uneven is how much longer than the other a seam's one edge may be, where
// the pattern does not say it is gathered.
const uneven = .10

// badly is each seam of a cut whose two edges do not go together.
func badly(cut *pattern.Cut) []string {
	var found []string
	for _, seam := range cut.Seams {
		one := cut.Panels[seam.One.Panel].Name + "." + seam.One.Edge
		two := cut.Panels[seam.Two.Panel].Name + "." + seam.Two.Edge
		gathers := cut.Garment.Gathers
		if slices.Contains(gathers, one) || slices.Contains(gathers, two) {
			continue
		}
		if seam.Long > (1+uneven)*seam.Short {
			found = append(found, one+" to "+two)
		}
	}
	return found
}

// loose is each piece of a cut that no seam holds.
func loose(cut *pattern.Cut) []string {
	var found []string
	for i, panel := range cut.Panels {
		if !slices.ContainsFunc(cut.Seams, func(seam pattern.Seam) bool {
			return seam.One.Panel == i || seam.Two.Panel == i
		}) {
			found = append(found, panel.Name)
		}
	}
	return found
}

// cutFor is a garment cut to a form, coarse.
func cutFor(test *testing.T, garment *pattern.Garment, build string) (*pattern.Cut, error) {
	test.Helper()
	const grain = .036
	body, err := form.New(build, form.Standing)
	if err != nil {
		test.Fatal(err)
	}
	taken, err := body.Take()
	if err != nil {
		test.Fatal(err)
	}
	return garment.Cut(taken, grain)
}

// TestEveryGarmentCutsToEveryForm
//
//	tests: Named, Kinds
//	behaviour: every garment is of a cloth there is, cuts to all four forms, and is all sewn, evenly
//	added: 2026-12-24
func TestEveryGarmentCutsToEveryForm(test *testing.T) {
	kinds, err := garments.Kinds()
	if err != nil {
		test.Fatal(err)
	}
	for _, name := range slices.Sorted(maps.Keys(kinds)) {
		garment, err := garments.Named(name)
		if err != nil {
			test.Error(err)
			continue
		}
		if _, err := textiles.Named(garment.Cloth); err != nil {
			test.Errorf("%s: %v", name, err)
		}
		for build := range form.Builds {
			cut, err := cutFor(test, garment, build)
			if err != nil {
				test.Errorf("on the %s form: %v", build, err)
				continue
			}
			for _, piece := range loose(cut) {
				test.Errorf("%s: its %s is sewn to nothing", name, piece)
			}
			for _, seam := range badly(cut) {
				test.Errorf("%s on the %s form: %s is badly matched", name, build, seam)
			}
		}
	}
}

// insideSeam is how much longer one edge of a leg's inside seam is than the
// other, as a share, at the worst of the four forms.
func insideSeam(test *testing.T, garment *pattern.Garment) float64 {
	test.Helper()
	worst := 0.0
	for build := range form.Builds {
		cut, err := cutFor(test, garment, build)
		if err != nil {
			test.Fatal(err)
		}
		for _, seam := range cut.Seams {
			if seam.One.Edge == "thigh-in" {
				worst = max(worst, seam.Long/seam.Short-1)
			}
		}
	}
	return worst
}

// TestAJeansLegIsNotPulledAlongItsInsideSeam
//
//	tests: pattern.Garment.Cut
//	behaviour: on all four forms the front and back of both jeans have inside seams of one length
//	added: 2026-12-24
func TestAJeansLegIsNotPulledAlongItsInsideSeam(test *testing.T) {
	const alike = .01
	for _, name := range []string{"flared-jeans", "pale-jeans"} {
		garment, err := garments.Named(name)
		if err != nil {
			test.Fatal(err)
		}
		if worst := insideSeam(test, garment); worst > alike {
			test.Errorf("%s: one inside seam is %.1f%% longer than the other", name, 100*worst)
		}
	}
}

// TestAForkCutLevelPullsTheFront
//
//	tests: pattern.Garment.Cut
//	behaviour: with the back's fork cut no lower than the front's, one inside seam is much the longer
//	anti-test of: TestAJeansLegIsNotPulledAlongItsInsideSeam
//	added: 2026-12-24
func TestAForkCutLevelPullsTheFront(test *testing.T) {
	const pulled = .05
	garment, err := garments.Named("flared-jeans")
	if err != nil {
		test.Fatal(err)
	}
	for i := range garment.Let {
		if garment.Let[i].Name == "back-fork" {
			garment.Let[i] = pattern.Name{Name: "back-fork", Sum: "-rise"}
		}
	}
	if worst := insideSeam(test, garment); worst < pulled {
		test.Errorf("a level fork is only %.1f%% out", 100*worst)
	}
}

// TestAGarmentWithASeamToNothingIsRefused
//
//	tests: Named
//	behaviour: a dress whose skirt is sewn to an edge it has not is refused, and so is a name nobody has
//	anti-test of: TestEveryGarmentCutsToEveryForm
//	added: 2026-12-24
func TestAGarmentWithASeamToNothingIsRefused(test *testing.T) {
	garment, err := garments.Named("knit-flared")
	if err != nil {
		test.Fatal(err)
	}
	garment.Seams = append(garment.Seams, [2]string{"front.low", "skirt-front.nowhere"})
	if _, err := cutFor(test, garment, "middling"); !errors.Is(err, pattern.ErrPattern) {
		test.Errorf("sewn to nothing, it gives %v", err)
	}
	if _, err := garments.Named("nothing-at-all"); !errors.Is(err, garments.ErrGarment) {
		test.Errorf("a garment there is not gives %v", err)
	}
}
