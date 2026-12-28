// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"slices"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// ownThing are the library's things that stand on the sole by themselves, each
// by the first word of its parts' names. A tray is on its ottoman.
var ownThing = map[string]string{"sofa": "sofa", "ottoman": "ottoman",
	"tray": "ottoman", "chair": "chair", "lamp": "lamp", "globe": "globe",
	"gramophone": "gramophone", "dogs": "dogs", "tree": "tree",
	"stool": "stool", "keys": "organ", "organ": "organ", "ladder": "books",
	"steps": "steps", "stair": "stair", "books": "books", "sill": "books"}

// closeBox is the box of a part's own triangles, where it stands: closer than
// the box it is checked by, which a turned part's is not.
func closeBox(t *testing.T, room vehicleProfile, item vehiclePart) maths.Box {
	t.Helper()
	value, err := room.solidPart(item, nil)
	if err != nil {
		t.Fatal(err)
	}
	return appendSolid(nil, item.spec.Name, value)[0].Bounds
}

// collisions are the pairs of things that stand in one another. A box is asked
// first, and only where two meet are the triangles.
func collisions(t *testing.T, room vehicleProfile) map[string]bool {
	t.Helper()
	type piece struct {
		name, thing string
		box         maths.Box
		item        vehiclePart
	}
	var all []piece
	for _, item := range room.parts {
		family, _, _ := strings.Cut(item.spec.Name, "/")
		if thing := ownThing[family]; thing != "" &&
			item.spec.Name != "tree/lemon" {
			all = append(all, piece{item.spec.Name, thing,
				partBox(t, item), item})
		}
	}
	met := map[string]bool{}
	for i, one := range all {
		for _, other := range all[:i] {
			if one.thing == other.thing ||
				!vehicleBoxesOverlap(one.box, other.box) ||
				!vehicleBoxesOverlap(closeBox(t, room, one.item),
					closeBox(t, room, other.item)) {
				continue
			}
			met[one.name+" and "+other.name] = true
		}
	}
	return met
}

// TestNoFurnitureStandsInOther
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: sofa, ottoman, chair, lamp, globe, gramophone, dogs' beds, tree,
//	organ, ladders and shelves all stand clear of one another
//	ft:id=manufacture.architeuthis_library_furniture.stands_clear
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoFurnitureStandsInOther(t *testing.T) {
	for pair := range collisions(t, roomProfile(t, libraryRoom)) {
		t.Errorf("%s stand in one another", pair)
	}
}

// TestAChairPushedAgainstTheLampIsSeen
//
//	tests: collisions
//	behaviour: the lamp moved 45 cm into the chair is told
//	anti-test of: TestNoFurnitureStandsInOther
//	ft:id=manufacture.architeuthis_library_furniture.a_lamp_in_the_chair
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAChairPushedAgainstTheLampIsSeen(t *testing.T) {
	room := roomProfile(t, libraryRoom)
	room.parts = slices.Clone(room.parts)
	for i := range room.parts {
		if strings.HasPrefix(room.parts[i].spec.Name, "lamp/") {
			room.parts[i].frame.Origin.X += .45
			room.parts[i].frame.Origin.Z += .30
		}
	}
	if len(collisions(t, room)) == 0 {
		t.Error("a lamp in a chair is let through")
	}
}

// TestTheDogsFitTheirBeds
//
//	tests: CanidProfiles.NewFarCanid, vehicleProfileOf
//	behaviour: the bigger of the small dogs aboard, curled up, lies inside the
//	ring of either bed, and steps over the front of it: it is no higher than a
//	third of him to the tips of his ears
//	ft:id=manufacture.architeuthis_library_furniture.the_dogs_fit
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a-ceiling
//	added: 2026-12-24
func TestTheDogsFitTheirBeds(t *testing.T) {
	beds := roomParts(roomProfile(t, libraryRoom), "dogs/bed")
	if len(beds) != 2 {
		t.Fatalf("%d beds for two dogs", len(beds))
	}
	// The seed a scene gives him, and the least he stands, which
	// TestADogIsMadeFromItsBook keeps him to.
	const seed, stands = 7, .42
	row, err := canidBook(t).NewFarCanid("miniature-pinscher-black", "curled")
	if err != nil {
		t.Fatal(err)
	}
	made, err := row.how.made(sow(seed))
	if err != nil {
		t.Fatal(err)
	}
	curled := made.extent.Max.Sub(made.extent.Min)
	for _, item := range beds {
		bed := item.spec
		wide := bed.Size[0] - 2*bed.DogBed.Ring
		deep := bed.Size[2] - 2*bed.DogBed.Ring
		front := bed.Size[1] * bed.DogBed.Front
		t.Logf("he is %.2f by %.2f m curled; %s is %.2f by %.2f inside, "+
			"%.2f high in front", curled.X, curled.Z, bed.Name, wide, deep, front)
		if curled.X > wide || curled.Z > deep || front > stands/3 {
			t.Errorf("he does not fit %s", bed.Name)
		}
	}
}

