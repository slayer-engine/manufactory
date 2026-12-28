// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// reachNear is the widest radius from z among a skin's corners whose
// station, as a share of the length, lies between low and high.
func reachNear(skin surface, length, low, high float64) float64 {
	most := 0.0
	for _, one := range skin {
		for _, p := range one {
			if p.Z >= low*length && p.Z <= high*length {
				most = max(most, math.Hypot(p.X, p.Y))
			}
		}
	}
	return most
}

// TestAVoluteIsAClosedSnailThatEndsAtItsMouth builds a volute and finds it
// closed, holding volume, its passage growing from tongue to throat, its
// duct ending at the mouth asked for, either side, facing either way.
//
//	tests: newVolute, voluteShape.toward, voluteShape.skin
//	behaviour: a volute aimed to either side is closed, ends its mouth rim at the place and widens from its tongue
//	ft:id=manufacture.turbo.a_volute_is_a_closed_snail_that_ends_at_its_mouth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAVoluteIsAClosedSnailThatEndsAtItsMouth(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		mouth := maths.V(side*1.33, .14, .16)
		shape := newVolute(1.28, .7, .98).toward(mouth, .3)
		skin := shape.skin(cut{})
		if !closedSkin(skin) || geometry.Volume(skin) <= 0 {
			t.Fatalf("side %v: the volute is open or inside out", side)
		}
		nearest := math.Inf(1)
		for _, one := range skin {
			for _, p := range one {
				nearest = min(nearest, p.Sub(mouth).Len())
			}
		}
		// the open mouth's rim stands a bead's length past the place
		if math.Abs(nearest-.3*math.Hypot(mouthBore, beadLong)) > 1e-9 {
			t.Fatalf("side %v: the mouth is %v from its place", side,
				nearest)
		}
		end := shape.leaving()
		rings := shape.scroll(end)
		tongue, throat := rings[0], rings[len(rings)-1]
		small := tongue[0].Sub(tongue[voluteSides/2]).Len()
		large := throat[0].Sub(throat[voluteSides/2]).Len()
		if math.Abs(small/large-tongueShare) > 1e-9 {
			t.Fatalf("side %v: passage %v to %v", side, small, large)
		}
	}
}

// TestAPlainVoluteStaysInsideItsReach keeps a recipe's volute, whose duct
// is straight, inside the box its radius and length say it fills.
//
//	tests: newVolute, voluteShape.skin
//	behaviour: a volute with no mouth has no corner beyond its radius sideways or half its length along the axis
//	ft:id=manufacture.turbo.a_plain_volute_stays_inside_its_reach
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPlainVoluteStaysInsideItsReach(t *testing.T) {
	const radius, length, slack = .062, .036, 1e-9
	for _, one := range newVolute(radius, .024, length).skin(cut{}) {
		for _, p := range one {
			if math.Abs(p.X) > radius+slack ||
				math.Abs(p.Y) > radius+slack ||
				math.Abs(p.Z) > length/2+slack {
				t.Fatalf("corner %v outside %v by %v", p, radius, length)
			}
		}
	}
}

// TestACompressorAndATurbineWheelDiffer holds each wheel closed and inside
// its size, the compressor's narrow eye forward and the turbine's aft, so
// neither can stand in for the other.
//
//	tests: newCompressorWheel, newTurbineWheel, bladedWheel.skin
//	behaviour: both wheels are closed; the compressor is narrow at its front and the turbine narrow at its back
//	ft:id=manufacture.turbo_wheel.a_compressor_and_a_turbine_wheel_differ
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestACompressorAndATurbineWheelDiffer(t *testing.T) {
	cold := newCompressorWheel(1, 1).skin(cut{})
	hot := newTurbineWheel(1, 1).skin(cut{})
	for name, skin := range map[string]surface{"cold": cold, "hot": hot} {
		if !closedSkin(skin) || geometry.Volume(skin) <= 0 {
			t.Fatalf("%s wheel is open or inside out", name)
		}
		if reach := reachNear(skin, 1, -.5, .5); reach > 1.04 ||
			reach < .99 {
			t.Fatalf("%s wheel reaches %v of 1", name, reach)
		}
	}
	eye, back := reachNear(cold, 1, -.5, -.3), reachNear(cold, 1, .2, .5)
	if eye > .75 || back < .99 {
		t.Fatalf("compressor eye %v, back %v", eye, back)
	}
	exducer, wide := reachNear(hot, 1, .3, .5), reachNear(hot, 1, -.5, -.2)
	if exducer > .75 || wide < .99 {
		t.Fatalf("turbine exducer %v, inlet %v", exducer, wide)
	}
}

