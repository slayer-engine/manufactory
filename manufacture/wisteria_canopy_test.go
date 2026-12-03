package manufacture

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/janearc/slayer/maths"
)

// arborCanopy is a canopy over a walk like a pergola's: 30 m long, 3.2 m
// between its sides, its top at 2.94 m, a trunk every 2.5 m a side,
// hanging from the pergola.
var arborCanopy = WisteriaCanopy{Length: 30, Width: 3.2, Height: 2.94,
	Trunks: 13, Hung: true}

// smallCanopy is a canopy small enough to make and digest quickly.
var smallCanopy = WisteriaCanopy{Length: 1.5, Width: .6, Height: 2}

// canopyOf is the canopy kind's maker for a span, or the test's end.
func canopyOf(t *testing.T, canopy WisteriaCanopy) wisteriaCanopy {
	t.Helper()
	row, err := Wisteria(canopy)
	if err != nil {
		t.Fatal(err)
	}
	return row.how.(wisteriaCanopy)
}

// widestGap is the widest stretch of a length no point stands in: before
// the first, between two, or after the last.
func widestGap(along []float64, length float64) float64 {
	sorted := slices.Sorted(slices.Values(along))
	widest, last := 0.0, 0.0
	for _, x := range sorted {
		widest = math.Max(widest, x-last)
		last = x
	}
	return math.Max(widest, length-last)
}

// alongOf is how far along the canopy each place stands.
func alongOf(places []maths.Subspace) []float64 {
	along := make([]float64, len(places))
	for i, place := range places {
		along[i] = place.Origin.X
	}
	return along
}

// racemePlaces and sprayPlaces are where a layout's racemes and sprays
// stand.
func racemePlaces(layout canopyLayout) []maths.Subspace {
	places := make([]maths.Subspace, len(layout.racemes))
	for i, one := range layout.racemes {
		places[i] = one.at
	}
	return places
}

// sprayPlaces is where a layout's leaf sprays stand.
func sprayPlaces(layout canopyLayout) []maths.Subspace {
	places := make([]maths.Subspace, len(layout.sprays))
	for i, one := range layout.sprays {
		places[i] = one.at
	}
	return places
}

// Over a 30 m walk the racemes and the leaves run from end to end, with
// no stretch of more than 30 cm along it that has none, and the racemes
// hang at least 150 to a metre of walk.
func TestWisteriaCanopyCoversItsSpanEndToEnd(t *testing.T) {
	const most, fewestPerMetre = .3, 150
	layout := canopyOf(t, arborCanopy).layout(Sow(7))
	for name, places := range map[string][]maths.Subspace{
		"racemes": racemePlaces(layout), "leaves": sprayPlaces(layout)} {
		gap := widestGap(alongOf(places), arborCanopy.Length)
		if gap > most {
			t.Errorf("the %s leave %.2f m of the walk bare", name, gap)
		}
	}
	perMetre := float64(len(layout.racemes)) / arborCanopy.Length
	if perMetre < fewestPerMetre {
		t.Errorf("%.0f racemes a metre, want at least %d", perMetre,
			fewestPerMetre)
	}
}

// Every raceme hangs inside the canopy's span and under its top, and its
// colour and shape are ones the canopy has.
func TestWisteriaRacemesHangUnderTheSpan(t *testing.T) {
	c := arborCanopy
	for _, one := range canopyOf(t, c).layout(Sow(7)).racemes {
		at := one.at.Origin
		if at.X < 0 || at.X > c.Length ||
			math.Abs(at.Z) > c.Width/2+wisteriaOverhang ||
			at.Y > c.Height || at.Y < c.Height-wisteriaHang-
			wisteriaHangStray {
			t.Fatalf("a raceme hangs at %v", at)
		}
		if one.colour >= len(wisteriaRecolour) ||
			one.shape >= wisteriaRacemeShapes {
			t.Fatalf("a raceme of colour %d and shape %d", one.colour,
				one.shape)
		}
	}
}

// A hung canopy brings no posts; one that is not hung brings a post at
// each trunk, and more wood for them.
func TestAHungWisteriaCanopyBringsNoPosts(t *testing.T) {
	hung, standing := smallCanopy, smallCanopy
	hung.Hung = true
	hungLayout := canopyOf(t, hung).layout(Sow(3))
	standingLayout := canopyOf(t, standing).layout(Sow(3))
	if len(hungLayout.posts) != 0 {
		t.Errorf("a hung canopy brings %d posts", len(hungLayout.posts))
	}
	if len(standingLayout.posts) != len(standingLayout.trunks) {
		t.Errorf("a standing canopy brings %d posts for %d trunks",
			len(standingLayout.posts), len(standingLayout.trunks))
	}
	woodOf := func(canopy WisteriaCanopy) int {
		var p floweringPlant
		row := canopyOf(t, canopy)
		row.wood(&p, row.layout(Sow(3)), Sow(3))
		return len(p.meshes[flowerWood])
	}
	if woodOf(hung) >= woodOf(standing) {
		t.Errorf("a hung canopy has %d faces of wood and a standing one %d",
			woodOf(hung), woodOf(standing))
	}
}

