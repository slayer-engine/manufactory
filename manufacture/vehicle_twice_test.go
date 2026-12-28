// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"context"
	"fmt"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
)

// drawnTwice is what the check says of a vehicle's parts. A room has thousands
// of parts and millions of faces, so only those are drawn whose boxes another
// part has as well.
func drawnTwice(t *testing.T, row Kind) []sassess.Finding {
	t.Helper()
	profile, err := vehicleProfileOf(row)
	if err != nil {
		t.Fatal(err)
	}
	alike := map[string][]int{}
	for i, item := range profile.parts {
		if item.spec.Shape == "trace" {
			continue // it is laid on another part, and has no box of its own
		}
		box := partBox(t, item)
		key := fmt.Sprintf("%.3f %.3f", box.Min.Add(box.Max), box.Max.Sub(box.Min))
		alike[key] = append(alike[key], i)
	}
	var refs []sassess.PartRef
	for _, group := range alike {
		if len(group) < 2 {
			continue
		}
		for _, i := range group {
			value, err := profile.solidPart(profile.parts[i], nil)
			if err != nil {
				t.Fatal(err)
			}
			refs = appendSolid(refs, fmt.Sprintf("%s#%d",
				profile.parts[i].spec.Name, i), value)
		}
	}
	if len(refs) == 0 {
		return nil
	}
	subject, err := massess.SubjectFromParts(row.name, refs)
	if err != nil {
		t.Fatal(err)
	}
	criterion, err := massess.TwiceCriterion()
	if err != nil {
		t.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// showingOf is what the showing check says of a profile's parts.
func showingOf(t *testing.T, profile vehicleProfile) []sassess.Finding {
	t.Helper()
	var refs []sassess.PartRef
	for i, item := range profile.parts {
		value, err := profile.solidPart(item, nil)
		if err != nil {
			t.Fatal(err)
		}
		refs = appendSolid(refs, fmt.Sprintf("%s#%d", item.spec.Name, i), value)
	}
	subject, err := massess.SubjectFromParts("some parts", refs)
	if err != nil {
		t.Fatal(err)
	}
	criterion, err := massess.ShowingCriterion()
	if err != nil {
		t.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// TestNothingAboardIsDrawnTwice
//
//	tests: assess.TwiceCriterion, KindNames, vehicleProfileOf
//	behaviour: no part of the ship or of a room in her lies exactly on another
//	ft:id=manufacture.vehicle_twice.nothing_aboard
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNothingAboardIsDrawnTwice(t *testing.T) {
	looked := 0
	for _, name := range KindNames() {
		if !strings.HasPrefix(name, "architeuthis") {
			continue
		}
		row, err := KindNamed(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := vehicleProfileOf(row); err != nil {
			continue // made in code, with no parts to name
		}
		looked++
		for _, one := range drawnTwice(t, row) {
			t.Errorf("%s: %s", name, one.Message)
		}
	}
	if looked == 0 {
		t.Error("nothing was looked at")
	}
}

// ringOfPosts is a vehicle with a ring of four posts, over so many degrees.
func ringOfPosts(t *testing.T, degrees int) Kind {
	t.Helper()
	row, err := ReadVehicleProfile("ring.yaml", []byte(fmt.Sprintf(`version: 1
name: ring
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - {name: base, shape: box, finish: dark, at: [0,0,0], size: [3,0.1,3]}
  - {name: post, shape: box, finish: dark, at: [1,0.5,0], size: [0.1,1,0.1], around: {count: 4, axis: y, centre: [0,0,0], from-deg: 0, to-deg: %d}}
`, degrees)))
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// TestARingThatClosesOnItselfIsDrawnTwice
//
//	tests: assess.TwiceCriterion, AssessVehicle
//	behaviour: four posts from 0 to 360 degrees have the last on the first, and
//	a vehicle's assessment says so; four from 0 to 270 have not
//	anti-test of: TestNothingAboardIsDrawnTwice
//	ft:id=manufacture.vehicle_twice.a_ring_that_closes
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestARingThatClosesOnItselfIsDrawnTwice(t *testing.T) {
	closed := found(t, ringOfPosts(t, 360), massess.CodePartTwice)
	if len(closed) != 1 || !strings.Contains(closed[0].Hint, "0 to 360") {
		t.Errorf("found %v, want the last post on the first", closed)
	}
	if len(drawnTwice(t, ringOfPosts(t, 360))) != 1 {
		t.Error("the quick look misses it")
	}
	for _, one := range found(t, ringOfPosts(t, 270), massess.CodePartTwice) {
		t.Error(one.Message)
	}
}