// TestEverySnailAndWheelIsOnePiece counts the connected pieces of each
// shape as the Webb census does, which wants one to a part.
//
//	tests: newVolute, newCompressorWheel, newTurbineWheel
//	behaviour: a plain volute, a ported volute and both turbo wheels are each one connected piece
//	ft:id=manufacture.turbo.every_snail_and_wheel_is_one_piece
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEverySnailAndWheelIsOnePiece(t *testing.T) {
	for name, skin := range map[string]surface{
		"plain volute": newVolute(.062, .024, .036).skin(cut{}),
		"port volute": newVolute(.08, .044, .06).
			toward(maths.V(-.085, .009, .01), .019).skin(cut{}),
		"compressor": newCompressorWheel(.036, .032).skin(cut{}),
		"turbine":    newTurbineWheel(.033, .028).skin(cut{}),
	} {
		got := piecesIn(func(yield func(a, b, c maths.Vec)) {
			for _, one := range skin {
				yield(one[0], one[1], one[2])
			}
		})
		if got != 1 {
			t.Errorf("%s is %d pieces", name, got)
		}
	}
}

// TestALobedRotorHasThreeTwistedLobes holds a Roots rotor closed, its tips
// at its radius, turned by its twist from one end to the other.
//
//	tests: lobedRotor.skin
//	behaviour: a lobed rotor is closed, and its full-radius points at every slice lie on three twisted lines
//	ft:id=manufacture.turbo_wheel.a_lobed_rotor_has_three_twisted_lobes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestALobedRotorHasThreeTwistedLobes(t *testing.T) {
	skin := lobedRotor{radius: 1, length: 4, twist: 1}.skin(cut{})
	if !closedSkin(skin) || geometry.Volume(skin) <= 0 {
		t.Fatal("the rotor is open or inside out")
	}
	tips := map[float64]int{}
	for _, one := range skin {
		for _, p := range one {
			angle := math.Atan2(p.Y, p.X)
			turned := math.Cos(rotorLobes * (angle - (p.Z/4 + .5)))
			if math.Hypot(p.X, p.Y) > 1-1e-9 {
				if turned < 1-1e-9 {
					t.Fatalf("a tip at %v is off the twist", p)
				}
				tips[p.Z]++
			}
		}
	}
	if len(tips) != rotorSlices+1 {
		t.Fatalf("tips at %d stations", len(tips))
	}
}

// TestBoostSolidsRefuseWhatTheyCannotBe gives each new solid sizes it
// cannot have and finds it refused in words that say what it takes.
//
//	tests: mechanismSolid.validate
//	behaviour: impossible volutes, turbo wheels and a 200-degree lobe twist are refused, each with its reason
//	ft:id=manufacture.gadget_mechanism_turbo.boost_solids_refuse_what_they_cannot_be
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestBoostSolidsRefuseWhatTheyCannotBe(t *testing.T) {
	for want, solid := range map[string]mechanismSolid{
		"under half": {Kind: solidVolute, Radius: 1, Bore: .6, Length: 1},
		"inlet":      {Kind: solidVolute, Radius: 1, Length: 1},
		"(its tip)": {Kind: solidCompressorWheel, Radius: 1, Bore: .2,
			Length: 1},
		"eye faces": {Kind: solidTurbineWheel, Radius: 1},
		"twist": {Kind: solidLobedRotor, Radius: 1, Length: 1,
			SweepDeg: 200},
	} {
		solid.Finish = "steel"
		err := solid.validate()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s %v: refusal %v, want %q", solid.Kind, solid, err,
				want)
		}
	}
}

// TestNoBoostedKindShowsFlatsOnItsWheelsOrSnails builds every kind that
// carries a turbocharger or blower and finds no faceted note on one.
//
//	tests: AssessKind, KindNamed
//	behaviour: seven boosted engines show no faceting on their turbo or supercharger wheels, snails or lobes
//	ft:id=manufacture.turbo.no_boosted_kind_shows_flats_on_its_wheels_or_snails
//	ft:role=correctness
//	ft:inputs=catalogue
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestNoBoostedKindShowsFlatsOnItsWheelsOrSnails(t *testing.T) {
	t.Parallel()
	ours := []string{"cold-cover", "turbine-cover", "compressor-impeller",
		"radial-inflow", "/wheel", "/lobes", "centrifugal-supercharger"}
	for _, name := range []string{"wide-v12-turbocharger",
		"wide-v12-supercharger", "toyota-2jz-gte", "paccar-mx13-display",
		"merlin-v12-power-unit", "nhra-top-fuel-500", "garrett-t76",
	} {
		whole := strings.HasPrefix(name, "wide-v12")
		row, err := KindNamed(name)
		if err != nil {
			t.Fatal(err)
		}
		report, err := AssessKind(context.Background(), row)
		if err != nil {
			t.Fatal(err)
		}
		for _, found := range report.Findings() {
			if string(found.Code) != "part-faceted" {
				continue
			}
			mine := whole
			for _, word := range ours {
				mine = mine || strings.Contains(found.PartPath, word)
			}
			if mine {
				t.Errorf("%s: %s", name, found.Message)
			}
		}
	}
}