// TestTheEasyChairIsTheOneInTheCabin
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: the library's chair has the shells of the cabin's, size for size
//	and ply for ply, on the same places, and its leather is redder than it is
//	any other colour
//	ft:id=manufacture.architeuthis_library_furniture.the_same_chair
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=two-files-agree
//	added: 2026-12-24
func TestTheEasyChairIsTheOneInTheCabin(t *testing.T) {
	library := roomProfile(t, libraryRoom)
	cabin := roomProfile(t, "architeuthis-lounge-chair")
	stands := roomParts(library, "chair/post")[0].frame
	for here, there := range map[string]string{"chair/seat": "seat/shell",
		"chair/back": "back/shell", "chair/head": "head/shell",
		"chair/stool": "stool/shell"} {
		var one, other vehiclePart
		for _, item := range roomParts(library, here) {
			if item.spec.Name == here {
				one = item
			}
		}
		other = roomParts(cabin, there)[0]
		if one.spec.Size != other.spec.Size ||
			one.spec.Ply.Curl != other.spec.Ply.Curl ||
			one.spec.Ply.Pad.Thick != other.spec.Ply.Pad.Thick {
			t.Errorf("%s is not the size of %s", here, there)
		}
		at := stands.In(one.frame.Origin)
		if off := at.Sub(other.frame.Origin).Len(); off > 1e-9 {
			t.Errorf("%s is %.3f m from where it is in the cabin's", here, off)
		}
		dye := one.spec.Ply.Pad.Colour
		if dye[0] < 5*max(dye[1], dye[2]) {
			t.Errorf("%s is %v, which is not oxblood", here, dye)
		}
	}
}

// TestTheSofaLeansBack
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: a seat cushion looks straight up; a back cushion looks into the
//	room and a little up, on both sides of the sofa's square
//	ft:id=manufacture.architeuthis_library_furniture.the_sofa_leans_back
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a-direction
//	added: 2026-12-24
func TestTheSofaLeansBack(t *testing.T) {
	const tilt = .17 // of the way up that ten degrees looks
	aft, port := maths.V(0, 0, -1), maths.V(1, 0, 0)
	ways := map[string]maths.Vec{"sofa/back": aft, "sofa/back-corner": aft,
		"sofa/back-port": port, "sofa/back-return": port}
	for _, item := range roomParts(roomProfile(t, libraryRoom), "sofa/") {
		looks := item.frame.Orientation.Out(maths.V(0, 0, 1))
		if strings.HasPrefix(item.spec.Name, "sofa/seat") && looks.Y < .999 {
			t.Errorf("%s looks %.2f", item.spec.Name, looks)
		}
		way, is := ways[item.spec.Name]
		if is && (looks.Dot(way) < .97 || looks.Y < tilt-.01 ||
			looks.Y > tilt+.01) {
			t.Errorf("%s looks %.2f", item.spec.Name, looks)
		}
	}
}

// TestTheRugsLieFlatAndApart
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: the library's two rugs lie clear of one another, of the tree's tub
//	and of the stair, and are inside the walls
//	ft:id=manufacture.architeuthis_library_furniture.the_rugs
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=TestARugPushedAftLiesOnAnother
//	added: 2026-12-24
func TestTheRugsLieFlatAndApart(t *testing.T) {
	room := roomProfile(t, libraryRoom)
	rugs := roomParts(room, "rug/")
	if len(rugs) != 2 {
		t.Fatalf("%d rugs, want 2", len(rugs))
	}
	fixed := roomParts(room, "tree/tub", "stair/spiral", "books/low",
		"stool/leg", "organ/base")
	for i, rug := range rugs {
		box := partBox(t, rug)
		for _, other := range append(rugs[:i:i], fixed...) {
			if sameFloor(box, partBox(t, other)) {
				t.Errorf("%s lies under %s", rug.spec.Name, other.spec.Name)
			}
		}
	}
}

// TestTheLibraryIsAssessed
//
//	tests: assess.ShowingCriterion, vehicleProfileOf
//	behaviour: of the new furniture nothing floats, is hidden, or is drawn twice
//	ft:id=manufacture.architeuthis_library_furniture.assessed
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=TestAFloatingScrewIsFound
//	added: 2026-12-24
func TestTheLibraryIsAssessed(t *testing.T) {
	t.Parallel()
	room := roomProfile(t, libraryRoom)
	kept := room.parts[:0:0]
	for _, item := range room.parts {
		family, _, _ := strings.Cut(item.spec.Name, "/")
		switch family {
		case "sofa", "ottoman", "tray", "chair", "lamp", "dogs", "rug":
			kept = append(kept, item)
		case "sole":
			kept = append(kept, item)
		}
	}
	room.parts = kept
	// what is rightly out of sight: a shadow gap, a book's leaves, the plate
	// under a stool, and glides that stand in the pile of a rug
	hidden := []string{"ottoman/gap", "tray/pages", "chair/stool-plate",
		"chair/glide", "chair/stool-glide"}
	for _, one := range showingOf(t, room) {
		name, _, _ := strings.Cut(one.PartPath, "#")
		if one.Code == massess.CodePartFloating ||
			one.Code == massess.CodePartTwice ||
			one.Code == massess.CodePartBuried && !slices.Contains(hidden, name) {
			t.Errorf("%s", one.Message)
		}
	}
}
