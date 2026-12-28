// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"context"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
)

// hornet is the name of the Wolseley Hornet Special's file.
const hornet = "wolseley-hornet-special"

// hornetFamilies are the groups of the Hornet's parts that Wolseley made,
// which stay when the coachbuilder's body comes off.
var hornetFamilies = []string{"chassis/", "engine/", "wheel/", "radiator/"}

// hornetSpare is the variant with a fifth wheel standing on its tail.
const hornetSpare = "outside-spare"

// hornetWith is the Hornet's file with a variant laid over it.
func hornetWith(t *testing.T, variant string) vehicleSpec {
	t.Helper()
	made, err := builtinSpec(hornet)
	if err != nil {
		t.Fatal(err)
	}
	made, err = made.posed("", variant)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// makersOwn is whether a part of the Hornet is Wolseley's.
func makersOwn(name string) bool {
	return slices.ContainsFunc(hornetFamilies, func(family string) bool {
		return strings.HasPrefix(name, family)
	})
}

// TestTheHornetHasItsPublishedSize
//
//	tests: builtinSpec, vehicleSpec.compile
//	behaviour: the wheels stand 2.299 metres apart on tracks of 1.143 and
//	1.067, on 18 inch rims, to a centimetre; with its spare the car is
//	within 5 cm of the first Hornet's 3.378, and under the 1933 car's 1.397
//	wide
//	ft:id=manufacture.wolseley_hornet_special.published_size
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheHornetHasItsPublishedSize(t *testing.T) {
	made := hornetWith(t, hornetSpare)
	at := map[string]vehiclePartSpec{}
	for _, part := range made.Parts {
		at[part.Name] = part
	}
	front, rear := at["wheel/front-hub"].At, at["wheel/rear-hub"].At
	profile, err := made.compile()
	if err != nil {
		t.Fatal(err)
	}
	size := profile.bounds.Max.Sub(profile.bounds.Min)
	for name, one := range map[string][3]float64{
		"wheelbase":   {rear[2] - front[2], 2.299, .01},
		"front track": {2 * front[0], 1.143, .01},
		"rear track":  {2 * rear[0], 1.067, .01},
		"rim":         {2 * at["wheel/front-rim"].Sections[2][1], .457, .02},
		"length":      {size.Z, 3.378, .05},
		"width":       {size.X, 1.346, .051},
	} {
		if math.Abs(one[0]-one[1]) > one[2] {
			t.Errorf("%s is %.3f, wanted %.3f", name, one[0], one[1])
		}
	}
}

// TestAnotherBodyCouldGoOnTheHornet
//
//	tests: builtinSpec, vehicleSpec.compile
//	behaviour: with every part of the coachbuilder's taken off, the chassis,
//	engine, radiator and wheels build by themselves
//	ft:id=manufacture.wolseley_hornet_special.another_body
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnotherBodyCouldGoOnTheHornet(t *testing.T) {
	bare, err := builtinSpec(hornet)
	if err != nil {
		t.Fatal(err)
	}
	bare.Parts = slices.DeleteFunc(slices.Clone(bare.Parts),
		func(part vehiclePartSpec) bool { return !makersOwn(part.Name) })
	made, err := bare.compile()
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, item := range made.parts {
		family, _, _ := strings.Cut(item.spec.Name, "/")
		found[family+"/"] = true
	}
	for _, family := range hornetFamilies {
		if !found[family] {
			t.Errorf("nothing left of %s", family)
		}
	}
}

// TestTheHornetBodyNeedsNothingOfWolseleys
//
//	tests: builtinSpec
//	behaviour: no part of the coachbuilder's is laid on or traced from the
//	chassis, engine, radiator or wheels, so that they too can be changed
//	anti-test of: TestAnotherBodyCouldGoOnTheHornet
//	ft:id=manufacture.wolseley_hornet_special.body_stands_alone
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheHornetBodyNeedsNothingOfWolseleys(t *testing.T) {
	made, err := builtinSpec(hornet)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range made.Parts {
		host := ""
		if part.On != nil {
			host = part.On.Part
		}
		if part.Trace != nil {
			host = part.Trace.Part
		}
		if host != "" && makersOwn(host) != makersOwn(part.Name) {
			t.Errorf("%s is made from %s", part.Name, host)
		}
	}
}

// TestTheHornetHasEveryWire
//
//	tests: builtinSpec, vehicleSpec.posed
//	behaviour: each wheel has sixty wires, each from the hub to the rim: two
//	pairs on the car as it is, and a fifth with the outside spare
//	ft:id=manufacture.wolseley_hornet_special.every_wire
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheHornetHasEveryWire(t *testing.T) {
	const wires = 60
	plain := laced(hornetWith(t, ""))
	spared := laced(hornetWith(t, hornetSpare))
	for _, name := range []string{"wheel/front", "wheel/rear"} {
		if plain[name] != wires || spared[name] != wires {
			t.Errorf("%s has %d and %d wires, want %d", name, plain[name],
				spared[name], wires)
		}
	}
	if spare := "wheel/spare"; plain[spare] != 0 || spared[spare] != wires {
		t.Errorf("%s has %d and %d wires, want none and %d", spare,
			plain[spare], spared[spare], wires)
	}
}

// laced counts the wires of each wheel that run from its hub to its rim.
func laced(made vehicleSpec) map[string]int {
	const hub, rim = .06, .22
	count := map[string]int{}
	for _, part := range made.Parts {
		name, _, is := strings.Cut(part.Name, "-wires-")
		if !is {
			continue
		}
		for i := 1; i < len(part.Points); i++ {
			a, b := part.Points[i-1], part.Points[i]
			near, far := math.Hypot(a[1], a[2]), math.Hypot(b[1], b[2])
			if min(near, far) < hub && max(near, far) > rim {
				count[name]++
			}
		}
	}
	return count
}

// partFaces is how many triangles a vehicle's parts have, by name, with the
// repeats and the two hands of each together, and all of them.
func partFaces(t *testing.T, row Kind) (map[string]int, int) {
	t.Helper()
	refs, err := roundRefs(row, drawings{})
	if err != nil {
		t.Fatal(err)
	}
	faces, all := map[string]int{}, 0
	for _, ref := range refs {
		name, _, _ := strings.Cut(ref.Path, "#")
		part, is := ref.Value.(massess.RoundPart)
		if !is {
			t.Fatalf("%s is a %T", ref.Path, ref.Value)
		}
		faces[name] += len(part.Faces)
		all += len(part.Faces)
	}
	return faces, all
}

// TestTheHornetIsNotTooHeavy
//
//	tests: PosedKind, roundRefs
//	behaviour: the Hornet is under two million triangles with its outside
//	spare too, and its heaviest parts are told
//	ft:id=manufacture.wolseley_hornet_special.not_too_heavy
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a-ceiling
//	added: 2026-12-23
func TestTheHornetIsNotTooHeavy(t *testing.T) {
	const told = 30
	row, err := PosedKind(hornet, "", hornetSpare)
	if err != nil {
		t.Fatal(err)
	}
	faces, all := partFaces(t, row)
	names := slices.SortedFunc(maps.Keys(faces), func(a, b string) int {
		return faces[b] - faces[a]
	})
	for _, name := range names[:min(told, len(names))] {
		t.Logf("%8d %s", faces[name], name)
	}
	t.Logf("%8d in all", all)
	if all > vehicleMostFaces {
		t.Errorf("%d triangles, over %d", all, vehicleMostFaces)
	}
}

// TestTheHornetHasNothingLoose
//
//	tests: AssessVehicle, VehicleNamed
//	behaviour: no part is buried, stands on nothing or lies askew on its hub
//	ft:id=manufacture.wolseley_hornet_special.nothing_loose
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheHornetHasNothingLoose(t *testing.T) {
	t.Parallel()
	row, err := VehicleNamed(hornet)
	if err != nil {
		t.Fatal(err)
	}
	report, err := AssessVehicle(context.Background(), row,
		massess.VehicleOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range report.Findings() {
		switch one.Code {
		case massess.CodePartBuried, massess.CodePartFloating,
			massess.CodePartAskew:
			t.Error(one.Message)
		}
	}
}
