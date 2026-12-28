package drape_test

import (
	"math"
	"runtime"
	"testing"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/drape"
	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
	"github.com/slayer-engine/manufactory/manufacture/clothing/garments"
	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// little is a fall short enough for a test.
var little = drape.Fineness{Grain: .036, Grow: 40, Fall: []int{30}}

// dressed is a form in some garments of the wardrobe.
func dressed(test *testing.T, pose string, fine drape.Fineness, cloth string, names ...string) (*measure.Body, []*drape.Sheet) {
	test.Helper()
	body, err := form.New("middling", pose)
	if err != nil {
		test.Fatal(err)
	}
	var all []*pattern.Garment
	for _, name := range names {
		one, err := garments.Named(name)
		if err != nil {
			test.Fatal(err)
		}
		if cloth != "" {
			one.Cloth = cloth
		}
		all = append(all, one)
	}
	cuts, err := drape.Cuts(body, all, fine)
	if err != nil {
		test.Fatal(err)
	}
	worn, err := drape.Dress(body, cuts, fine, nil)
	if err != nil {
		test.Fatal(err)
	}
	return body, worn
}

// alike is whether two sheets are the same to the bit.
func alike(one, two []maths.Vec) bool {
	if len(one) != len(two) {
		return false
	}
	for i := range one {
		if one[i] != two[i] {
			return false
		}
	}
	return true
}

// TestClothFallsTheSameOnAnyNumberOfCores
//
//	tests: Dress
//	behaviour: a tee and overalls fall to the same bits on one core, on three and on eight
//	added: 2026-12-23
func TestClothFallsTheSameOnAnyNumberOfCores(test *testing.T) {
	was := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(was)
	_, first := dressed(test, form.Standing, little, "", "tee", "work-overalls")
	for _, cores := range []int{3, 8} {
		runtime.GOMAXPROCS(cores)
		_, again := dressed(test, form.Standing, little, "", "tee", "work-overalls")
		for i := range first {
			if !alike(first[i].Points, again[i].Points) {
				test.Errorf("garment %d is not the same on %d cores", i, cores)
			}
		}
	}
}

// TestAnotherClothFallsAnotherWay
//
//	tests: Dress
//	behaviour: the same tee in denim does not fall as it does in jersey
//	anti-test of: TestClothFallsTheSameOnAnyNumberOfCores
//	added: 2026-12-23
func TestAnotherClothFallsAnotherWay(test *testing.T) {
	_, jersey := dressed(test, form.Standing, little, "", "tee")
	_, denim := dressed(test, form.Standing, little, "denim-400", "tee")
	if alike(jersey[0].Points, denim[0].Points) {
		test.Error("denim and jersey fall alike to the bit")
	}
}

// TestNothingComesThroughATeeAndOveralls
//
//	tests: Dress, Sheet.Inside, Crossings
//	behaviour: standing and reaching, no skin is through the cloth and no cloth through cloth
//	added: 2026-12-23
func TestNothingComesThroughATeeAndOveralls(test *testing.T) {
	for _, pose := range []string{form.Standing, form.ArmRaised} {
		body, worn := dressed(test, pose, drape.Quick, "", "tee", "work-overalls")
		shell := drape.NewShell(body.Posed, body.Faces)
		for i, sheet := range worn {
			if through := sheet.Inside(shell, .0004); len(through) > 0 {
				test.Errorf("%s: skin is through garment %d at %d places, first at %.3v", pose, i, len(through), through[0])
			}
		}
		if through := drape.Crossings(worn[0], worn[1]); len(through) > 0 {
			test.Errorf("%s: cloth is through cloth at %d places, first at %.3v", pose, len(through), through[0])
		}
	}
}

// TestAPushedPointIsFoundThrough
//
//	tests: Sheet.Inside, Crossings
//	behaviour: one point of the tee pushed in, or out through the bib, is found
//	anti-test of: TestNothingComesThroughATeeAndOveralls
//	added: 2026-12-23
func TestAPushedPointIsFoundThrough(test *testing.T) {
	body, worn := dressed(test, form.Standing, little, "", "tee", "work-overalls")
	shell := drape.NewShell(body.Posed, body.Faces)
	before := len(drape.Crossings(worn[0], worn[1]))
	chest, best := 0, 0.0
	for i, at := range worn[0].Points {
		if high := at.Z - 4*max(at.X, -at.X); at.Y > 1.1 && at.Y < 1.2 && high > best {
			chest, best = i, high
		}
	}
	at := worn[0].Points[chest]
	worn[0].Points[chest] = at.Add(maths.V(0, 0, .05))
	if after := len(drape.Crossings(worn[0], worn[1])); after <= before {
		test.Errorf("a point pushed 50 mm out through the bib leaves %d crossings, and there were %d", after, before)
	}
	worn[0].Points[chest] = at.Sub(maths.V(0, 0, .05))
	if len(worn[0].Inside(shell, .0004)) == 0 {
		test.Error("a point pushed 50 mm in is not found inside")
	}
}

// hollows is how many places in a form's lap, and how many over its waist,
// are nearer the skin once its hollows are bridged there, and how many are
// farther, or fill the way between its legs.
func hollows(test *testing.T, bridged bool) (lap, waist, wrong int) {
	test.Helper()
	const step = .006
	body, err := form.New("round", form.Standing)
	if err != nil {
		test.Fatal(err)
	}
	before := drape.Shod(body)
	box := *body.Lap()
	if bridged {
		body.Bridged = &box
	}
	after := drape.Shod(body)
	size := box.Max.Sub(box.Min)
	for x := 0.0; x < size.X; x += step {
		for y := 0.0; y < size.Y; y += step {
			for z := 0.0; z < size.Z; z += step {
				at := box.Min.Add(maths.V(x, y, z))
				was, _ := before.At(at)
				now, _ := after.At(at)
				up, _ := before.At(at.Add(maths.V(0, 2*size.Y, 0)))
				high, _ := after.At(at.Add(maths.V(0, 2*size.Y, 0)))
				if now < was-.001 && was > 0 {
					lap++
				}
				legs := math.Abs(at.X) < step && y < size.Y/4
				if now > was+1e-9 || legs && was > step && now <= 0 {
					wrong++
				}
				if up != high {
					waist++
				}
			}
		}
	}
	return lap, waist, wrong
}

// TestClothGoesStraightOverAHollow
//
//	tests: Shod, Body.Lap
//	behaviour: the crease of a form's lap is bridged, and the way between its legs is not
//	added: 2026-12-24
func TestClothGoesStraightOverAHollow(test *testing.T) {
	lap, waist, wrong := hollows(test, true)
	if lap == 0 || waist > 0 || wrong > 0 {
		test.Errorf("%d places are bridged, %d changed over the waist, and %d are farther or between the legs", lap, waist, wrong)
	}
}

// TestAHollowNobodyBridgesIsLeft
//
//	tests: Shod
//	behaviour: with no box to bridge, no place is changed
//	anti-test of: TestClothGoesStraightOverAHollow
//	added: 2026-12-24
func TestAHollowNobodyBridgesIsLeft(test *testing.T) {
	if lap, waist, wrong := hollows(test, false); lap+waist+wrong > 0 {
		test.Errorf("%d places are changed where nothing was asked", lap+waist+wrong)
	}
}

// lifting is a form in a tee with its arms clear of its sides, ready to
// move, and its skin with one arm a fifth of the way up.
func lifting(test *testing.T) (*drape.Motion, *drape.Shell, []maths.Vec) {
	test.Helper()
	const fifth = .2
	body, err := form.New("middling", form.ArmRaised)
	if err != nil {
		test.Fatal(err)
	}
	between := body.Between
	first, up := between(0), between(fifth)
	body.Posed, body.Between = first, func(float64) []maths.Vec { return first }
	tee, err := garments.Named("tee")
	if err != nil {
		test.Fatal(err)
	}
	fine := drape.Fineness{Grain: .024, Grow: 40, Fall: []int{40, 4}} // a size short of a film's
	cuts, err := drape.Cuts(body, []*pattern.Garment{tee}, fine)
	if err != nil {
		test.Fatal(err)
	}
	motion, err := drape.Moving(body, cuts, fine)
	if err != nil {
		test.Fatal(err)
	}
	return motion, drape.NewShell(up, body.Faces), up
}

// TestClothesGoOnWithTheWearer
//
//	tests: Moving, Motion.Next
//	behaviour: as an arm goes up over one frame the tee goes with it, and no skin is through
//	added: 2026-12-24
func TestClothesGoOnWithTheWearer(test *testing.T) {
	motion, shell, up := lifting(test)
	sheets, err := motion.Next(up)
	if err != nil {
		test.Fatal(err)
	}
	if through := sheets[0].Inside(shell, .0004); len(through) > 0 {
		test.Errorf("skin is through the tee at %d places, first at %.3v", len(through), through[0])
	}
}

// TestClothesLeftBehindAreFoundOut
//
//	tests: Motion.Next, Sheet.Inside
//	behaviour: the same tee, taken on with the arm down, is found through the arm that went up
//	anti-test of: TestClothesGoOnWithTheWearer
//	added: 2026-12-24
func TestClothesLeftBehindAreFoundOut(test *testing.T) {
	motion, shell, up := lifting(test)
	if _, err := motion.Next(up[1:]); err == nil {
		test.Error("a skin with a point missing is taken")
	}
	body, err := form.New("middling", form.ArmRaised)
	if err != nil {
		test.Fatal(err)
	}
	sheets, err := motion.Next(body.Between(0))
	if err != nil {
		test.Fatal(err)
	}
	if len(sheets[0].Inside(shell, .0004)) == 0 {
		test.Error("a sleeve left where the arm was is not found out")
	}
}

// offNeck is what is wrong with how a scarf hangs, or nothing: it must be
// round the back of the neck, over the shoulders, with both ends in front.
func offNeck(body *measure.Body, scarf *drape.Sheet) string {
	nape := body.TopAt(body.Bones[measure.Side(measure.Left, measure.UpperArm)].From.X)
	axis, behind := body.Bones[measure.Trunk].To, false
	low := map[bool]maths.Vec{true: axis, false: axis} // each side's lowest place
	for _, at := range scarf.Points {
		behind = behind || at.Y > nape && at.Z < axis.Z
		if left := at.X > axis.X; at.Y < low[left].Y {
			low[left] = at
		}
	}
	switch {
	case !behind:
		return "none of it is behind the neck"
	case low[true].Z < axis.Z || low[false].Z < axis.Z:
		return "an end hangs behind"
	case low[true].Y > axis.Y-.3 || low[false].Y > axis.Y-.3:
		return "an end does not hang down"
	}
	return ""
}

// TestAScarfStaysRoundTheNeck
//
//	tests: Dress
//	behaviour: over a tee a scarf stays behind the neck, both ends in front, and is through nothing
//	added: 2026-12-24
func TestAScarfStaysRoundTheNeck(test *testing.T) {
	body, worn := dressed(test, form.Standing, drape.Quick, "", "tee", "scarf")
	if said := offNeck(body, worn[1]); said != "" {
		test.Error(said)
	}
	if through := drape.Crossings(worn[0], worn[1]); len(through) > 0 {
		test.Errorf("the tee is through it at %d places, first at %.3v", len(through), through[0])
	}
}

// TestAScarfThatSlidOffIsFound
//
//	tests: Sheet.Points
//	behaviour: the same scarf let down by 300 mm, or turned about to hang behind, is told of
//	anti-test of: TestAScarfStaysRoundTheNeck
//	added: 2026-12-24
func TestAScarfThatSlidOffIsFound(test *testing.T) {
	body, worn := dressed(test, form.Standing, little, "", "scarf")
	axis := body.Bones[measure.Trunk].To
	scarf := worn[0]
	for i, at := range scarf.Points {
		scarf.Points[i] = at.Sub(maths.V(0, .3, 0))
	}
	if said := offNeck(body, scarf); said == "" {
		test.Error("a scarf round the ribs is let be")
	}
	for i, at := range scarf.Points {
		scarf.Points[i] = maths.V(at.X, at.Y+.3, 2*axis.Z-at.Z)
	}
	if said := offNeck(body, scarf); said == "" {
		test.Error("a scarf on back to front is let be")
	}
}

// loose is the share of a tee that is pulled past what its cloth gives.
func loose(sheet *drape.Sheet) float64 {
	over, whole := 0.0, 0.0
	for _, one := range sheet.Strains() {
		whole += one.Area
		if max(one.Along[0]-one.Give[0], one.Along[1]-one.Give[1]) > .015 {
			over += one.Area
		}
	}
	return over / whole
}

// TestCanvasIsNotRubber
//
//	tests: Dress, Sheet.Strains
//	behaviour: hanging overalls are pulled past canvas's fiftieth over less than a fiftieth of them
//	added: 2026-12-23
func TestCanvasIsNotRubber(test *testing.T) {
	_, worn := dressed(test, form.Standing, drape.Quick, "", "work-overalls")
	if share := loose(worn[0]); share > .02 {
		test.Errorf("%.1f%% of the canvas is pulled past what it gives", 100*share)
	}
}

// TestCanvasStretchedLikeRubberIsFound
//
//	tests: Sheet.Strains
//	behaviour: the same overalls pulled out sideways by a tenth are found to be stretched
//	anti-test of: TestCanvasIsNotRubber
//	added: 2026-12-23
func TestCanvasStretchedLikeRubberIsFound(test *testing.T) {
	_, worn := dressed(test, form.Standing, little, "", "work-overalls")
	for i, at := range worn[0].Points {
		worn[0].Points[i] = maths.V(1.1*at.X, 1.1*at.Y, 1.1*at.Z)
	}
	if share := loose(worn[0]); share < .5 {
		test.Errorf("only %.1f%% of the canvas is found stretched", 100*share)
	}
}
