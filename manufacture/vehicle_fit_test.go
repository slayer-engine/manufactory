// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// TestVehicleTruckCrankAndWristSeatsStayMated
//
//	tests: VehicleNamed, vehicleProfileOf
//	behaviour: six truck engines keep rods seated on crankpins and wrist pins, V8 rods side by side
//	ft:id=manufacture.vehicle_fit.vehicle_truck_crank_and_wrist_seats_stay_mated
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestVehicleTruckCrankAndWristSeatsStayMated(t *testing.T) {
	for kind, cylinders := range map[string]int{"hemtt": 6, "kamaz": 8, "unimog": 4, "tatra": 8, "scania-r": 6, "daf-xf": 6} {
		t.Run(kind, func(t *testing.T) {
			model, err := VehicleNamed(kind)
			if err != nil {
				t.Fatal(err)
			}
			profile, err := vehicleProfileOf(model)
			if err != nil || len(profile.bays) != 1 {
				t.Fatalf("expected one truck bay, got %d, error %v", len(profile.bays), err)
			}
			parts := make(map[string]mechanismPart)
			for _, part := range profile.bays[0].model.parts {
				parts[part.path] = part
			}
			throws := cylinders
			if cylinders == 8 {
				throws = 4
			}
			const tolerance = 2e-6
			for index := range cylinders {
				root := fmt.Sprintf("cranktrain/cylinder-%d", index+1)
				big := parts[root+"/connecting-rod/big-end"]
				little := parts[root+"/connecting-rod/small-end"]
				wrist := parts[root+"/piston/wrist-pin"]
				pin := parts[fmt.Sprintf("cranktrain/shaft/crank-pin-%d", index%throws+1)]
				if big.motion == nil || little.motion == nil || wrist.motion == nil || pin.motion == nil {
					t.Fatal("missing display linkage at", root)
				}
				for _, at := range []time.Duration{-337 * time.Millisecond, 0, 173 * time.Millisecond} {
					a, b := pin.motion.At(at), big.motion.At(at)
					offset := b.Origin.Sub(a.Origin)
					axial := offset.Dot(a.Orientation.Z)
					axis := math.Abs(a.Orientation.Z.Dot(b.Orientation.Z))
					if math.Abs(1-axis) > tolerance || offset.Sub(a.Orientation.Z.Scale(axial)).Len() > tolerance ||
						math.Abs(axial)+big.solid.Length/2 > pin.solid.Length/2 || big.solid.Bore <= pin.solid.Radius {
						t.Fatalf("%s crankpin disengaged at %v", root, at)
					}
					c, d := little.motion.At(at), wrist.motion.At(at)
					if !c.Origin.Near(d.Origin, tolerance) || math.Abs(1-math.Abs(c.Orientation.Z.Dot(d.Orientation.Z))) > tolerance ||
						little.solid.Bore <= wrist.solid.Radius {
						t.Fatalf("%s wrist pin disengaged at %v", root, at)
					}
				}
			}
			if cylinders == 8 {
				for station := 1; station <= throws; station++ {
					left := parts[fmt.Sprintf("cranktrain/cylinder-%d/connecting-rod/big-end", station)]
					right := parts[fmt.Sprintf("cranktrain/cylinder-%d/connecting-rod/big-end", station+throws)]
					space := math.Abs(left.motion.At(0).Origin.Z - right.motion.At(0).Origin.Z)
					if space <= (left.solid.Length+right.solid.Length)/2 {
						t.Fatalf("both rods claim the same seat at throw %d", station)
					}
				}
			}
		})
	}
}

// detailedVehicleParts is the fewest exterior parts a stock vehicle has.
const detailedVehicleParts = 200

// simpleVehicleParts lists the vehicles that are simple instruments by
// design and so sit under the detailed floor. Each gives its own floor.
var simpleVehicleParts = map[string]int{
	// side-scan-sonar is a towed fish: a body, an array and fins.
	"side-scan-sonar": 50,
	// The three-seat submersible has one acrylic sphere, an aft collar,
	// skids, thrusters and lights. Its guest is checked separately below.
	"triton-7500-3": 30,
}

