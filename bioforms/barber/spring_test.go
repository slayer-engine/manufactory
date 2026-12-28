// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package barber

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// rising is a trail straight up, so many metres of it.
func rising(long float64) trail {
	const steps = 20
	var made trail
	for i := range steps + 1 {
		gone := long * float64(i) / steps
		made.at = append(made.at, maths.V(0, gone, 0))
		made.gone = append(made.gone, gone)
	}
	return made
}

// winding is how many times some places go round an upright line, to the left as
// seen from over it.
func winding(places []maths.Vec) float64 {
	all := 0.0
	for i := 1; i < len(places); i++ {
		from, to := places[i-1], places[i]
		all += math.Atan2(from.Z*to.X-from.X*to.Z, from.X*to.X+from.Z*to.Z)
	}
	return all / (2 * math.Pi)
}

// woundAlong is where one hair of an upright spring goes past its first turn.
func woundAlong(made *spring) []maths.Vec {
	const count = 200
	one := way{root: &root{seed: 7}}
	one.site.Normal = maths.YAxis
	whole := made.axis.long()
	var places []maths.Vec
	for i := range count {
		along := made.long + (whole-made.long)*float64(i)/(count-1)
		places = append(places, made.place(&one, along, along/whole))
	}
	return places
}

// TestALockWindsLikeASpring
//
//	tests: spring.place, trail.squared
//	behaviour: past its first turn a hair goes round the lock's axis once for
//	  every turn's length, as far off as the lock is wide, and a lock of the
//	  other hand goes the other way
//	ft:id=bioforms.barber.a_lock_winds_like_a_spring
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALockWindsLikeASpring(t *testing.T) {
	const wide, turn, long = .006, .015, .09
	made := &spring{axis: rising(long), wide: wide, long: turn, hand: 1}
	made.beside = made.axis.squared()
	places := woundAlong(made)
	turns := math.Abs(winding(places))
	if want := long/turn - 1; turns < .8*want || turns > want {
		t.Errorf("it makes %.1f turns, and %.1f fit", turns, want)
	}
	for _, place := range places {
		if off := math.Hypot(place.X, place.Z); off < .5*wide || off > 2*wide {
			t.Fatalf("it is %.1f mm off its axis", off/mm)
		}
	}
	other := *made
	other.hand = -1
	if winding(places)*winding(woundAlong(&other)) >= 0 {
		t.Error("a lock of the other hand winds the same way")
	}
}

// cutAcross is where the hairs of one lock are when it is cut across after so
// many turns, off to one side and up, in millimetres.
func cutAcross(made *spring, turns float64) [][2]float64 {
	const count = 400
	along := turns * made.long
	centre, ahead, beside := made.at(along)
	angle := made.phase + 2*math.Pi*turns
	sine, cosine := math.Sincos(angle)
	out := beside.Scale(cosine).Add(ahead.Cross(beside).Scale(made.hand * sine))
	var all [][2]float64
	for number := range uint64(count) {
		one := way{root: &root{seed: 7919 * (number + 1)}}
		one.site.Normal = maths.YAxis
		// at nought of its own length a lock is neither open nor slow
		off := made.place(&one, along, 0).Sub(centre)
		all = append(all, [2]float64{off.Dot(out) / mm, off.Dot(ahead) / mm})
	}
	return all
}

// flat is how flat a cloud of places is: its narrowest way across to its widest,
// one where it is round and nought where it is a ribbon.
func flat(all [][2]float64) float64 {
	var middle [2]float64
	for _, at := range all {
		middle[0] += at[0] / float64(len(all))
		middle[1] += at[1] / float64(len(all))
	}
	var xx, xy, yy float64
	for _, at := range all {
		x, y := at[0]-middle[0], at[1]-middle[1]
		xx, xy, yy = xx+x*x, xy+x*y, yy+y*y
	}
	half, off := (xx+yy)/2, math.Hypot((xx-yy)/2, xy)
	return math.Sqrt((half - off) / (half + off))
}

