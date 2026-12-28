// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import "testing"

// footLength is the length of the walls the open-wall tests use, in metres.
// picked: any length will do.
const footLength = 10.0

// footStorey is the height of the open storey the tests ask for, in
// metres. picked: any height above nought will do.
const footStorey = 3.5

// TestAWallIsOpenOnlyIfItsOneClearStretchIsAllOfIt checks the three things
// a wall's clear stretches can be: all of it, a part of it, and none.
//
//	tests: FootFace.open
//	behaviour: a face is open only if a single clear stretch covers its whole length
//	ft:id=manufacture.towerfeet.a_wall_is_open_only_if_its_one_clear_stretch_is_all_of_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-22
func TestAWallIsOpenOnlyIfItsOneClearStretchIsAllOfIt(t *testing.T) {
	half := footLength / 2
	for name, test := range map[string]struct {
		clear [][2]float64
		open  bool
	}{
		"all of it":     {[][2]float64{{-half, half}}, true},
		"a part of it":  {[][2]float64{{-half, 0}}, false},
		"two parts":     {[][2]float64{{-half, -1}, {1, half}}, false},
		"none of it":    {nil, false},
		"short of one":  {[][2]float64{{-half + 1, half}}, false},
		"short of both": {[][2]float64{{-half, half - 1}}, false},
	} {
		face := FootFace{Length: footLength, Clear: test.clear}
		if got := face.open(); got != test.open {
			t.Errorf("%s: open %v, want %v", name, got, test.open)
		}
	}
}

// footedTower is a tower of the pins and a seed, or the test's end.
func footedTower(t *testing.T, pins Pins) *Tower {
	t.Helper()
	tower, err := NewTower(21, Irregularity{}, pins)
	if err != nil {
		t.Fatal(err)
	}
	return tower
}

// TestAPlainRectangleIsFootedAndATowerOnABaseIsNot checks that a single
// shaft of a plain rectangle in plan is lifted on an open storey of the
// height asked, and that one of two shafts, which stands on a base, is not.
//
//	tests: Tower.Footed, Tower.Foot
//	behaviour: a plain rectangular tower is lifted on its foot storey, and a two-shaft one is not
//	ft:id=manufacture.towerfeet.a_plain_rectangle_is_footed_and_a_tower_on_a_base_is_not
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-22
func TestAPlainRectangleIsFootedAndATowerOnABaseIsNot(t *testing.T) {
	off := false
	pins := Pins{Plan: "rectangle", Skin: "concrete", Storeys: 8, Width: 36,
		Taper: &off, Twist: &off, Setbacks: &off, Spire: &off}
	plain := footedTower(t, pins)
	lifted, err := plain.Footed(footStorey)
	if err != nil || !lifted || plain.Foot() != footStorey {
		t.Errorf("a plain rectangle: lifted %v, foot %v, error %v", lifted,
			plain.Foot(), err)
	}
	pins.Shafts = 2
	based := footedTower(t, pins)
	lifted, err = based.Footed(footStorey)
	if err != nil || lifted || based.Foot() != 0 {
		t.Errorf("a tower on a base: lifted %v, foot %v, error %v", lifted,
			based.Foot(), err)
	}
}

// TestNoStoreyOfNoHeightIsOpened checks that a height of nought opens
// nothing, whatever the plan.
//
//	tests: Tower.Footed, Tower.Foot
//	behaviour: a foot storey of height 0 lifts nothing and leaves the foot at 0
//	ft:id=manufacture.towerfeet.no_storey_of_no_height_is_opened
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-22
func TestNoStoreyOfNoHeightIsOpened(t *testing.T) {
	off := false
	tower := footedTower(t, Pins{Plan: "rectangle", Skin: "concrete",
		Storeys: 8, Width: 36, Taper: &off, Twist: &off, Setbacks: &off,
		Spire: &off})
	if lifted, err := tower.Footed(0); err != nil || lifted ||
		tower.Foot() != 0 {
		t.Errorf("a storey of no height: lifted %v, foot %v, error %v", lifted,
			tower.Foot(), err)
	}
}