// TestVehicleInstalledProfilesStageCheckedGuests
//
//	tests: VehicleInstallations, VehicleAssembly, VehicleNamed
//	behaviour: every installed power unit stages as a checked guest inside its vehicle
//	ft:id=manufacture.vehicle.vehicle_installed_profiles_stage_checked_guests
//	ft:role=correctness
//	ft:inputs=seeded-rng:1
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-11-30
func TestVehicleInstalledProfilesStageCheckedGuests(t *testing.T) {
	t.Parallel()
	// A vehicle that declares no power units must stage no installation;
	// it has no guest to check. The anchors keep a skip-everything
	// mistake from passing.
	anchors := map[string]bool{"f-14": false, "f-15": false, "x-1": false, "alvin": false}
	for name := range vehicleRows() {
		t.Run(name, func(t *testing.T) {
			vehicle, err := VehicleNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			fits, err := VehicleInstallations(vehicle)
			if err != nil {
				t.Fatal(err)
			}
			if name == "tomahawk-display" {
				if len(fits) != 0 {
					t.Fatal("exterior display unexpectedly has an installation")
				}
				return
			}
			units, _ := VehiclePowerUnits(vehicle)
			if len(units) == 0 {
				if len(fits) != 0 {
					t.Fatalf("installations %+v for no power units", fits)
				}
				return
			}
			if len(units) != 1 || len(fits) != units[0].Count {
				t.Fatalf("installations %+v for power units %+v", fits, units)
			}
			if _, ok := anchors[name]; ok {
				anchors[name] = true
			}
			for _, fit := range fits {
				if fit.Guest != units[0].Kind || fit.Fit.HasViolation() || !containsVehicleBounds(fit.Cavity, fit.Swept) {
					t.Fatalf("invalid installation %+v", fit)
				}
			}
			exterior, err := Make(vehicle, Sow(1))
			floor := detailedVehicleParts
			if least, simple := simpleVehicleParts[name]; simple {
				floor = least
			}
			if err != nil || exterior.PartCount() < floor {
				t.Fatalf("exterior has %d parts, error %v", exterior.PartCount(), err)
			}
			installed, err := VehicleAssembly(vehicle)
			if err != nil {
				t.Fatal(err)
			}
			made, err := Make(installed, Sow(1))
			if err != nil {
				t.Fatal(err)
			}
			parts, err := made.Things(maths.Local())
			if err != nil {
				t.Fatal(err)
			}
			for _, piece := range parts {
				for _, at := range []time.Duration{-317 * time.Millisecond, 0, 177 * time.Millisecond} {
					if !containsVehicleBounds(made.Bounds(), transformed(piece.Shape.Bounds(), piece.At(at))) {
						t.Fatalf("installed geometry leaves declared extent at %v", at)
					}
				}
			}
		})
	}
	for name, seen := range anchors {
		if !seen {
			t.Errorf("anchor vehicle %s was not exercised", name)
		}
	}
}

// TestVehicleInstalledBayRejectsInvalidFit
//
//	tests: ReadVehicleProfile, vehicleProfileOf, VehicleMount
//	behaviour: a bay whose guest won't fit, mount or share the space is refused with the reason
//	ft:id=manufacture.vehicle_fit.vehicle_installed_bay_rejects_invalid_fit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestVehicleInstalledBayRejectsInvalidFit(t *testing.T) {
	const raw = `version: 1
name: mount-control
mounts:
  bench: {at: [0.5,0.7,0.1], turn-deg: [0,30,0]}
power-units:
  - {kind: mercedes-om934-display, count: 2}
bays:
  - {name: engine, host-mount: bench, guest: mercedes-om934-display, guest-mount: case-datum, min: [-0.8,-0.5,-0.7], max: [0.8,0.8,0.7], wall: 0.04, clearance: 0.04}
parts:
  - {name: plinth, shape: box, size: [0.3,0.1,0.3]}
`
	good, err := ReadVehicleProfile("bench", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	row, _ := vehicleProfileOf(good)
	bay := row.bays[0]
	mate, _ := VehicleMount(good, "bench")
	if !bay.guest.Origin.Near(mate.Origin, 1e-12) || !bay.guest.Orientation.Z.Near(mate.Orientation.Z, 1e-12) {
		t.Fatal("installed guest lost the rotated host datum")
	}
	for _, bad := range []struct{ from, to, problem string }{
		{"min: [-0.8,-0.5,-0.7]", "min: [-0.1,-0.5,-0.7]", "swept clearance"},
		{"guest-mount: case-datum", "guest-mount: crank-output", "moves or is not rigid"},
		{"guest-mount: case-datum", "guest-mount: absent", "does not export mount"},
		{"clearance: 0.04}", "clearance: 0.04, omit: [missing]}", "omitted guest components"},
	} {
		_, err := ReadVehicleProfile("bench", []byte(strings.Replace(raw, bad.from, bad.to, 1)))
		if err == nil || !strings.Contains(err.Error(), bad.problem) {
			t.Fatalf("expected %q, got %v", bad.problem, err)
		}
	}
	_, entries, _ := strings.Cut(raw, "\nbays:\n")
	first, _, _ := strings.Cut(entries, "\n")
	duplicate := strings.Replace(raw, "\nparts:", "\n"+first+"\nparts:", 1)
	_, err = ReadVehicleProfile("bench", []byte(duplicate))
	if err == nil || !strings.Contains(err.Error(), "duplicate bay or claimed seat") {
		t.Fatalf("duplicate seat: %v", err)
	}
	nearby := strings.Replace(raw, "\npower-units:", "\n  neighbour: {at: [0.51,0.7,0.1]}\npower-units:", 1)
	second := strings.NewReplacer("name: engine", "name: second", "host-mount: bench", "host-mount: neighbour").Replace(first)
	overlap := strings.Replace(nearby, "\nparts:", "\n"+second+"\nparts:", 1)
	_, err = ReadVehicleProfile("bench", []byte(overlap))
	if err == nil || !strings.Contains(err.Error(), "swept volume overlaps") {
		t.Fatalf("overlapping guests: %v", err)
	}
}
