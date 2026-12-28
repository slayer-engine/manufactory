package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

func testBookcase() vehiclePartSpec {
	return vehiclePartSpec{Name: "case", Shape: "bookcase", Size: [3]float64{2, 1.5, .25}, Seed: 11,
		Bookcase: &vehicleBookcase{Pitch: .30, Thick: .024, Plinth: .06}}
}

// TestACaseIsFull: books stand close from end to end of every shelf, so there
// are about as many as the shelves' length over a book's thickness.
//
//	tests: vehiclePartSpec.shelves, vehiclePartSpec.books
//	behaviour: books stand close on every shelf, about one for each book's thickness of shelf
//	added: 2026-12-23
func TestACaseIsFull(t *testing.T) {
	spec := testBookcase()
	long := 0.
	for _, room := range spec.shelves() {
		long += room.to - room.from
	}
	count := spec.books(newBookBindings()).count
	t.Logf("%d books on %.1f m of shelf", count, long)
	if each := long / float64(count); each < .018 || each > .034 {
		t.Errorf("a book takes %.0f mm of shelf", each*1000)
	}
}

// TestThickerBooksAreFewer is the anti-test: the count comes from the books.
//
//	tests: vehiclePartSpec.books
//	behaviour: books twice as thick give far fewer of them in the same case
//	added: 2026-12-23
func TestThickerBooksAreFewer(t *testing.T) {
	thin, thick := testBookcase(), testBookcase()
	thick.Bookcase.Thick = .048
	kept := newBookBindings()
	if a, b := thin.books(kept).count, thick.books(kept).count; b*3 > a*2 {
		t.Errorf("%d thin books and %d of twice the thickness", a, b)
	}
}

// TestShelvesStopAtTheHull: under a hull no corner of a shelf is outside it.
//
//	tests: vehiclePartSpec.shelves
//	behaviour: under a hull no shelf corner reaches outside it, and the top shelf is the shorter
//	added: 2026-12-23
func TestShelvesStopAtTheHull(t *testing.T) {
	spec := testBookcase()
	spec.Size = [3]float64{9.8, 3.4, .25}
	spec.Bookcase.Under.Middle, spec.Bookcase.Under.Radius = [2]float64{0, -1.96}, 5.25
	rooms := spec.shelves()
	for _, room := range rooms {
		if r := math.Hypot(room.to, room.y+spec.Bookcase.Pitch+1.96); r > 5.2501 {
			t.Errorf("the shelf at %.2f m reaches %.3f m from the hull's middle", room.y, r)
		}
	}
	if low, high := rooms[0], rooms[len(rooms)-1]; high.to >= low.to {
		t.Errorf("the top shelf is %.2f m to a side and the bottom one %.2f", high.to, low.to)
	}
}

// TestACaseInTheOpenIsSquare is the anti-test: with no hull they are all as long.
//
//	tests: vehiclePartSpec.shelves
//	behaviour: with no hull over it every shelf runs the whole width of the case
//	added: 2026-12-23
func TestACaseInTheOpenIsSquare(t *testing.T) {
	for _, room := range testBookcase().shelves() {
		if room.from != -1 || room.to != 1 {
			t.Errorf("a shelf runs from %.2f to %.2f", room.from, room.to)
		}
	}
}

// TestACaseStaysInItsBoxAndIsSolid: every skin is inside the box it gives, and
// faces outward, which its volume being more than nought shows.
//
//	tests: vehiclePartSpec.checkBookcase, vehiclePartSpec.bookcase
//	behaviour: every skin of a case stays in its checked box and encloses more than nought
//	added: 2026-12-23
func TestACaseStaysInItsBoxAndIsSolid(t *testing.T) {
	spec := testBookcase()
	box, err := spec.checkBookcase()
	if err != nil {
		t.Fatal(err)
	}
	b := &showcaseBuild{}
	if err := spec.bookcase(b); err != nil {
		t.Fatal(err)
	}
	for _, one := range b.object.native {
		skin := one.Shape.Bounds()
		if skin.Min.X < box.Min.X || skin.Min.Y < box.Min.Y || skin.Min.Z < box.Min.Z ||
			skin.Max.X > box.Max.X || skin.Max.Y > box.Max.Y || skin.Max.Z > box.Max.Z {
			t.Errorf("%s runs %v, out of %v", one.Material.Name, skin, box)
		}
	}
	for piece, skin := range b.bindings.skins {
		volume := 0.
		for i := range skin.FaceCount() {
			one, two, three := skin.Corners(i)
			volume += one.Dot(two.Cross(three)) / 6
		}
		if volume <= 0 {
			t.Errorf("%+v is inside out: %.6f m³", piece, volume)
		}
	}
}