// springLike is an upright lock of a texture, off a centimetre of skin and long
// enough for four turns.
func springLike(wide, turn float64) *spring {
	const patch = .010 // metres
	made := &spring{axis: rising(4 * turn), wide: wide, long: turn, hand: 1}
	made.beside = made.axis.squared()
	made.fills(patch)
	return made
}

// TestALockHasABody
//
//	tests: way.within, spring.place, spring.fills
//	behaviour: cut across, a lock of either texture that curls is round or
//	  nearly and some millimetres thick, with a few hairs beside it; and one that
//	  winds wider off the same skin is not much thicker for it
//	ft:id=bioforms.barber.a_lock_has_a_body
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALockHasABody(t *testing.T) {
	for name, made := range map[string]*spring{"curly": springLike(.0054, .015),
		"loose-curls": springLike(.009, .034)} {
		all := cutAcross(made, 2)
		if round := flat(all); round < .5 {
			t.Errorf("a lock of %s is a ribbon: %.2f", name, round)
		}
		far, beside := 0.0, 0
		for _, at := range all {
			off := math.Abs(at[0] - made.wide/mm)
			far = max(far, off)
			if off > 1.05*made.thick/mm {
				beside++
			}
		}
		if far < 1.5 || far > 5 {
			t.Errorf("a lock of %s reaches %.1f mm to a side", name, far)
		}
		if beside == 0 || beside > len(all)/8 {
			t.Errorf("a lock of %s has %d of %d hairs beside it", name, beside, len(all))
		}
	}
}

// TestARibbonIsFound
//
//	tests: flat
//	behaviour: hairs that lie side by side in a band half a turn wide, as locks
//	  were made before, are found flat
//	anti-test of: TestALockHasABody
//	ft:id=bioforms.barber.a_ribbon_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestARibbonIsFound(t *testing.T) {
	const band, thick, count = 7.5, 1.5, 20 // millimetres, and hairs each way
	var all [][2]float64
	for i := range count * count {
		all = append(all, [2]float64{thick * float64(i%count) / count,
			band * float64(i/count) / count})
	}
	if round := flat(all); round > .3 {
		t.Errorf("the ribbon is as round as %.2f", round)
	}
}

// TestHairsOfALockCross
//
//	tests: way.within
//	behaviour: two turns farther on, a good part of the hairs that lay on one side
//	  of the lock's middle lie on the other, and not half, which would be no lock
//	  of hair but noise
//	ft:id=bioforms.barber.hairs_of_a_lock_cross
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestHairsOfALockCross(t *testing.T) {
	made := springLike(.0054, .015)
	first, then := cutAcross(made, 1), cutAcross(made, 3)
	crossed := 0
	for i, at := range first {
		if (at[1] > 0) != (then[i][1] > 0) {
			crossed++
		}
	}
	if share := float64(crossed) / float64(len(first)); share < .1 || share > .45 {
		t.Errorf("%.2f of the hairs cross", share)
	}
}

// field is hair that grows straight up off a patch of skin, each hair winding
// round its own axis, with the phase it is given by its number.
func field(phase func(number int) float64) []strandSeen {
	const side, apart, pieces, long, wide, turn = 24, .0014, 40, .1, .005, .015
	var all []strandSeen
	for number := range side * side {
		one := strandSeen{long: long, root: maths.V(apart*float64(number%side), 0,
			apart*float64(number/side))}
		for i := range pieces {
			up := long * float64(i+1) / pieces / stretch(wide, turn)
			sine, cosine := math.Sincos(2*math.Pi*up/turn + phase(number))
			one.places = append(one.places,
				one.root.Add(maths.V(wide*cosine, up, wide*sine)))
		}
		all = append(all, one)
	}
	return all
}

