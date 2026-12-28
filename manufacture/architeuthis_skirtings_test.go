// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"slices"
	"testing"
)

// skirted is a room whose panelling has skirtings: how high its sole is, in its
// own metres, and what the names of its panelled walls begin with.
type skirted struct {
	room  string
	sole  float64
	walls []string
}

// skirtedRooms are the rooms where dogs run by a panelled wall.
func skirtedRooms() []skirted {
	return []skirted{
		{upperPassage, 0, []string{"port/dado", "stbd/dado", "lobby/dado",
			"lobby/aft-dado"}},
		{"architeuthis-passage", 0, []string{"port/dado", "star/dado"}},
		{"architeuthis-saloon", 0, []string{"aft/wall", "fore/wall",
			"banquette/plinth", "sideboard/front", "counter/front",
			"counter/back", "dresser/base"}},
		{libraryRoom, 0, []string{"organ/base", "fore/panel", "sill/panel"}},
		{galleryRoom, -1.79, []string{"fore/low", "dive/low",
			"dive/back-low"}},
	}
}

// bareFeet are the pieces of a room's panelling that reach its sole and have no
// skirting before them, when one skirting is taken away.
func bareFeet(t *testing.T, of skirted, without string) (bare []string) {
	t.Helper()
	const (
		foot = .10  // a piece that starts under this reaches the sole
		near = .06  // how far before a piece its skirting may stand
		port = -4.6 // what is outboard of this is behind a lining
		hull = 5.0  // and of this, to starboard, behind her plates
	)
	profile := roomProfile(t, of.room)
	skirts := roomParts(profile, "skirt/")
	for _, item := range roomParts(profile, of.walls...) {
		box := partBox(t, item)
		from, to := max(box.Min.X, port), min(box.Max.X, hull)
		if box.Min.Y > of.sole+foot || from >= to {
			continue
		}
		if !slices.ContainsFunc(skirts, func(skirt vehiclePart) bool {
			by := partBox(t, skirt)
			return skirt.spec.Name != without &&
				by.Min.X-near <= from && to <= by.Max.X+near &&
				by.Min.Z-near <= box.Min.Z && box.Max.Z <= by.Max.Z+near
		}) {
			bare = append(bare, item.spec.Name)
		}
	}
	return bare
}

// TestPanelledWallsHaveSkirtings
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: every piece of panelling that reaches the sole has a skirting
//	  before it, which is what a dog sees most of; with any one of those walls'
//	  skirtings taken away some would show their feet
//	ft:id=manufacture.architeuthis_skirtings.panelled_walls_have_them
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestPanelledWallsHaveSkirtings(t *testing.T) {
	for _, of := range skirtedRooms() {
		if bare := bareFeet(t, of, ""); len(bare) > 0 {
			t.Errorf("%s: these show their feet: %v", of.room, bare)
		}
		for _, skirt := range roomParts(roomProfile(t, of.room), "skirt/") {
			name := skirt.spec.Name
			if name == "skirt/counter-end" { // a plain board stands behind it
				continue
			}
			if len(bareFeet(t, of, name)) == 0 {
				t.Errorf("%s: nothing showed without %s", of.room, name)
			}
		}
	}
}
