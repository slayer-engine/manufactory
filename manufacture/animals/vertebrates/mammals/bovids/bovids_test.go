// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package bovids

import (
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

const watching = "watching"

// steady draws the same share every time.
type steady float64

func (share steady) Draw(_, _, _ int) float64 { return float64(share) }

func (share steady) Swing(_, _, _ int) float64 { return 2*float64(share) - 1 }

// bookOf is the embedded book, with one piece of its text swapped.
func bookOf(t *testing.T, old, swapped string) (*Book, error) {
	t.Helper()
	name, raw := Embedded()
	if old != "" && !strings.Contains(string(raw), old) {
		t.Fatalf("the book does not say %q", old)
	}
	return Read(name, []byte(strings.Replace(string(raw), old, swapped, 1)))
}

func nilgai(t *testing.T) Profile {
	t.Helper()
	book, err := bookOf(t, "", "")
	if err != nil {
		t.Fatal(err)
	}
	return book.profiles["nilgai"]
}

func bull(t *testing.T, pose string) *body {
	t.Helper()
	made, err := bodyOf(nilgai(t), pose)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// made is the whole standing bull at a middling size, built once.
var made = sync.OnceValues(func() ([]thing.Thing, error) {
	name, raw := Embedded()
	book, err := Read(name, raw)
	if err != nil {
		return nil, err
	}
	picked, err := book.New("nilgai", Standing)
	if err != nil {
		return nil, err
	}
	picked.cell = .016 // coarse: the shape is the same and the wait is not
	parts, _, err := picked.Build(steady(.5))
	return parts, err
})

func parts(t *testing.T) []thing.Thing {
	t.Helper()
	all, err := made()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// TestTheBookMakesEveryPoseOfEverySpecies: each row lists its poses and
// each stands on the skeleton.
//
//	tests: Read, Book.Species, Book.New
//	behaviour: every pose of every row in the embedded book can be picked
//	ft:id=manufacture.bovids.every_pose_picked
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestTheBookMakesEveryPoseOfEverySpecies(t *testing.T) {
	book, err := bookOf(t, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(book.Species(), " "); got != "nilgai" {
		t.Fatalf("species = %q", got)
	}
	for _, name := range book.Species() {
		for pose := range book.profiles[name].Poses {
			if _, err := book.New(name, pose); err != nil {
				t.Errorf("%s %s: %v", name, pose, err)
			}
		}
	}
	if _, err := book.New("unicorn", Standing); err == nil {
		t.Error("the book made an animal it has no row for")
	}
	if _, err := book.New("nilgai", "flying"); err == nil {
		t.Error("the book made a pose its row does not give")
	}
}

// TestABrokenRowIsRefused: a book whose row cannot make an animal is
// refused when it is read, not when it is built.
//
//	tests: Read, Profile.checked, Figure.checked, Profile.fleshChecked
//	behaviour: a row with a broken figure, bone, pose or muscle is refused
//	anti-test of: TestTheBookMakesEveryPoseOfEverySpecies
//	ft:id=manufacture.bovids.broken_row_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestABrokenRowIsRefused(t *testing.T) {
	for _, one := range []struct{ what, old, swapped string }{
		{"no name", "kind: nilgai", "kind: \"\""},
		{"no drawn height", "drawn: 1.38", "drawn: 0"},
		{"a range the wrong way round", "least: 1.30, most: 1.50", "least: 1.50, most: 1.30"},
		{"a basis no one knows", "basis: read", "basis: heard"},
		{"a horn of no length", "least: 0.15, most: 0.24", "least: 0, most: 0.24"},
		{"no standing pose", "      standing: []\n", ""},
		{"a joint with no bone", "joint: neck-low", "joint: wing"},
		{"a bone with no parent", "parent: neck-low", "parent: wing"},
		{"a muscle of no width", "start: [0.295, 0.195]", "start: [0.295, 0]"},
		{"a muscle of no length", "to: [0.22, 1.035, 0]", "to: [-0.16, 1.035, 0]"},
		{"a patch of no size", "size: [0.80, 0.26, 0.40]", "size: [0.80, 0, 0.40]"},
		{"a muscle on no bone", "- {on: trunk, from: [-0.16, 1.035, 0]", "- {on: wing, from: [-0.16, 1.035, 0]"},
		{"a hollow on no bone", "{on: neck-low, paired: true", "{on: wing, paired: true"},
		{"an eye on no bone", "eye: {on: head", "eye: {on: wing"},
		{"a mane on no bone", "name: mane, on: neck-high", "name: mane, on: wing"},
		{"two bones of one name", "name: humerus,", "name: scapula,"},
		{"two bones of one name, unpaired", "name: neck-high,", "name: neck-low,"},
		{"a file that is not yaml", "profiles:", "profiles: ["},
		{"a horn with three points", ", [0.884, 1.945, 0.050]]", "]"},
	} {
		if _, err := bookOf(t, one.old, one.swapped); err == nil {
			t.Errorf("%s was read as a good row", one.what)
		}
	}
}

// TestAFigureReadNamesItsPage: a figure said to be read says where.
//
//	tests: Figure.checked, Figure.at
//	behaviour: a read figure needs a source and a picked one does not
//	ft:id=manufacture.bovids.read_figure_has_source
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=covered-in-table
//	added: 2026-12-21
func TestAFigureReadNamesItsPage(t *testing.T) {
	if err := (Figure{Least: 1, Most: 2, Basis: readBasis}).checked(); err == nil {
		t.Error("a read figure with no source passed")
	}
	picked := Figure{Least: 1, Most: 2, Basis: pickedBasis}
	if err := picked.checked(); err != nil {
		t.Error(err)
	}
	if got := picked.at(.25); got != 1.25 {
		t.Errorf("a quarter of the way from 1 to 2 is %v", got)
	}
}

// TestTheFeetStandOnTheGround: standing, each of the four feet touches
// the ground and nothing goes under it.
//
//	tests: body.skin
//	behaviour: the skin reaches the ground at four feet and never passes it
//	ft:id=manufacture.bovids.feet_on_ground
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestTheFeetStandOnTheGround(t *testing.T) {
	skin, err := bull(t, Standing).skin(.015)
	if err != nil {
		t.Fatal(err)
	}
	if low := skin.Bounds().Min.Y; math.Abs(low) > .003 {
		t.Errorf("the lowest skin is at %.4f m", low)
	}
	for _, foot := range []maths.Vec{maths.V(.28, .02, .108), maths.V(.28, .02, -.108),
		maths.V(-.59, .02, .105), maths.V(-.59, .02, -.105)} {
		if away := skin.Distance(foot); math.Abs(away) > .03 {
			t.Errorf("no foot near %v: the skin is %.3f m off", foot, away)
		}
	}
}

// TestThereIsAirUnderTheBelly: the legs are legs, not a wall of flesh
// that the melting of muscle into muscle has filled in.
//
//	tests: body.field
//	behaviour: the space between the legs and under the belly is empty
//	anti-test of: TestTheFeetStandOnTheGround
//	ft:id=manufacture.bovids.air_under_belly
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestThereIsAirUnderTheBelly(t *testing.T) {
	flesh := bull(t, Standing)
	for _, at := range []maths.Vec{maths.V(-.2, .5, 0), maths.V(.23, .4, 0),
		maths.V(-.65, .4, 0), maths.V(-.2, .3, .11), maths.V(.6, .8, 0)} {
		if out := flesh.field(at); out <= 0 {
			t.Errorf("there is flesh at %v", at)
		}
	}
	if in := flesh.field(maths.V(0, 1.05, 0)); in >= 0 {
		t.Errorf("there is no flesh in the middle of the chest: %v", in)
	}
}

// TestTheTwoSidesMatch: standing square, the right side is the left's
// reflection.
//
//	tests: bodyOf, body.field, muscleOf
//	behaviour: the standing body is the same on both sides
//	ft:id=manufacture.bovids.sides_match
//	ft:role=property
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestTheTwoSidesMatch(t *testing.T) {
	flesh := bull(t, Standing)
	for i := range 400 {
		at := maths.V(-1+.0055*float64(i), .1+.004*float64(i%380), .02+.0009*float64(i%300))
		if d := flesh.field(at) - flesh.field(across(at)); math.Abs(d) > 1e-9 {
			t.Fatalf("at %v the sides differ by %v", at, d)
		}
	}
}

// TestWatchingTurnsTheHeadAndLeavesTheHips: the pose moves what it says
// it moves and nothing else.
//
//	tests: Profile.stand, stance.on
//	behaviour: watching turns the head to the left and does not move the hips
//	anti-test of: TestTheTwoSidesMatch
//	ft:id=manufacture.bovids.watching_turns_head
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestWatchingTurnsTheHeadAndLeavesTheHips(t *testing.T) {
	stood := bull(t, watching).stood
	head, err := stood.on("head", true)
	if err != nil {
		t.Fatal(err)
	}
	nose := maths.V(1.16, 1.48, 0)
	if z := head.frame.Apply(nose).Z; z > -.2 {
		t.Errorf("the nose is at z %.3f, not to the left", z)
	}
	trunk, err := stood.on("trunk", true)
	if err != nil {
		t.Fatal(err)
	}
	if hip := maths.V(-.6, 1.04, .09); !trunk.frame.Apply(hip).Near(hip, 1e-12) {
		t.Error("the hips moved")
	}
	if _, err := stood.on("wing", true); err == nil {
		t.Error("a bone the animal does not have was found")
	}
}

// TestAPosedPointKnowsWhereItRested: the paint is laid by rest places, so
// skin on the turned head must find its way back to the drawn head.
//
//	tests: motion.back, body.rest
//	behaviour: a point carried by the pose is taken back to where it was
//	ft:id=manufacture.bovids.rest_places
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAPosedPointKnowsWhereItRested(t *testing.T) {
	flesh := bull(t, watching)
	head, err := flesh.stood.on("head", true)
	if err != nil {
		t.Fatal(err)
	}
	cheek := maths.V(.945, 1.56, .055)
	posed := head.frame.Apply(cheek)
	if back := head.back(posed); !back.Near(cheek, 1e-9) {
		t.Errorf("the head's own motion undone gives %v, not %v", back, cheek)
	}
	if rest := flesh.rest(posed); !rest.Near(cheek, .02) {
		t.Errorf("the cheek rested at %v, not %v", rest, cheek)
	}
}

// TestAMarkingDoesNotStayBehindWhenTheHeadTurns: were the coat painted by
// where the skin is now, the cheek's spot would be left in the air.
//
//	tests: body.rest, coat.At
//	behaviour: the white cheek spot moves with the head
//	anti-test of: TestAPosedPointKnowsWhereItRested
//	ft:id=manufacture.bovids.marking_follows_head
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAMarkingDoesNotStayBehindWhenTheHeadTurns(t *testing.T) {
	flesh := bull(t, watching)
	worn := coatOf(flesh.profile.Coat, 7)
	head, err := flesh.stood.on("head", true)
	if err != nil {
		t.Fatal(err)
	}
	spot := head.frame.Apply(maths.V(.945, 1.56, .058))
	right := worn.At(flesh.rest(spot)).Luminance()
	wrong := worn.At(spot).Luminance()
	if right < 3*wrong {
		t.Errorf("the spot is %.3f by its rest place and %.3f by its posed one", right, wrong)
	}
}

// TestTheCoatHasItsMarkings: white where the animal is white.
//
//	tests: coatOf, coat.At
//	behaviour: throat, cheek, sock and belly are far paler than the flank
//	ft:id=manufacture.bovids.markings
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestTheCoatHasItsMarkings(t *testing.T) {
	worn := coatOf(nilgai(t).Coat, 7)
	flank := worn.At(maths.V(-.1, 1.0, .2)).Luminance()
	for name, at := range map[string]maths.Vec{"throat": maths.V(.735, 1.445, .03),
		"cheek": maths.V(.945, 1.56, .062), "sock": maths.V(.236, .185, .108),
		"left sock": maths.V(.236, .185, -.108), "belly": maths.V(-.28, .735, 0)} {
		if got := worn.At(at).Luminance(); got < 2.5*flank {
			t.Errorf("the %s is %.3f, and the flank %.3f", name, got, flank)
		}
	}
}

// TestTheFlankIsBlueAndUnmarked: the coat between the markings is the
// blue the animal is named for.
//
//	tests: coat.At, ease
//	behaviour: the flank has more blue than red and no white in it
//	anti-test of: TestTheCoatHasItsMarkings
//	ft:id=manufacture.bovids.flank_blue
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestTheFlankIsBlueAndUnmarked(t *testing.T) {
	worn := coatOf(nilgai(t).Coat, 7)
	for i := range 60 {
		at := maths.V(-.45+.01*float64(i), .95+.004*float64(i%20), .2)
		if got := worn.At(at); got.B <= got.R || got.Luminance() > .3 {
			t.Fatalf("at %v the flank is %v", at, got)
		}
	}
	if ease(-1) != 0 || ease(2) != 1 {
		t.Error("the edge of a marking runs past its ends")
	}
}

// TestEveryPartIsClosed: each mesh of the made animal is a whole surface,
// turned right side out.
//
//	tests: Specimen.Build, body.growths, horn, ear, body.hair
//	behaviour: every mesh of the made bull is closed and faces outward
//	ft:id=manufacture.bovids.parts_closed
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestEveryPartIsClosed(t *testing.T) {
	type meshed interface {
		Closed() bool
		Points() []maths.Vec
		Faces() [][3]int
	}
	seen := 0
	for _, part := range parts(t) {
		shape, ok := part.Shape.(meshed)
		if !ok {
			continue
		}
		seen++
		if !shape.Closed() {
			t.Errorf("%s is open", part.Material.Name)
		}
		if geometry.SignedVolume6(shape.Points(), shape.Faces()) <= 0 {
			t.Errorf("%s is inside out", part.Material.Name)
		}
	}
	if seen < 12 {
		t.Errorf("only %d meshes were made", seen)
	}
}

// TestTheHairIsRootedOnTheSkin: no strand floats and none is lost inside.
//
//	tests: body.hair, body.surface
//	behaviour: every strand has a root in the skin and a tip out of it
//	anti-test of: TestEveryPartIsClosed
//	ft:id=manufacture.bovids.hair_rooted
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestTheHairIsRootedOnTheSkin(t *testing.T) {
	flesh := bull(t, watching)
	const corners = 18 // six rings of three
	for at, row := range flesh.profile.Hair {
		row.Count = 60
		grown, err := flesh.hair(row, flesh.hairs[at], 7)
		if err != nil {
			t.Fatal(err)
		}
		points := grown.Points()
		if len(points) < 40*corners {
			t.Errorf("%s: only %d of 60 strands grew", row.Name, len(points)/corners)
		}
		for at := 0; at < len(points); at += corners {
			if out := flesh.field(points[at]); out > .001 {
				t.Fatalf("%s: a root is %.4f m off the skin", row.Name, out)
			}
			if out := flesh.field(points[at+corners-1]); out < .002 {
				t.Fatalf("%s: a tip is in the skin: %.4f m", row.Name, out)
			}
		}
	}
	if _, ok := flesh.surface(maths.V(0, 3, 0), maths.V(0, 1, 0)); ok {
		t.Error("a hair was rooted in the air")
	}
	if _, ok := flesh.surface(maths.V(0, 1.05, 0), maths.V(1, 0, 0)); ok {
		t.Error("a hair was rooted deep in the chest")
	}
}

// TestTheSeedPicksTheSize: the least draw makes the least bull and the
// greatest the greatest, within the heights that were read.
//
//	tests: Specimen.Build, Figure.at
//	behaviour: the bull's height follows the draw from least to most
//	ft:id=manufacture.bovids.size_follows_draw
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestTheSeedPicksTheSize(t *testing.T) {
	profile := nilgai(t)
	profile.Hair = nil // the size does not turn on the hair
	var wide [2]float64
	for i, share := range []steady{0, 1} {
		_, box, err := Specimen{profile: profile, pose: Standing, cell: .02}.Build(share)
		if err != nil {
			t.Fatal(err)
		}
		wide[i] = box.Max.X - box.Min.X
	}
	want := profile.Shoulder.Most / profile.Shoulder.Least
	if got := wide[1] / wide[0]; math.Abs(got-want) > .002 {
		t.Errorf("the greatest is %.4f of the least, want %.4f", got, want)
	}
}

// TestTheSameSeedMakesTheSameBull: nothing in the making is left to
// chance or to the order the processors finish in.
//
//	tests: body.skin, each
//	behaviour: two makings of the same skin are the same corner for corner
//	anti-test of: TestTheSeedPicksTheSize
//	ft:id=manufacture.bovids.same_seed_same_bull
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic;race-safe
//	ft:objective=none
//	added: 2026-12-21
func TestTheSameSeedMakesTheSameBull(t *testing.T) {
	flesh := bull(t, watching)
	first, err := flesh.skin(.02)
	if err != nil {
		t.Fatal(err)
	}
	second, err := flesh.skin(.02)
	if err != nil {
		t.Fatal(err)
	}
	a, b := first.Points(), second.Points()
	if len(a) != len(b) {
		t.Fatalf("%d corners, then %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("corner %d is at %v, then %v", i, a[i], b[i])
		}
	}
}

// TestTwoRowsOfOneNameAreRefused: a second row would hide the first.
//
//	tests: Read
//	behaviour: a book with the same species twice is refused
//	ft:id=manufacture.bovids.twice_refused
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-21
func TestTwoRowsOfOneNameAreRefused(t *testing.T) {
	name, raw := Embedded()
	_, row, _ := strings.Cut(string(raw), "profiles:\n")
	if _, err := Read(name, []byte(string(raw)+row)); err == nil ||
		!strings.Contains(err.Error(), "two rows") {
		t.Errorf("the same row twice gave %v", err)
	}
	profile := nilgai(t)
	profile.Flesh = nil
	if err := profile.fleshChecked(); err == nil {
		t.Error("an animal of no flesh passed")
	}
}

// TestAGrowthThatCannotBeMeshedSaysWhich: a size only the mesh can refuse
// is an error that names the part.
//
//	tests: Specimen.Build, body.growths, ear, horn, body.hair, body.skin
//	behaviour: a part with no area is an error naming that part
//	ft:id=manufacture.bovids.unmeshable_growth_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-21
func TestAGrowthThatCannotBeMeshedSaysWhich(t *testing.T) {
	for _, one := range []struct {
		says  string
		spoil func(*Profile)
	}{
		{"horns", func(p *Profile) { p.Horns.Radius = math.NaN() }},
		{"ears", func(p *Profile) { p.Ears.Cup = math.NaN() }},
		{"mane", func(p *Profile) {
			p.Hair = append([]hairRow{}, p.Hair...)
			p.Hair[0].Count = 0
		}},
		{"skin", func(p *Profile) {
			p.Flesh = append([]fleshRow{}, p.Flesh...)
			p.Flesh[0].Over = math.NaN()
		}},
	} {
		profile := nilgai(t)
		one.spoil(&profile)
		_, _, err := Specimen{profile: profile, pose: Standing, cell: .03}.Build(steady(.5))
		if err == nil || !strings.Contains(err.Error(), one.says) {
			t.Errorf("spoiling the %s gave %v", one.says, err)
		}
	}
	profile := nilgai(t)
	profile.Eye.On = "wing"
	if _, _, err := (Specimen{profile: profile, pose: Standing, cell: .03}).Build(steady(.5)); err == nil {
		t.Error("an eye on no bone was made")
	}
}

// TestAnEarIsDarkAtItsTipAndPaleWithin: the ear's own coat.
//
//	tests: earCoat.At
//	behaviour: inside is pale with dark bars, and both sides end in black
//	ft:id=manufacture.bovids.ear_coat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=covered-in-table
//	added: 2026-12-21
func TestAnEarIsDarkAtItsTipAndPaleWithin(t *testing.T) {
	row := nilgai(t).Ears
	inside := earCoat{line: []maths.Vec{{}, maths.V(0, 1, 0)}, outside: light(row.Outside),
		inside: light(row.Inside), tip: light(row.Tip), inner: true}
	outside := inside
	outside.inner = false
	at := func(worn earCoat, share float64) float64 {
		return worn.At(maths.V(0, share, 0)).Luminance()
	}
	if pale, back := at(inside, .2), at(outside, .2); pale < 2*back {
		t.Errorf("inside is %.3f and outside %.3f", pale, back)
	}
	if bar, pale := at(inside, .44), at(inside, .2); bar > .5*pale {
		t.Errorf("the bar is %.3f on %.3f", bar, pale)
	}
	for _, worn := range []earCoat{inside, outside} {
		if tip := at(worn, .98); tip > .04 {
			t.Errorf("a tip is %.3f", tip)
		}
	}
	centre := muscle{along: maths.V(1, 0, 0), up: maths.V(0, 1, 0), side: maths.V(0, 0, 1),
		long: 1, start: [2]float64{.2, .1}, end: [2]float64{.2, .1}}
	if got := centre.distance(maths.V(.5, 0, 0)); got != -.1 {
		t.Errorf("the middle of a muscle is %v in, want its lesser half", got)
	}
}
