// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// oceanRacer is Comanche's parts by name, in a pose and a variant. Of a
// mirrored part it is the starboard one.
func oceanRacer(t *testing.T, pose, variant string) map[string]vehiclePart {
	t.Helper()
	spec, err := builtinSpec("comanche-100")
	if err != nil {
		t.Fatal(err)
	}
	spec, err = spec.posed(pose, variant)
	if err != nil {
		t.Fatal(err)
	}
	made, err := spec.compile()
	if err != nil {
		t.Fatal(err)
	}
	parts := map[string]vehiclePart{}
	for _, item := range made.parts {
		if _, there := parts[item.spec.Name]; !there {
			parts[item.spec.Name] = item
		}
	}
	return parts
}

// bulbFoot is the lowest place of the keel's bulb and where its middle is.
func bulbFoot(parts map[string]vehiclePart) (low float64, middle maths.Vec) {
	bulb := parts["keel/bulb"]
	low = math.Inf(1)
	for _, row := range bulb.spec.Sections {
		low = min(low, bulb.frame.Out(maths.V(0, row[2], row[0])).Y)
	}
	return low, bulb.frame.Out(maths.V(0, 0, 0))
}

// wetArea is how much of a ring lies under the waterline, y nought.
func wetArea(ring []maths.Vec) float64 {
	twice := 0.0
	for i, p := range ring {
		q := ring[(i+1)%len(ring)]
		if p.Y >= 0 && q.Y >= 0 {
			continue
		}
		if p.Y > 0 {
			p = p.Add(q.Sub(p).Scale(p.Y / (p.Y - q.Y)))
		}
		if q.Y > 0 {
			q = q.Add(p.Sub(q).Scale(q.Y / (q.Y - p.Y)))
		}
		// each edge with the strip between it and the waterline
		twice += (p.X - q.X) * (p.Y + q.Y)
	}
	return math.Abs(twice) / 2
}

// TestComancheHasHerPublishedSize
//
//	tests: builtinSpec, railSheet
//	behaviour: she is 30.48 long, 7.85 wide and 6.80 deep, and her mast ends
//	between the 47 and the 48 metres her designers give
//	ft:id=manufacture.comanche_100.published_size
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestComancheHasHerPublishedSize(t *testing.T) {
	const near = .02
	parts := oceanRacer(t, "", "")
	hull := enclosing(railBounds(railSheet(parts["hull/topsides"].spec.Rails)),
		railBounds(railSheet(parts["hull/bottom"].spec.Rails)))
	low, _ := bulbFoot(parts)
	for name, one := range map[string][2]float64{
		"length":  {hull.Max.Z - hull.Min.Z, 30.48},
		"beam":    {hull.Max.X - hull.Min.X, 7.85},
		"draught": {-low, 6.80},
	} {
		if math.Abs(one[0]-one[1]) > near {
			t.Errorf("%s is %.3f, published %.3f", name, one[0], one[1])
		}
	}
	mast := parts["mast/tube"]
	last := mast.spec.Sections[len(mast.spec.Sections)-1]
	if top := mast.frame.Out(maths.V(0, 0, last[0])).Y; top < 47 || top > 48 {
		t.Errorf("the mast ends %.2f over the water, want 47 to 48", top)
	}
}

// TestComancheFloatsAtHerWeight
//
//	tests: builtinSpec, railSheet
//	behaviour: the hull under the waterline holds 27.5 to 30.5 cubic metres:
//	31 tonnes in sea water, less what the keel, boards and rudders push aside
//	ft:id=manufacture.comanche_100.floats_at_her_weight
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestComancheFloatsAtHerWeight(t *testing.T) {
	made := railSheet(oceanRacer(t, "", "")["hull/bottom"].spec.Rails)
	held := 0.0
	for k := 1; k < len(made.rings); k++ {
		before, after := made.rings[k-1], made.rings[k]
		held += (wetArea(before) + wetArea(after)) / 2 *
			(after[0].Z - before[0].Z)
	}
	if held < 27.5 || held > 30.5 {
		t.Errorf("the hull pushes aside %.1f cubic metres, want 27.5 to 30.5",
			held)
	}
}