// The trunks stand at both ends of each side and as many between as the
// canopy asks, evenly.
func TestWisteriaTrunksStandAtTheEndsAndBetween(t *testing.T) {
	layout := canopyOf(t, arborCanopy).layout(Sow(7))
	if len(layout.trunks) != 2*arborCanopy.Trunks {
		t.Fatalf("%d trunks, want %d", len(layout.trunks),
			2*arborCanopy.Trunks)
	}
	along := make([]float64, len(layout.trunks))
	for i, foot := range layout.trunks {
		along[i] = foot.X
	}
	if slices.Min(along) != 0 || slices.Max(along) != arborCanopy.Length {
		t.Errorf("the trunks run from %g to %g", slices.Min(along),
			slices.Max(along))
	}
	step := arborCanopy.Length / float64(arborCanopy.Trunks-1)
	if gap := widestGap(along, arborCanopy.Length); gap > step+1e-9 {
		t.Errorf("trunks %g m apart, want %g", gap, step)
	}
}

// The same seed grows the same canopy, to the digest, and another seed
// another.
func TestWisteriaCanopyIsTheSameFromTheSameSeed(t *testing.T) {
	row, err := Wisteria(smallCanopy)
	if err != nil {
		t.Fatal(err)
	}
	digest := func(number uint64) string {
		made, err := Make(row, Sow(number))
		if err != nil {
			t.Fatal(err)
		}
		things, err := made.Things(maths.Local())
		if err != nil {
			t.Fatal(err)
		}
		return Digest(things, nil)
	}
	first, again := digest(5), digest(5)
	if first != again {
		t.Error("one seed grew two canopies")
	}
	if first == digest(6) {
		t.Error("two seeds grew one canopy")
	}
}

// The longest, widest canopy keeps its racemes and its leaves under their
// caps, spending most of each, and still covers its length.
func TestWisteriaCanopyIsCapped(t *testing.T) {
	const spent, most = .8, 1.0
	widest := WisteriaCanopy{Length: wisteriaMostLength,
		Width: wisteriaMostWidth, Height: 3, Trunks: wisteriaMostTrunks}
	layout := canopyOf(t, widest).layout(Sow(9))
	sprays := wisteriaMostSprays + wisteriaMostUnder
	for name, count := range map[string][2]int{
		"racemes": {len(layout.racemes), wisteriaMostRacemes},
		"sprays":  {len(layout.sprays), sprays},
	} {
		if count[0] > count[1] || float64(count[0]) < spent*float64(count[1]) {
			t.Errorf("%d %s under a cap of %d", count[0], name, count[1])
		}
	}
	gap := widestGap(alongOf(racemePlaces(layout)), widest.Length)
	if gap > most {
		t.Errorf("the capped racemes leave %.2f m bare", gap)
	}
}

// A canopy is refused a span outside its least and most, and a count of
// trunks fewer than its two ends.
func TestWisteriaRefusesASpanItCannotGrow(t *testing.T) {
	for name, canopy := range map[string]WisteriaCanopy{
		"no length":     {Width: 3, Height: 3},
		"too long":      {Length: 400, Width: 3, Height: 3},
		"too narrow":    {Length: 30, Width: .1, Height: 3},
		"too low":       {Length: 30, Width: 3, Height: 1},
		"too high":      {Length: 30, Width: 3, Height: 9},
		"one trunk":     {Length: 30, Width: 3, Height: 3, Trunks: 1},
		"a forest":      {Length: 30, Width: 3, Height: 3, Trunks: 65},
		"not a number":  {Length: math.NaN(), Width: 3, Height: 3},
		"negative wide": {Length: 30, Width: -3, Height: 3},
	} {
		if _, err := Wisteria(canopy); err == nil {
			t.Errorf("%s: the canopy was grown", name)
		}
	}
}

