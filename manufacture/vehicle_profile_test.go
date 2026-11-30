package manufacture

import (
	"math"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

func TestVehicleProfileStockStagesWithinBounds(t *testing.T) {
	for name := range vehicleRows() {
		t.Run(name, func(t *testing.T) {
			row, err := KindNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			extent, err := ExtentOf(row, Sow(1))
			if err != nil {
				t.Fatal(err)
			}
			made, err := Make(row, Sow(1))
			if err != nil {
				t.Fatal(err)
			}
			parts, err := made.Things(maths.Local())
			if err != nil || len(parts) == 0 {
				t.Fatalf("native parts: %d, error: %v", len(parts), err)
			}
			for _, at := range []time.Duration{0, 173 * time.Millisecond, -337 * time.Millisecond} {
				for i, part := range parts {
					bounds := transformed(part.Shape.Bounds(), part.At(at))
					if !containsVehicleBounds(extent, bounds) {
						t.Errorf("part %d at %v: bounds %+v leave %+v", i, at, bounds, extent)
					}
				}
			}
		})
	}
}

func containsVehicleBounds(outer, inner maths.Box) bool {
	const padding = 1e-7
	return inner.Min.X >= outer.Min.X-padding && inner.Min.Y >= outer.Min.Y-padding && inner.Min.Z >= outer.Min.Z-padding &&
		inner.Max.X <= outer.Max.X+padding && inner.Max.Y <= outer.Max.Y+padding && inner.Max.Z <= outer.Max.Z+padding
}

func TestVehicleProfileMountsAndCounterRotation(t *testing.T) {
	row, err := KindNamed("ka-50")
	if err != nil {
		t.Fatal(err)
	}
	made, err := Make(row, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	host := maths.NewSubspace(maths.V(6, 2, 4), maths.Rotation(maths.YAxis, math.Pi/7), 1)
	parts, err := made.Things(host)
	if err != nil {
		t.Fatal(err)
	}
	for mount, expected := range map[string]float64{"rotors/lower": .43, "rotors/upper": -.43} {
		frame, err := VehicleMount(row, mount)
		if err != nil {
			t.Fatal(err)
		}
		wantOrigin := host.Out(frame.Origin)
		matches := 0
		const timeStep = 180 * time.Millisecond
		for _, part := range parts {
			start := part.At(0)
			if !start.Origin.Near(wantOrigin, 1e-8) {
				continue
			}
			matches++
			for _, at := range []time.Duration{timeStep, -timeStep, timeStep} {
				pose := part.At(at)
				want := maths.Rotation(maths.YAxis, fullTurn*expected*at.Seconds()).Out(start.Orientation.Out(maths.XAxis))
				if !pose.Origin.Near(wantOrigin, 1e-8) || !pose.Orientation.Out(maths.XAxis).Near(want, 1e-8) {
					t.Errorf("%s does not sample expected rotation at %v", mount, at)
				}
			}
		}
		if matches == 0 {
			t.Errorf("%s has no staged geometry", mount)
		}
	}
}

func TestVehicleProfileMountsStockGadget(t *testing.T) {
	raw := []byte(`version: 1
name: installation-fixture
mounts:
  engine: {at: [0.5, 1.8, 0], turn-deg: [0, 90, 0]}
parts:
  - {name: power, shape: stock, stock: wide-v12-assembled-engine, mount: engine}
`)
	row, err := ReadVehicleProfile("fixture.yaml", raw)
	if err != nil {
		t.Fatal(err)
	}
	made, err := Make(row, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	parts, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range parts {
		if !part.At(0).Orientation.Out(maths.XAxis).Near(part.At(225*time.Millisecond).Orientation.Out(maths.XAxis), 1e-8) {
			return
		}
	}
	t.Fatal("installed gadget lost its timed motion")
}
