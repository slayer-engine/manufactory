// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// padNozzles are two nozzles of a metre across, four metres apart,
// facing down.
func padNozzles() []NozzleExit {
	down := maths.V(0, -1, 0)
	return []NozzleExit{
		{At: maths.V(-2, 10, 0), Aft: down, Radius: .5},
		{At: maths.V(2, 10, 0), Aft: down, Radius: .5},
	}
}

// gasAt is how thick the plume is at a place in the world.
func gasAt(volumes []thing.Volume, point maths.Vec) float64 {
	total := 0.0
	for _, volume := range volumes {
		total += volume.Medium.Density(volume.Motion.At(0).In(point))
	}
	return total
}

// widthAt is how far from a nozzle's axis, down its plume, there is
// still gas.
func widthAt(volumes []thing.Volume, exit NozzleExit, aft float64) float64 {
	widest := 0.0
	for out := 0.0; out < 40; out += .05 {
		at := exit.At.Add(exit.Aft.Scale(aft)).Add(maths.V(0, 0, out))
		if gasAt(volumes, at) > 0 {
			widest = out
		}
	}
	return widest
}

// A plume stands on its nozzles: gas just aft of every exit and none
// ahead of any. The anti-test: the same exits at no throttle are no
// volumes at all.
//
//	tests: RocketPlume
//	behaviour: gas starts at each exit and goes aft
//	ft:id=manufacture.rocket_plume.gas_starts_at_each_exit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPlumeStandsOnItsNozzles(t *testing.T) {
	exits := padNozzles()
	volumes, err := RocketPlume(exits, Thrust{Propellant: "kerosene",
		Throttle: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, exit := range exits {
		if !(gasAt(volumes, exit.At.Add(exit.Aft.Scale(.3))) > 0) {
			t.Errorf("no gas aft of the exit at %v", exit.At)
		}
		if got := gasAt(volumes, exit.At.Sub(exit.Aft.Scale(.3))); got != 0 {
			t.Errorf("gas of %v ahead of the exit at %v", got, exit.At)
		}
	}
	cold, err := RocketPlume(exits, Thrust{Propellant: "kerosene"})
	if err != nil || len(cold) != 0 {
		t.Errorf("no throttle gave %d volumes, %v", len(cold), err)
	}
}

// Neighbouring jets are two by their mouths and one stream aft. The
// anti-test: at the exit plane there is clear air between them.
//
//	tests: RocketPlume
//	behaviour: a cluster's jets merge aft
//	ft:id=manufacture.rocket_plume.a_cluster_merges_aft
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheJetsOfAClusterMergeAft(t *testing.T) {
	volumes, err := RocketPlume(padNozzles(), Thrust{Propellant: "kerosene",
		Throttle: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := gasAt(volumes, maths.V(0, 9.8, 0)); got != 0 {
		t.Errorf("gas of %v between the mouths", got)
	}
	if !(gasAt(volumes, maths.V(0, -10, 0)) > 0) {
		t.Error("the two jets have not met twenty metres aft")
	}
}

// Thin air lets a plume swell and thins its gas. The anti-test: at the
// pad it stays near its nozzle's width.
//
//	tests: RocketPlume
//	behaviour: a plume widens and thins with altitude
//	ft:id=manufacture.rocket_plume.widens_and_thins_with_altitude
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPlumeSwellsInThinAir(t *testing.T) {
	exit := padNozzles()[:1]
	for name := range plumeLooks {
		var width, thick [2]float64
		for index, altitude := range []float64{0, 60000} {
			volumes, err := RocketPlume(exit, Thrust{Propellant: name,
				Altitude: altitude, Throttle: 1})
			if err != nil {
				t.Fatal(err)
			}
			width[index] = widthAt(volumes, exit[0], 6)
			thick[index] = gasAt(volumes, exit[0].At.Add(exit[0].Aft.Scale(6)))
		}
		if !(width[0] < 4*exit[0].Radius) {
			t.Errorf("%s: %v wide at the pad", name, width[0])
		}
		if !(width[1] > 2*width[0]) || !(thick[1] < thick[0]) {
			t.Errorf("%s: widths %v, thicknesses %v", name, width, thick)
		}
	}
}

// A thrust or a set of exits that cannot be drawn is refused. The
// anti-test is TestAPlumeStandsOnItsNozzles, which is taken.
//
//	tests: RocketPlume
//	behaviour: nonsense is refused
//	ft:id=manufacture.rocket_plume.nonsense_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPlumeRefusesNonsense(t *testing.T) {
	good := padNozzles()
	skew := padNozzles()
	skew[1].Aft = maths.XAxis
	flat := padNozzles()
	flat[0].Radius = 0
	for name, each := range map[string]struct {
		exits  []NozzleExit
		thrust Thrust
	}{
		"propellant": {good, Thrust{Propellant: "coal", Throttle: 1}},
		"throttle":   {good, Thrust{Propellant: "solid", Throttle: 2}},
		"nan":        {good, Thrust{Propellant: "solid", Throttle: math.NaN()}},
		"depth":      {good, Thrust{Propellant: "solid", Altitude: -1}},
		"none":       {nil, Thrust{Propellant: "solid", Throttle: 1}},
		"askew":      {skew, Thrust{Propellant: "solid", Throttle: 1}},
		"no radius":  {flat, Thrust{Propellant: "solid", Throttle: 1}},
	} {
		if _, err := RocketPlume(each.exits, each.thrust); !errors.Is(err,
			errRocketPlume) {
			t.Errorf("%s was taken: %v", name, err)
		}
	}
}

// Every row of rocket_burns.yaml lights a plume on as many nozzles as
// its thing has, and leaves the thing's size as it was. The anti-test:
// the same kind asked for plainly has no plume, and a thing with no row
// cannot be lit.
//
//	tests: Firing
//	behaviour: each burning thing has its plume on its own nozzles
//	ft:id=manufacture.rocket_plume.each_burning_thing_lights_its_nozzles
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryThingThatBurnsLightsItsNozzles(t *testing.T) {
	t.Parallel()
	nozzles := map[string]int{"saturn-v": 5, "saturn-v-apollo": 5,
		"saturn-ib": 8, "sls-block-1": 6, "apollo-csm": 1, "x-1": 4,
		"x-15": 1, "xlr11-display": 4, "xlr99-display": 1}
	rows, err := burnRows()
	if err != nil || len(rows) != len(nozzles) {
		t.Fatalf("%d rows, %d counted here: %v", len(rows), len(nozzles), err)
	}
	for name, want := range nozzles {
		kind, err := Firing(name, Thrust{Throttle: 1})
		if err != nil {
			t.Fatal(err)
		}
		lit, err := MakeWithComplexity(kind, Sow(5), "quick")
		if err != nil {
			t.Fatal(err)
		}
		cold, err := KindNamed(name)
		if err != nil {
			t.Fatal(err)
		}
		rest, err := MakeWithComplexity(cold, Sow(5), "quick")
		if err != nil {
			t.Fatal(err)
		}
		if len(rest.LocalVolumes()) != 0 || len(lit.LocalVolumes()) == 0 ||
			rest.Bounds() != lit.Bounds() {
			t.Errorf("%s: %d volumes at rest, %d lit", name,
				len(rest.LocalVolumes()), len(lit.LocalVolumes()))
		}
		groups, err := kind.how.(firing).nozzles(lit)
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, group := range groups {
			count += len(group.exits)
			for _, exit := range group.exits {
				inside := exit.At.Add(exit.Aft.Scale(.5 * exit.Radius))
				if !(gasAt(lit.LocalVolumes(), inside) > 0) {
					t.Errorf("%s: no gas aft of %v", name, exit.At)
				}
			}
		}
		if count != want {
			t.Errorf("%s has %d nozzles lit, not %d", name, count, want)
		}
	}
	if _, err := Firing("soyuz-ms", Thrust{Throttle: 1}); err == nil {
		t.Error("a thing with no row was lit")
	}
}

// A foot that is a bell is its own exit, and stands for the bare base
// over it. The anti-test: the base with no bell under it is the foot.
//
//	tests: Firing
//	behaviour: a bell stands for the bare base over it
//	ft:id=manufacture.rocket_plume.a_bell_is_its_own_exit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABellIsItsOwnExit(t *testing.T) {
	assembly := &instrumentAssembly{fine: cut{around: 24},
		object: good{dressed: looks{}}}
	drum := func(of slot, name string, radius, foot, tall float64) {
		assembly.object.dressed[of] = &thing.Material{Name: name}
		assembly.add(turnedProfile{points: [][2]float64{{0, foot},
			{radius, foot}, {radius, foot + tall}, {0, foot + tall}}},
			maths.Local(), of)
	}
	drum(0, "tank", 2, 0, 10)
	if found := feet(assembly.object); len(found) != 1 || found[0].bell ||
		found[0].at.Y != 0 {
		t.Errorf("a bare base has feet %+v", found)
	}
	drum(1, "engine bell", 1, -2, 2)
	if found := feet(assembly.object); len(found) != 1 || !found[0].bell ||
		found[0].at.Y != -2 || math.Abs(found[0].radius-1) > 1e-9 {
		t.Errorf("a belled base has feet %+v", found)
	}
}

// Nozzles built as things of their own are the exits themselves: each at
// its lowest, those past the core's side the boosters', and an engine
// higher up left cold. The anti-test: a base with no such nozzle gives
// none.
//
//	tests: Firing
//	behaviour: built nozzles are the exits, the lowest of them alone
//	ft:id=manufacture.rocket_plume.built_nozzles_are_the_exits
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestBuiltNozzlesAreTheExits(t *testing.T) {
	assembly := &instrumentAssembly{fine: cut{around: 24},
		object: good{dressed: looks{}}}
	drum := func(of slot, name string, radius, x, foot, tall float64) {
		assembly.object.dressed[of] = &thing.Material{Name: name}
		assembly.add(turnedProfile{points: [][2]float64{{0, foot},
			{radius, foot}, {radius, foot + tall}, {0, foot + tall}}},
			maths.NewSubspace(maths.V(x, 0, 0), maths.Identity, 1), of)
	}
	drum(0, "core", 4, 0, 0, 30)
	made := assembly.object
	if main, beside := builtNozzles(made); len(main)+len(beside) != 0 {
		t.Errorf("a bare base gave %d and %d", len(main), len(beside))
	}
	drum(1, "nozzle big 1", 1, 2, -3, 3)
	drum(2, "nozzle big 2", 1, -2, -3, 3)
	drum(3, "nozzle upper 3", 1, 0, 30, 3)
	drum(4, "nozzle booster 4", 1.5, 6, -1, 2)
	main, beside := builtNozzles(assembly.object)
	if len(main) != 2 || len(beside) != 1 {
		t.Fatalf("main %v, beside %v", main, beside)
	}
	if main[0].At.Y != -3 || math.Abs(main[0].Radius-1) > 1e-9 ||
		beside[0].At.Y != -1 || math.Abs(beside[0].Radius-1.5) > 1e-9 {
		t.Errorf("main %v, beside %v", main, beside)
	}
}
