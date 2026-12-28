// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package lantern_test

import (
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/bdo/lantern"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// the beam offset the angle tests give, in degrees, and the radians Go
// makes of it written as a constant: what the beams must be built at
const (
	offsetDegrees = 15
	offsetRadians = offsetDegrees * maths.Degree
	once          = 1
	twice         = 2
)

// the values the parameter tests give a lantern in place of its own: a
// ring distance, a lining gap, a beam start, and a metal colour
const (
	farShell   = 8.5
	deepGap    = 0.05
	farBeyond  = 1.5
	redMetal   = 0.9
	darkMetal  = 0.1
	metalSheen = 0.3
	metalIndex = 3
)

// the plain lantern's channels: nine, and four for all the shells and
// each of its three
const plainChannelCount = 9 + 4*(1+3)

// The default is a lantern that makes: it is accepted as it is, and its
// zeros become the lantern's own.
//
//	tests: New, Default
//	behaviour: the default lantern has shell 6, lining gap 0.02, beyond 1.02 and its set metal and glass gloss
//	ft:id=bdo.lantern.design.default_makes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestDefaultMakes(t *testing.T) {
	made, err := lantern.New(lantern.Default())
	if err != nil {
		t.Fatal(err)
	}
	if made.Shell != 6 || made.LiningGap != 0.02 || made.Beyond != 1.02 ||
		made.Materials.Metal.Gloss != 0.55 || made.Materials.MetalIndex != 6 ||
		made.Materials.Glass.Gloss != 1 {
		t.Errorf("the default's own values are %+v", made.Beamed)
	}
}

// The default is a copy of its own: changing one changes no other, nor
// the channels of the lantern made from it.
//
//	tests: Default, New
//	behaviour: changing one default lantern design, or a lantern made from it, leaves the other designs alone
//	ft:id=bdo.lantern.design.default_is_a_copy
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestDefaultIsACopy(t *testing.T) {
	changed := lantern.Default()
	changed.Orbits = twice
	changed.Channels[0].Name = "changed"
	if lantern.Default().Orbits == twice ||
		lantern.Default().Channels[0].Name == "changed" {
		t.Error("changing one default changed another")
	}
	again := lantern.Default()
	made, err := lantern.New(again)
	if err != nil {
		t.Fatal(err)
	}
	made.Channels[0].Name = "changed"
	if again.Channels[0].Name == "changed" {
		t.Error("changing a made lantern changed the design it was made from")
	}
}

// anti-tests: a design that would not draw is refused by what is wrong
// with it, and nothing is made.
//
//	tests: New
//	behaviour: a zero radius, wear of 1.5, a missing channel and other bad values are each refused by name
//	ft:id=bdo.lantern.design.new_refuses_what_would_not_draw
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestNewRefusesWhatWouldNotDraw(t *testing.T) {
	for _, wrong := range []struct {
		says   string
		change func(*lantern.Design)
	}{
		{"radius", func(d *lantern.Design) { d.Radius = 0 }},
		{"orbits", func(d *lantern.Design) { d.Orbits = 0 }},
		{"panels", func(d *lantern.Design) { d.Panels = -once }},
		{"wear", func(d *lantern.Design) { d.Wear = 1.5 }},
		{"axis", func(d *lantern.Design) { d.Axis = maths.Vec{} }},
		{"shell", func(d *lantern.Design) { d.Shell = -once }},
		{"needs the channel", func(d *lantern.Design) { d.Channels = nil }},
		{"needs the channel", func(d *lantern.Design) {
			d.Channels = d.Channels[1:]
		}},
		{"declared twice", func(d *lantern.Design) {
			d.Channels = append(d.Channels, d.Channels[0])
		}},
		{"neither a number", func(d *lantern.Design) {
			d.Channels[0].Rest = "kelvins"
		}},
		{"outside", func(d *lantern.Design) { d.Channels[0].Rest = "99" }},
	} {
		design := lantern.Default()
		wrong.change(&design)
		made, err := lantern.New(design)
		if err == nil || !strings.Contains(err.Error(), wrong.says) ||
			made.Orbits != 0 {
			t.Errorf("%s: made %+v, error %v", wrong.says, made.Beamed, err)
		}
	}
}