// Without a span the kind is still the one trained bay it always was, of
// its own faces and nothing shared.
func TestTheOneBayWisteriaStillGrows(t *testing.T) {
	row, err := KindNamed("japanese-wisteria")
	if err != nil {
		t.Fatal(err)
	}
	made, err := Make(row, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	if len(made.parts) == 0 || len(made.groups) != 0 {
		t.Errorf("the bay has %d parts and %d groups", len(made.parts),
			len(made.groups))
	}
}

// The jacaranda's crown is broad and high, an umbrella over its trunk:
// shared leaf sprays and upright panicles at every shoot's end, reaching
// four metres out and seven up, every one inside the kind's box.
func TestTheJacarandaHasACrownOfLeavesAndPanicles(t *testing.T) {
	const reach, high = 4.0, 7.0
	row, err := KindNamed("jacaranda")
	if err != nil {
		t.Fatal(err)
	}
	made, err := Make(row, Sow(23))
	if err != nil {
		t.Fatal(err)
	}
	shoots := jacarandaScaffolds * jacarandaBranches * jacarandaShoots
	box := floweringBoxes[jacaranda]
	for role, each := range map[slot]int{flowerLeaf: jacarandaSprays,
		flowerPetal: jacarandaPanicles, flowerStalk: jacarandaPanicles} {
		group := made.groups[role]
		if group == nil || group.MemberCount() != shoots*each {
			t.Fatalf("slot %d holds %v, want %d", role, group, shoots*each)
		}
		widest, highest := 0.0, 0.0
		for _, member := range group.Members() {
			at := member.Space.Origin
			widest = math.Max(widest, math.Hypot(at.X, at.Z))
			highest = math.Max(highest, at.Y)
			if at.X < box.Min.X || at.Y < box.Min.Y || at.Z < box.Min.Z ||
				at.X > box.Max.X || at.Y > box.Max.Y || at.Z > box.Max.Z {
				t.Fatalf("slot %d has a member at %v, outside %v", role, at,
					box)
			}
		}
		if widest < reach || highest < high {
			t.Errorf("slot %d reaches %.1f m out and %.1f m up", role,
				widest, highest)
		}
	}
}

// The jacaranda's and the wisteria's leaves are lit by the light alone:
// they give none of their own.
func TestFloweringLeavesGiveNoLightOfTheirOwn(t *testing.T) {
	for _, kind := range []floweringSpecimen{jacaranda, wisteria} {
		if glow := dressedFlowering(kind).dressed[flowerLeaf].Glow; glow !=
			(maths.Light{}) {
			t.Errorf("kind %d's leaves glow %v", kind, glow)
		}
	}
}

// An old trunk is two or three stems braided round its post, the arbor's
// trunks some of each, and the same seed braids the same stems; each stem
// wanders, as checkWandering says.
func TestWisteriaTrunksWanderAndBraid(t *testing.T) {
	layout := canopyOf(t, arborCanopy).layout(Sow(11))
	counts := map[int]int{}
	for i, foot := range layout.trunks {
		stems := trunkStems(foot, arborCanopy.Height, Sow(11), i)
		counts[len(stems)]++
		again := trunkStems(foot, arborCanopy.Height, Sow(11), i)
		if !reflect.DeepEqual(stems, again) {
			t.Fatalf("trunk %d: one seed braided two trunks", i)
		}
		for _, stem := range stems {
			checkWandering(t, foot, stem)
		}
	}
	if len(counts) != 2 || counts[wisteriaLeastStems] == 0 ||
		counts[wisteriaMostStems] == 0 {
		t.Errorf("trunks of each count of stems: %v", counts)
	}
}

// checkWandering fails a stem that does not wander: one that twines at
// one distance from its post's line, turns the same way at every step,
// or only ever thins as it climbs; or one that comes inside the post's
// clearance anywhere.
func checkWandering(t *testing.T, foot maths.Vec, stem []woodJoint) {
	t.Helper()
	var outs, turns []float64
	thickens := false
	for i, joint := range stem {
		off := joint.centre.Sub(foot)
		out := math.Hypot(off.X, off.Z)
		if out < wisteriaPostClear+joint.radius-1e-9 {
			t.Errorf("a stem comes %.3f m from its post's line, inside "+
				"its clearance", out-joint.radius)
		}
		outs = append(outs, out)
		if i == 0 {
			continue
		}
		before := stem[i-1].centre.Sub(foot)
		turns = append(turns, math.Remainder(math.Atan2(before.Z, before.X)-
			math.Atan2(off.Z, off.X), 2*math.Pi))
		thickens = thickens || joint.radius > stem[i-1].radius
	}
	if slices.Max(outs)-slices.Min(outs) < .03 {
		t.Errorf("a stem twines from %.3f to %.3f m out, all but even",
			slices.Min(outs), slices.Max(outs))
	}
	if slices.Max(turns) < 1.5*slices.Min(turns) {
		t.Errorf("a stem turns from %.3f to %.3f a step, all but even",
			slices.Min(turns), slices.Max(turns))
	}
	if !thickens {
		t.Error("a stem only ever thins as it climbs")
	}
}
