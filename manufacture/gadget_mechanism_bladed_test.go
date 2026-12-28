// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
)

// bladedProfile is a two stage spool, its stators and one turbine pair,
// each row sparse, as the recipes write them.
const bladedProfile = `version: gadget-assembly/v1
name: bladed
title: Bladed
sources: ["https://nowhere.invalid/x"]
geometry-notes: test
drives: {gas: {hz: 1}}
bladed-rows:
  - {row: "compressor-stage-*/blade", as: compressor-rotor}
  - {row: "compressor-stage-*/vane", as: compressor-stator}
  - {row: "turbine-stage-*/blade", as: turbine-rotor}
parts:
  - id: stator
    parts:
      - id: compressor-stage-1
        at: [0, 0, 0.06]
        parts:
          - {id: carrier, solid: {kind: ring, finish: casting, radius: 0.72, bore: 0.66, length: 0.03}}
          - {id: vane, at: [0, 0.41, 0], rotate-deg: [0, 27, 0], repeat: {count: 15, turn-deg: 24}, solid: {kind: blade, finish: fin, size: [0.02, 0.26, 0.028], taper: 0.9}}
  - id: spool
    joint: {kind: spin, drive: gas}
    parts:
      - id: compressor-stage-1
        parts:
          - {id: blade, at: [0, 0.29, 0], rotate-deg: [0, -27, 0], repeat: {count: 19, turn-deg: 18.947368}, solid: {kind: blade, finish: steel, size: [0.025, 0.36, 0.059], taper: 0.8}}
      - id: compressor-stage-2
        at: [0, 0, 0.13]
        parts:
          - {id: blade, at: [0, 0.285, 0], rotate-deg: [0, -27, 0], repeat: {count: 17, turn-deg: 21.176471}, solid: {kind: blade, finish: steel, size: [0.024, 0.35, 0.059], taper: 0.8}}
      - id: turbine-stage-1
        at: [0, 0, 1.0]
        parts:
          - {id: blade, at: [0, 0.21, 0], rotate-deg: [0, 34, 0], repeat: {count: 19, turn-deg: 18.947368}, solid: {kind: blade, finish: hot, size: [0.018, 0.26, 0.09], taper: 0.8}}
      - id: turbine-stage-2
        at: [0, 0, 1.2]
        parts:
          - {id: blade, at: [0, 0.22, 0], rotate-deg: [0, 34, 0], repeat: {count: 17, turn-deg: 21.176471}, solid: {kind: blade, finish: hot, size: [0.019, 0.28, 0.09], taper: 0.8}}
`