// The values New is given reach the lantern that draws: the ring
// distance, the lining gap, where the beams begin, and the paints.
//
//	tests: Default, New, Beamed.Lantern
//	behaviour: a design's shell, gap, reach and materials reach the lantern, and with no glass the skin is metal
//	ft:id=bdo.lantern.design.the_values_reach_the_lantern
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestTheValuesReachTheLantern(t *testing.T) {
	design := lantern.Default()
	design.Shell, design.LiningGap, design.Beyond = farShell, deepGap,
		farBeyond
	design.Materials = lantern.Materials{Metal: lantern.Paint{
		Colour: maths.RGB(redMetal, darkMetal, darkMetal),
		Gloss:  metalSheen}, MetalIndex: metalIndex,
		Glass: lantern.Paint{Colour: maths.RGB(darkMetal, redMetal, redMetal),
			Gloss: metalSheen}}
	made, err := lantern.New(design)
	if err != nil {
		t.Fatal(err)
	}
	drawn, err := made.Lantern(new(time.Duration))
	if err != nil {
		t.Fatal(err)
	}
	if drawn.Shell != farShell || drawn.LiningGap != deepGap ||
		drawn.Beyond != farBeyond ||
		drawn.Skin.Colour != design.Materials.Glass.Colour ||
		drawn.Skin.Index != design.Glass {
		t.Errorf("the lantern drawn is %+v with skin %+v", drawn, drawn.Skin)
	}
	made.Glass = 0
	bare, err := made.Lantern(new(time.Duration))
	if err != nil || bare.Skin.Colour != design.Materials.Metal.Colour ||
		bare.Skin.Index != metalIndex || bare.Lining != nil {
		t.Errorf("with no glass the skin is %+v, %v", bare.Skin, err)
	}
}

// anti-test of TestTheValuesReachTheLantern: with every zero left, the
// lantern drawn keeps its own, and its first ring is where it has been.
//
//	tests: New, Default, Beamed.Lantern
//	behaviour: the default lantern is drawn with shell 6, lining gap 0.02 and beyond 1.02
//	ft:id=bdo.lantern.design.zero_values_leave_the_lanterns_own
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestZeroValuesLeaveTheLanternsOwn(t *testing.T) {
	made, err := lantern.New(lantern.Default())
	if err != nil {
		t.Fatal(err)
	}
	drawn, err := made.Lantern(new(time.Duration))
	if err != nil {
		t.Fatal(err)
	}
	if drawn.Shell != 6 || drawn.LiningGap != 0.02 || drawn.Beyond != 1.02 {
		t.Errorf("the lantern's own values are %+v", drawn)
	}
}

// The beams are built at the radians Go makes of their degrees as a
// constant: 15 degrees multiplied at run time lands a bit away, and the
// picture would move.
//
//	tests: Default, Beamed.Lantern
//	behaviour: a beam offset given in degrees reaches the drawn lantern as the matching radians
//	ft:id=bdo.lantern.design.the_beams_are_at_the_constants_radians
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-14
func TestTheBeamsAreAtTheConstantsRadians(t *testing.T) {
	design := lantern.Default()
	design.Beams.Offset = offsetDegrees
	drawn, err := design.Lantern(new(time.Duration))
	if err != nil {
		t.Fatal(err)
	}
	if drawn.Beams.Offset != offsetRadians {
		t.Errorf("the offset is %v radians, want %v", drawn.Beams.Offset,
			float64(offsetRadians))
	}
}

// anti-test: a beamed lantern with no clock is refused: its beams could
// not be told the time, and nothing is placed.
//
//	tests: Beamed.Place, Default
//	behaviour: placing the default lantern with no clock is refused and adds nothing to the world
//	ft:id=bdo.lantern.design.no_clock_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestNoClockIsRefused(t *testing.T) {
	world := thing.NewWorld()
	if _, err := lantern.Default().Place(world, nil); err == nil ||
		len(world.Things) != 0 {
		t.Errorf("a lantern with no clock: %v, %d things", err,
			len(world.Things))
	}
}

// The default lantern is placed and played: its star, two sheets to a
// ring, its light and its beams, and its channels at rest.
//
//	tests: Design.Play, Default, Played.Channels, Played.Hold
//	behaviour: the played default has a thing plus two per orbit, 2 lamps, and channels that can be held
//	ft:id=bdo.lantern.design.the_default_is_placed_and_played
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestTheDefaultIsPlacedAndPlayed(t *testing.T) {
	world := thing.NewWorld()
	played, err := lantern.Default().Play(world, new(time.Duration))
	if err != nil {
		t.Fatal(err)
	}
	if len(world.Things) != once+2*lantern.Default().Orbits ||
		len(world.Lamps) != 2 ||
		len(played.Channels()) != plainChannelCount {
		t.Errorf("%d things, %d lamps, %d channels", len(world.Things),
			len(world.Lamps), len(played.Channels()))
	}
	if err := played.Hold(map[string]float64{"star-brightness": twice}); err != nil {
		t.Error(err)
	}
}

// anti-test: a design that would not make is not played, and the world
// is left as it was.
//
//	tests: Default, Design.Play
//	behaviour: a design with no channels is refused by Play and adds nothing to the world
//	ft:id=bdo.lantern.design.a_wrong_design_is_not_played
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestAWrongDesignIsNotPlayed(t *testing.T) {
	world := thing.NewWorld()
	design := lantern.Default()
	design.Channels = nil
	if _, err := design.Play(world, new(time.Duration)); err == nil ||
		len(world.Things) != 0 {
		t.Errorf("played %d things, %v", len(world.Things), err)
	}
}