// TestHairsInStepGoTogether
//
//	tests: togetherOf, turnsOf
//	behaviour: hairs that wind side by side in one step are found to go together,
//	  and to go round as often as they do
//	ft:id=bioforms.barber.hairs_in_step_go_together
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestHairsInStepGoTogether(t *testing.T) {
	const turns = 2.3 // of a tenth of a metre of such hair, less its rise
	all := field(func(int) float64 { return 1 })
	if got := togetherOf(all); got < .95 {
		t.Errorf("hairs in step go together by %.2f", got)
	}
	if got := turnsOf(all); math.Abs(got-turns) > .6 {
		t.Errorf("they go round %.1f times", got)
	}
}

// TestACapOfNoiseIsFound
//
//	tests: togetherOf
//	behaviour: hairs that wind alike, but each in a step of its own, go together
//	  by next to nothing
//	anti-test of: TestHairsInStepGoTogether
//	ft:id=bioforms.barber.a_cap_of_noise_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestACapOfNoiseIsFound(t *testing.T) {
	const step = 2.4 // radians, which never comes round
	all := field(func(number int) float64 { return step * float64(number*number) })
	if got := togetherOf(all); got > .4 {
		t.Errorf("a cap of noise goes together by %.2f", got)
	}
}

// TestIronedCurlsAreGone
//
//	tests: style.winds
//	behaviour: only hair that grows in curls winds, and not when it has been
//	  ironed or blown out
//	anti-test of: TestALockWindsLikeASpring
//	ft:id=bioforms.barber.ironed_curls_are_gone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestIronedCurlsAreGone(t *testing.T) {
	for wear, want := range map[Wear]bool{
		{Cut: "curls"}:                      true,
		{Cut: "curls", Worn: "tousled"}:     true,
		{Cut: "curls", Worn: "sleek"}:       false,
		{Cut: "curls", Worn: "blown-out"}:   false,
		{Cut: "curls", Texture: "wavy"}:     false,
		{Cut: "stripper", Texture: "curly"}: true,
	} {
		made, err := wear.style()
		if err != nil {
			t.Fatal(err)
		}
		if made.winds() != want {
			t.Errorf("%+v winds: %t", wear, !want)
		}
	}
}

// TestEveryCutMayBeCurled
//
//	tests: chair.segments
//	behaviour: whatever the cut, curly hair has six pieces or more to a turn, so
//	  that it is round, and no more of them than a strand may have
//	ft:id=bioforms.barber.every_cut_may_be_curled
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestEveryCutMayBeCurled(t *testing.T) {
	const round, most = 6, 64
	all, err := AllWords()
	if err != nil {
		t.Fatal(err)
	}
	for i := range 2 * len(all.Cuts) {
		cut, texture := all.Cuts[i/2].Name, [...]string{"curly", "loose-curls"}[i%2]
		one := sitter()
		if one.style, err = (Wear{Cut: cut, Texture: texture,
			Worn: "air-dried"}).style(); err != nil {
			t.Fatal(err)
		}
		_, turn, axis := one.coil(one.longest())
		count := one.segments(one.longest())
		if count > most || float64(count) < round*axis/turn || !one.winds() {
			t.Errorf("%s, %s: %d pieces to %.1f turns", cut, texture, count, axis/turn)
		}
	}
}

// TestCurledHairHangsShorterThanItIs
//
//	tests: style.coil, stretch
//	behaviour: a curl of short hair is less than half as long as the hair, and
//	  longer hair is pulled out by its weight into longer turns
//	ft:id=bioforms.barber.curled_hair_hangs_shorter_than_it_is
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestCurledHairHangsShorterThanItIs(t *testing.T) {
	made, err := (Wear{Cut: "curls"}).style()
	if err != nil {
		t.Fatal(err)
	}
	const short, long = .10, .40 // metres
	_, turn, axis := made.coil(short)
	if axis > short/2 || axis < short/5 {
		t.Errorf("hair of %g m makes a curl of %.3f", short, axis)
	}
	if _, pulled, _ := made.coil(long); pulled < 1.2*turn {
		t.Errorf("a turn of long hair is %.1f mm, and of short %.1f",
			pulled/mm, turn/mm)
	}
}