// bladedParts are a profile's solid parts by path, in one view.
func bladedParts(t *testing.T, raw, view string) map[string]mechanismPart {
	t.Helper()
	spec, err := readMechanism([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	chosen, err := mechanismSelection(spec, view)
	if err != nil {
		t.Fatal(err)
	}
	parts := map[string]mechanismPart{}
	for _, part := range chosen.parts {
		parts[part.path] = part
	}
	return parts
}

// bladedCount is how many parts' paths start with a row's name.
func bladedCount(parts map[string]mechanismPart, row string) int {
	count := 0
	for name := range parts {
		if strings.HasPrefix(name, row+"-") {
			count++
		}
	}
	return count
}

// TestBladedRowsBecomeStages checks a named row gets a real count of
// blades, bowed and twisted, on a rim, with a drum, a nose and, past the
// first turbine stage, a tip shroud.
//
//	tests: dressRows, mechanismSelection
//	behaviour: a dressed stage gets 30 to 72 bent rotor blades, vanes out to 0.67, a drum, a nose and shrouds
//	ft:id=manufacture.gadget_mechanism_bladed.bladed_rows_become_stages
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestBladedRowsBecomeStages(t *testing.T) {
	parts := bladedParts(t, bladedProfile, "assembled")
	row := "spool/compressor-stage-1/blade"
	if count := bladedCount(parts, row); count < 30 || count > bladedMost {
		t.Errorf("rotor has %d blades", count)
	}
	blade := parts[row+"-1"].solid
	if blade.Camber >= 0 || blade.TwistDeg >= 0 {
		t.Errorf("rotor blade is %+v", blade)
	}
	vane := parts["stator/compressor-stage-1/vane-1"]
	low := vane.frames[len(vane.frames)-1].trans.Origin.Len()
	if low < .29 || low > .32 || math.Abs(low+vane.solid.Size[1]-.67) > 1e-9 {
		t.Errorf("vane runs from %v for %v", low, vane.solid.Size[1])
	}
	for _, name := range []string{"spool/compressor-stage-1/platform",
		"spool/compressor-stage-1/drum", "spool/compressor-stage-1/nose",
		"spool/turbine-stage-2/tip-shroud",
		"stator/compressor-stage-1/inner-shroud"} {
		if _, found := parts[name]; !found {
			t.Errorf("no %s", name)
		}
	}
}

// TestBladedRowsLeaveTheRestAlone checks no drum crosses the combustor,
// the first turbine stage is bare at its tips, and rows no rule names
// stay as written.
//
//	tests: dressRows, mechanismSelection
//	behaviour: compressor stage 2 gets no drum or nose, turbine 1 no shroud, and an unnamed row keeps 19 blades
//	ft:id=manufacture.gadget_mechanism_bladed.bladed_rows_leave_the_rest_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestBladedRowsLeaveTheRestAlone(t *testing.T) {
	parts := bladedParts(t, bladedProfile, "assembled")
	for _, name := range []string{"spool/compressor-stage-2/drum",
		"spool/turbine-stage-1/tip-shroud",
		"spool/compressor-stage-2/nose"} {
		if _, found := parts[name]; found {
			t.Errorf("made %s", name)
		}
	}
	bare := strings.Replace(bladedProfile,
		`{row: "compressor-stage-*/blade"`, `{row: "absent/blade"`, 1)
	row := "spool/compressor-stage-1/blade"
	if count := bladedCount(bladedParts(t, bare, ""), row); count != 19 {
		t.Errorf("an unnamed row has %d blades", count)
	}
}

// TestBladedCutawayOpensTheStators checks a cutaway keeps only the lower
// half of a stator and the whole of a rotor.
//
//	tests: mechanismSelection, mechanismSolid.skin
//	behaviour: a cutaway keeps every rotor blade, halves the vanes and keeps their carrier below the axis
//	ft:id=manufacture.gadget_mechanism_bladed.bladed_cutaway_opens_the_stators
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestBladedCutawayOpensTheStators(t *testing.T) {
	whole := bladedParts(t, bladedProfile, "assembled")
	open := bladedParts(t, bladedProfile, "cutaway")
	vanes, rotor := "stator/compressor-stage-1/vane",
		"spool/compressor-stage-1/blade"
	if 2*bladedCount(open, vanes) > bladedCount(whole, vanes)+2 ||
		bladedCount(open, rotor) != bladedCount(whole, rotor) {
		t.Errorf("cutaway has %d vanes of %d", bladedCount(open, vanes),
			bladedCount(whole, vanes))
	}
	carrier := open["stator/compressor-stage-1/carrier"]
	if carrier.solid.SweepDeg != sectionSweep {
		t.Errorf("carrier sweeps %v", carrier.solid.SweepDeg)
	}
	for _, corner := range carrier.solid.skin(cut{around: 24}) {
		if y := carrier.motion.At(0).Out(corner[0]).Y; y > 1e-9 {
			t.Fatalf("carrier reaches %v above the axis", y)
		}
	}
}

// TestBladedRowsRefuseWhatTheyCannotBuild checks a row with no duty and a
// twist on a solid that is not a blade are both told.
//
//	tests: dressRows, mechanismSolid.validate
//	behaviour: a row with an unknown duty or no name, a twisted box and a blade cambered 0.5 are all refused
//	ft:id=manufacture.gadget_mechanism_bladed.bladed_rows_refuse
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestBladedRowsRefuseWhatTheyCannotBuild(t *testing.T) {
	for _, row := range []mechanismRow{{Row: "blade", As: "fan"},
		{As: "propeller"}} {
		if _, err := dressRows([]mechanismRow{row}, nil,
			false); !errors.Is(err, errRowDuty) {
			t.Errorf("%+v gave %v", row, err)
		}
	}
	for _, solid := range []mechanismSolid{
		{Kind: "box", Finish: "steel", Size: [3]float64{1, 1, 1},
			TwistDeg: 10},
		{Kind: "blade", Finish: "steel", Size: [3]float64{1, 1, 1},
			Taper: 1, Camber: .5},
	} {
		if solid.validate() == nil {
			t.Errorf("%+v was accepted", solid)
		}
	}
}

// TestBentBladeIsClosedAndStaysInItsBox checks a bowed, twisted blade is
// a closed skin with room inside, within the box its view sweeps.
//
//	tests: mechanismSolid.blade, mechanismPart.swept
//	behaviour: a cambered, twisted blade's skin has positive volume and stays inside the box it sweeps
//	ft:id=manufacture.gadget_mechanism_foil.bent_blade_is_closed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestBentBladeIsClosedAndStaysInItsBox(t *testing.T) {
	solid := mechanismSolid{Kind: "blade", Finish: "steel", Taper: .8,
		Size: [3]float64{.01, .3, .06}, Camber: -.14, TwistDeg: 30}
	skin := solid.blade()
	if geometry.Volume(skin) <= 0 {
		t.Fatal("blade is inside out")
	}
	box := mechanismPart{solid: solid}.swept()
	for _, face := range skin {
		for _, point := range face {
			if !insideMechanismBound(box, point) {
				t.Fatalf("%v is outside %v", point, box)
			}
		}
	}
}