// TestBooksOfAShapeAreOneBinding
//
//	tests: bookBindings.cut, shelvedBook.stepped, library.put
//	behaviour: three cases hold their hundreds of books in a few dozen bindings;
//	a book taken to the nearest binding is within a tenth of its thickness, no
//	deeper than it was, and steps to itself again; no book is in its neighbour
//	ft:id=manufacture.vehicle_bookcase.one_binding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestBooksOfAShapeAreOneBinding(t *testing.T) {
	kept, count := newBookBindings(), 0
	for seed := range uint64(3) {
		spec := testBookcase()
		spec.Seed = seed + 1
		held := spec.books(kept)
		count += held.count
		far := math.Inf(-1)
		for _, one := range held.leaves {
			// upright books of one shelf are put up from left to right
			if one.Space.Orientation.X.X < 1-1e-12 {
				far = math.Inf(-1)
				continue
			}
			box := transformed(one.Mesh.Bounds(), one.Space)
			if box.Min.X < far-1e-9 && box.Min.X > far-.05 {
				t.Errorf("a book at %.3f m is in its neighbour, which ends at "+
					"%.3f", box.Min.X, far)
			}
			far = box.Max.X
		}
	}
	covers := 0
	for piece := range kept.skins {
		if piece.piece == bindingCover {
			covers++
		}
	}
	t.Logf("%d books in %d bindings", count, covers)
	if covers*4 > count {
		t.Errorf("%d bindings for %d books", covers, count)
	}
	own := shelvedBook{thick: .0263, high: .231, deep: .171}
	near := own.stepped()
	if math.Abs(near.thick/own.thick-1) > .1 || near.deep > own.deep ||
		near.deep < .85*own.deep {
		t.Errorf("%+v became %+v", own, near)
	}
	if again := near.stepped(); math.Abs(again.thick-near.thick) > 1e-12 ||
		math.Abs(again.deep-near.deep) > 1e-12 {
		t.Errorf("%+v stepped again is %+v", near, again)
	}
}

// TestBooksOfTwoShapesAreTwoBindings
//
//	tests: bookBindings.cut
//	behaviour: a book twice as thick, or with bands, is cut anew; one of the same
//	proportions and another height is not
//	anti-test of: TestBooksOfAShapeAreOneBinding
//	ft:id=manufacture.vehicle_bookcase.two_bindings
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestBooksOfTwoShapesAreTwoBindings(t *testing.T) {
	kept := newBookBindings()
	one := shelvedBook{thick: .025, high: .24, deep: .17}.stepped()
	first := kept.cut(one, bindingCover)
	thick, banded, tall := one, one, one
	thick.thick *= 2
	banded.bands = true
	tall.thick, tall.high, tall.deep = 1.2*one.thick, 1.2*one.high, 1.2*one.deep
	if kept.cut(thick, bindingCover) == first ||
		kept.cut(banded, bindingCover) == first {
		t.Error("two shapes of book have one binding")
	}
	if kept.cut(tall, bindingCover) != first {
		t.Error("a taller book of one shape was cut anew")
	}
}

// TestTwoSeedsAreTwoLibraries: the same seed gives the same books, and another
// gives others.
//
//	tests: vehiclePartSpec.books
//	behaviour: one seed gives the same books twice and another seed gives different ones
//	added: 2026-12-23
func TestTwoSeedsAreTwoLibraries(t *testing.T) {
	first, again, other := testBookcase(), testBookcase(), testBookcase()
	other.Seed = 12
	at := func(spec vehiclePartSpec) maths.Subspace {
		return spec.books(newBookBindings()).leaves[2].Space
	}
	if at(first) != at(again) {
		t.Error("one seed gave two libraries")
	}
	if at(first) == at(other) {
		t.Error("two seeds gave one library")
	}
}

// TestACaseWithNoRoomIsRefused: a hull too low for one shelf is an error.
//
//	tests: vehiclePartSpec.checkBookcase
//	behaviour: a case under a hull too low for one shelf is refused
//	added: 2026-12-23
func TestACaseWithNoRoomIsRefused(t *testing.T) {
	spec := testBookcase()
	spec.Bookcase.Under.Radius = .1
	if _, err := spec.checkBookcase(); err == nil {
		t.Error("a case with no shelf was let through")
	}
}

// TestTheLibraryHoldsThousands: her library is asked to hold five to eight
// thousand books, counted from what is on its shelves.
//
//	tests: builtinSpec, vehiclePartSpec.books
//	behaviour: the ship's library holds between five and eight thousand books on its shelves
//	added: 2026-12-23
func TestTheLibraryHoldsThousands(t *testing.T) {
	profile, err := builtinSpec("architeuthis-library")
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, part := range profile.Parts {
		if part.Shape == "bookcase" {
			count += part.books(newBookBindings()).count
		}
	}
	t.Logf("%d books", count)
	if count < 5000 || count > 8000 {
		t.Errorf("%d books", count)
	}
}