// TestComancheIsNotAnOrdinaryYacht
//
//	tests: builtinSpec, railSheet
//	behaviour: she is widest well aft and nearly as wide at the transom; the
//	mast stands behind the middle of her, and the boom reaches past the stern
//	anti-test of: TestComancheHasHerPublishedSize
//	ft:id=manufacture.comanche_100.not_an_ordinary_yacht
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestComancheIsNotAnOrdinaryYacht(t *testing.T) {
	parts := oceanRacer(t, "", "")
	made := railSheet(parts["hull/topsides"].spec.Rails)
	half := func(ring []maths.Vec) (wide float64) {
		for _, p := range ring {
			wide = max(wide, p.X)
		}
		return wide
	}
	widest, at := 0.0, 0.0
	for _, ring := range made.rings {
		if wide := half(ring); wide > widest {
			widest, at = wide, ring[0].Z
		}
	}
	stern := made.rings[len(made.rings)-1]
	if at < 3 {
		t.Errorf("widest at z %.2f, want well aft of the middle", at)
	}
	if share := half(stern) / widest; share < .95 {
		t.Errorf("the transom is %.2f of the beam, want 0.95", share)
	}
	if step := parts["mast/tube"].frame.Origin.Z; step <= 0 {
		t.Errorf("the mast stands at z %.2f, before the middle", step)
	}
	boom := parts["boom/tube"].spec.Sections
	if end := boom[len(boom)-1][0]; end <= stern[0].Z {
		t.Errorf("the boom ends at z %.2f, short of the stern", end)
	}
}

// TestComancheReachesUnderSail
//
//	tests: builtinSpec, vehicleSpec.posed
//	behaviour: reaching, the bulb swings 35 degrees about its hinge, up to
//	windward; under sail every clew is to leeward; the two do not disturb
//	each other, and upright with bare poles she has no sail
//	ft:id=manufacture.comanche_100.reaches_under_sail
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=holds its own negative case
//	added: 2026-12-23
func TestComancheReachesUnderSail(t *testing.T) {
	const near = .002 // radians
	bare, sailing := oceanRacer(t, "", ""),
		oceanRacer(t, "reaching", "under-sail")
	hinge := sailing["hull/bottom"].frame.Origin
	hinge.Y = -.50
	_, down := bulbFoot(bare)
	_, up := bulbFoot(sailing)
	arm, swung := down.Sub(hinge), up.Sub(hinge)
	arm.Z, swung.Z = 0, 0
	if turned := math.Acos(arm.Unit().Dot(swung.Unit())); math.Abs(turned-
		35*math.Pi/180) > near || swung.X >= 0 {
		t.Errorf("the keel swings %.3f radians to x %.2f, want 0.611 to port",
			turned, swung.X)
	}
	if math.Abs(arm.Len()-swung.Len()) > near {
		t.Errorf("the bulb is %.3f from its hinge, and %.3f when swung",
			arm.Len(), swung.Len())
	}
	kite := oceanRacer(t, "full-send", "under-spinnaker")["sail/spinnaker"]
	if kite.spec.Sail == nil || kite.spec.Sail.Flown == nil ||
		kite.spec.Sail.Flown.Area != 1100 {
		t.Error("her largest sail is not the published 1100 square metres")
	}
	for _, name := range []string{"sail/main", "sail/jib", "sail/staysail"} {
		if _, there := bare[name]; there {
			t.Errorf("%s is set on bare poles", name)
		}
		sail, there := sailing[name]
		if !there || sail.spec.Sail.Clew[0] <= 1 {
			t.Errorf("%s has no clew to leeward", name)
		}
	}
}