// bladedTriangles is how many triangles a profile's quick view draws.
func bladedTriangles(t *testing.T, spec mechanismSpec) int {
	t.Helper()
	view, err := mechanismSelection(spec, "assembled")
	if err != nil {
		t.Fatal(err)
	}
	faces := map[string]int{}
	total, fine := 0, cut{around: int(spacecraftValue("sides-quick"))}
	for _, part := range view.parts {
		key := part.solid.key()
		if faces[key] == 0 {
			faces[key] = len(part.solid.skin(fine))
		}
		total += faces[key]
	}
	return total
}

// TestBladedEnginesStayAffordable logs what each bladed engine costs with
// its rows and without, and holds each under the catalogue's face limit.
//
//	tests: readEmbeddedMechanism, mechanismSolid.skin
//	behaviour: each propulsion mechanism with bladed rows draws at most 1.5 million triangles
//	ft:id=manufacture.gadget_mechanism_bladed.bladed_engines_stay_affordable
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestBladedEnginesStayAffordable(t *testing.T) {
	t.Parallel()
	// faceLimit is the catalogue plan's limit on a specimen's faces.
	const faceLimit = 1_500_000
	for name, row := range propulsionBook() {
		spec, err := readEmbeddedMechanism(row.file)
		if err != nil {
			t.Fatal(err)
		}
		if len(spec.Rows) == 0 {
			continue
		}
		after := bladedTriangles(t, spec)
		spec.Rows = nil
		before := bladedTriangles(t, spec)
		t.Logf("cost %s %d %d", name, before, after)
		if after > faceLimit {
			t.Errorf("%s draws %d triangles", name, after)
		}
	}
}

// TestEveryTurbineRowIsBladed checks every packaged engine with stages
// gives each compressor stage a full row, not a sparse ring of sticks.
//
//	tests: mechanismProfile.load
//	behaviour: every first blade of a stage in the propulsion book is cambered, and there is at least one
//	ft:id=manufacture.gadget_mechanism_bladed.every_turbine_row_is_bladed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryTurbineRowIsBladed(t *testing.T) {
	staged := 0
	for name, row := range propulsionBook() {
		view, err := row.load()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, part := range view.parts {
			if strings.HasSuffix(part.path, "/blade-1") &&
				strings.Contains(part.path, "-stage-") {
				staged++
				if part.solid.Camber == 0 {
					t.Errorf("%s: %s is flat", name, part.path)
				}
			}
		}
	}
	if staged == 0 {
		t.Fatal("no stage was checked")
	}
}

// TestABladesBoxIsNoWiderThanItNeeds
//
//	tests: mechanismSolid.reach
//	behaviour: a plain blade's box is its size, and a bent one's holds its skin
//	ft:id=manufacture.gadget_mechanism_bladed.a_blades_box_is_no_wider_than_it_needs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABladesBoxIsNoWiderThanItNeeds(t *testing.T) {
	solid := mechanismSolid{Kind: "blade", Size: [3]float64{.01, .3, .06},
		Taper: .8}
	if x, z := solid.reach(); x != .005 || z != .03 {
		t.Errorf("a plain blade reaches %g by %g", x, z)
	}
	solid.TwistDeg, solid.Camber = 34, -.09
	x, z := solid.reach()
	if x <= .005 || z <= .03 {
		t.Errorf("a bent blade reaches only %g by %g", x, z)
	}
	for _, one := range solid.blade() {
		for _, p := range one {
			if math.Abs(p.X) > x+1e-12 || math.Abs(p.Z) > z+1e-12 {
				t.Fatalf("%v is outside %g by %g", p, x, z)
			}
		}
	}
}
