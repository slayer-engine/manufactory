// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/submarines/architeuthis"
	"github.com/slayer-engine/scrith/maths"
)

// standsInTheWay names the parts of the ship's other rooms whose boxes come
// into a passage where people walk: a metre wide, from the sole to a tall man's
// hat, and so far each way along it. Every other room is moved so far to port.
func standsInTheWay(t *testing.T, passage string, long, port float64) []string {
	t.Helper()
	rooms, err := architeuthis.Rooms()
	if err != nil {
		t.Fatal(err)
	}
	var walk maths.Box
	for _, room := range rooms {
		if room.Kind == passage {
			at := vehicleVec(room.At)
			walk = maths.Box{Min: at.Add(maths.V(-.5, .05, -long)),
				Max: at.Add(maths.V(.5, 1.95, long))}
		}
	}
	if walk == (maths.Box{}) {
		t.Fatalf("%s isn't among her rooms", passage)
	}
	var found []string
	for _, room := range rooms {
		if room.Kind == passage {
			continue
		}
		at := maths.NewSubspace(vehicleVec(room.At).Add(maths.V(-port, 0, 0)),
			maths.Identity, 1)
		row := roomProfile(t, room.Kind)
		for _, item := range row.parts {
			if meets(walk, transformed(partBox(t, item), at)) &&
				faceIn(t, row, item, at, walk) {
				found = append(found, room.Kind+" "+item.spec.Name)
			}
		}
	}
	return found
}

// TestNoOtherRoomStandsInThePassages
//
//	tests: architeuthis.Rooms
//	behaviour: nothing of any other room comes into a passage of either deck
//	  where people walk, and rooms half a metre out of place would
//	ft:id=manufacture.architeuthis_passages.no_other_room_stands_in_them
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoOtherRoomStandsInThePassages(t *testing.T) {
	t.Parallel()
	for passage, long := range map[string]float64{
		"architeuthis-passage":       2.7,
		"architeuthis-after-passage": 3.1,
		"architeuthis-upper-passage": 7.0,
	} {
		for _, one := range standsInTheWay(t, passage, long, 0) {
			t.Errorf("%s stands in %s", one, passage)
		}
		if len(standsInTheWay(t, passage, long, .5)) == 0 {
			t.Errorf("rooms half a metre into %s were let through", passage)
		}
	}
}

// faceIn is whether any face of a part, where its room stands, comes into a
// box. The box of a round thing is mostly nothing, and says too much.
func faceIn(t *testing.T, row vehicleProfile, item vehiclePart,
	at maths.Subspace, walk maths.Box) bool {
	t.Helper()
	made, err := row.solidPart(item, nil)
	if err != nil {
		t.Fatalf("%s: %v", item.spec.Name, err)
	}
	return slices.ContainsFunc(made.Faces, func(face [3]maths.Vec) bool {
		low, high := facesSpan([][3]maths.Vec{{at.Out(face[0]),
			at.Out(face[1]), at.Out(face[2])}})
		return meets(walk, maths.Box{Min: low, Max: high})
	})
}
