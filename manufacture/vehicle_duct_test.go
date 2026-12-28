// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestVehicleProfileLoftedDuctHasOpenRims
//
//	tests: readVehicleDuct, surface.shaded, vehicleDuctLoft.skin
//	behaviour: a lofted duct lets a ray down its bore through, with a rim and solid walls
//	ft:id=manufacture.vehicle_duct.vehicle_profile_lofted_duct_has_open_rims
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestVehicleProfileLoftedDuctHasOpenRims(t *testing.T) {
	loft, _, err := readVehicleDuct([][]float64{
		{0, 0, 0, .78, .60, .15, .052, -21},
		{.25, 0, 0, .78, .60, .15, .052, -21},
		{1.5, .04, .06, .70, .64, .40, .046, 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	solid, err := loft.skin(cut{}).shaded(nil)
	if err != nil {
		t.Fatal(err)
	}
	boreRay := maths.Ray{At: maths.V(0, 0, -1), Dir: maths.ZAxis}
	if _, hit := solid.Hit(boreRay, 0, 3); hit {
		t.Fatal("a ray down the duct hit a closed face")
	}
	rimRay := maths.Ray{At: maths.V(.76, 0, -1), Dir: maths.ZAxis}
	if _, hit := solid.Hit(rimRay, 0, 1.1); !hit {
		t.Fatal("the opening has no front rim")
	}
	for _, at := range []maths.Vec{maths.V(.76, 0, .08), maths.V(-.76, 0, .08)} {
		if solid.Distance(at) >= 0 {
			t.Errorf("the duct has no material at %+v", at)
		}
	}
}

// TestVehicleProfileLoftedDuctRefusesCrossingStations
//
//	tests: readVehicleDuct
//	behaviour: duct stations whose planes cross are refused
//	ft:id=manufacture.vehicle_duct.vehicle_profile_lofted_duct_refuses_crossing_stations
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestVehicleProfileLoftedDuctRefusesCrossingStations(t *testing.T) {
	_, _, err := readVehicleDuct([][]float64{
		{0, 0, 0, .78, .60, .15, .052, -21},
		{.20, 0, 0, .78, .60, .15, .052, 21},
	})
	if err == nil {
		t.Fatal("crossing station planes were accepted")
	}
}

// TestVehicleProfilePowerUnitCatalogueResolvesGadgets
//
//	tests: VehiclePowerUnits, VehicleNamed, GadgetAssemblyInventoryOf
//	behaviour: every declared vehicle power unit resolves to a staged gadget
//	ft:id=manufacture.vehicle.vehicle_profile_power_unit_catalogue_resolves_gadgets
//	ft:role=correctness
//	ft:inputs=seeded-rng:1
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-11-30
func TestVehicleProfilePowerUnitCatalogueResolvesGadgets(t *testing.T) {
	t.Parallel()
	// A power-units bay is optional: a vehicle that declares none has
	// nothing to resolve and is skipped, read from its own profile. The
	// anchors keep a skip-everything mistake from passing.
	anchors := map[string]bool{"f-14": false, "f-15": false, "x-1": false, "alvin": false, "tomahawk-display": false}
	moving, inert := 0, 0
	for name := range vehicleRows() {
		t.Run(name, func(t *testing.T) {
			model, err := VehicleNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			units, err := VehiclePowerUnits(model)
			if err != nil {
				t.Fatal(err)
			}
			if len(units) == 0 {
				t.Skipf("%s declares no power units", name)
			}
			if len(units) != 1 {
				t.Fatalf("%s power units %+v", name, units)
			}
			if _, ok := anchors[name]; ok {
				anchors[name] = true
			}
			row, err := KindNamed(units[0].Kind)
			if err != nil {
				t.Fatal(err)
			}
			stock, err := Make(row, Sow(1))
			if err != nil {
				t.Fatal(err)
			}
			if parts, err := stock.Things(maths.Local()); err != nil || len(parts) < 2 {
				t.Fatalf("staged power unit has %d surfaces, error %v", len(parts), err)
			}
			inventory, err := GadgetAssemblyInventoryOf(row)
			if err != nil || inventory == nil {
				t.Fatalf("missing power-unit inventory: %+v %v", inventory, err)
			}
			// An inert museum casing is catalogued by its guest, not by
			// the vehicle that carries it.
			if simpleDisplays[units[0].Kind] == inertCasing {
				inert++
				if inventory.MovingParts != 0 {
					t.Fatal("the museum exhibit has moving geometry")
				}
				return
			}
			moving++
			if inventory.MovingParts == 0 {
				t.Fatal("the power unit has no moving display parts")
			}
		})
	}
	for name, seen := range anchors {
		if !seen {
			t.Errorf("anchor vehicle %s was not exercised", name)
		}
	}
	if moving == 0 || inert == 0 {
		t.Errorf("exercised %d moving and %d inert power units", moving, inert)
	}
}

// TestVehicleProfileIntakeMouthsClearTheFuselage
//
//	tests: builtinVehicle.load
//	behaviour: five jets' intake openings are clear of fuselage and inlet solids, with walls outside them
//	ft:id=manufacture.vehicle_duct.vehicle_profile_intake_mouths_clear_the_fuselage
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestVehicleProfileIntakeMouthsClearTheFuselage(t *testing.T) {
	t.Parallel()
	for _, row := range []struct {
		model, fuselage, inlet string
		bore                   maths.Vec
		wall                   maths.Vec
	}{
		{"f-14", "airframe/fuselage", "propulsion/raked-intakes", maths.V(1.06, 1.70, -2.65), maths.V(1.75, 1.9275, -3.35)},
		{"f-15", "airframe/fuselage", "propulsion/shoulder-intakes", maths.V(1.14, 1.51, -3.47), maths.V(2.025, 1.5775, -3.91)},
		{"mig-29", "airframe/fuselage", "propulsion/intake-tunnels", maths.V(.84, .85, -2.72), maths.V(1.927, 1.1475, -3.04)},
		{"mig-25", "airframe/central-shell", "propulsion/boxed-intake-and-nacelle", maths.V(1.19, 1.53, -3.85), maths.V(2.576, 1.52, -4.425)},
		{"mig-31", "airframe/central-shell", "propulsion/boxed-intake-and-nacelle", maths.V(1.19, 1.54, -4.29), maths.V(2.576, 1.52, -4.745)},
	} {
		t.Run(row.model, func(t *testing.T) {
			profile, err := vehicleRows()[row.model].(*builtinVehicle).load()
			if err != nil {
				t.Fatal(err)
			}
			for _, hand := range []float64{-1, 1} {
				bore := maths.V(hand*row.bore.X, row.bore.Y, row.bore.Z)
				wall := maths.V(hand*row.wall.X, row.wall.Y, row.wall.Z)
				if vehiclePartEnclosesPoint(t, profile, row.fuselage, bore) ||
					vehiclePartEnclosesPoint(t, profile, row.inlet, bore) {
					t.Errorf("the inner edge of the opening is obstructed at %v", bore)
				}
				if !vehiclePartEnclosesPoint(t, profile, row.inlet, wall) {
					t.Errorf("could not find the outer wall at %v", wall)
				}
			}
		})
	}
}

// openSkinEdges is how many edges of a skin have a face on one side only.
func openSkinEdges(skin surface) int {
	edges := map[[2]maths.Vec]int{}
	for _, one := range skin {
		for i := range one {
			edges[[2]maths.Vec{one[i], one[(i+1)%3]}]++
		}
	}
	open := 0
	for edge, count := range edges {
		if count != edges[[2]maths.Vec{edge[1], edge[0]}] {
			open++
		}
	}
	return open
}

// TestEveryDuctIsClosed
//
//	tests: smoothDuct, welded
//	behaviour: no duct of any vehicle has an open edge
//	ft:id=manufacture.vehicle_duct.every_duct_is_closed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryDuctIsClosed(t *testing.T) {
	t.Parallel()
	seen := 0
	for name, row := range vehicleRows() {
		filed, is := row.(*builtinVehicle)
		if !is {
			continue
		}
		profile, err := filed.load()
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range profile.parts {
			if item.spec.Shape != "duct-loft" || item.straight {
				continue
			}
			seen++
			build := &showcaseBuild{gadgetAssembly: gadgetAssembly{
				instrumentAssembly{fine: cut{around: 24}}}}
			item.draw(build)
			for _, piece := range build.object.parts {
				if open := openSkinEdges(piece.skin()); open != 0 {
					t.Errorf("%s %s has %d open edges", name,
						item.spec.Name, open)
				}
			}
		}
	}
	if seen < 10 {
		t.Fatalf("only %d ducts were looked at", seen)
	}
}

// TestASplitSkinIsSeenToBeOpen
//
//	tests: openSkinEdges
//	behaviour: a closed skin with one face taken out has three open edges
//	anti-test of: TestEveryDuctIsClosed
//	ft:id=manufacture.vehicle_duct.a_split_skin_is_seen_to_be_open
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASplitSkinIsSeenToBeOpen(t *testing.T) {
	a, b, c, d := maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0),
		maths.V(0, 0, 1)
	closed := surface{{a, c, b}, {a, b, d}, {b, c, d}, {c, a, d}}
	if open := openSkinEdges(closed); open != 0 {
		t.Fatalf("a closed skin has %d open edges", open)
	}
	if open := openSkinEdges(closed[1:]); open != 3 {
		t.Fatalf("a split skin has %d open edges, want 3", open)
	}
}
