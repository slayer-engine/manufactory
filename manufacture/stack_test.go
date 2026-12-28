// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The Apollo command and service module's sizes, as stacks.yaml gives
// them and where it says they were read.
const (
	apolloAcross = 3.91  // read: NASA, Apollo 204 spacecraft page, 12 ft 10 in
	apolloTall   = 10.11 // defined: the three sections' lengths, 2.36 + 4.52 + 3.23
	stackNear    = 1e-9  // picked: a sum of three lengths, to rounding
)

// The file of stacks reads whole, and every craft in it is a kind.
//
//	tests: KindNamed
//	behaviour: every stack in the data file is a registered kind
//	ft:id=manufacture.stack.every_stack_in_the_file_is_a_kind
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-14
func TestEveryStackInTheFileIsAKind(t *testing.T) {
	if stacksError != nil {
		t.Fatal(stacksError)
	}
	if len(stacksRead) == 0 {
		t.Fatal("the file lists no stacks")
	}
	for _, row := range stacksRead {
		if _, err := KindNamed(row.Name); err != nil {
			t.Errorf("%s is in the file and is no kind: %v", row.Name, err)
		}
	}
}

// A stack stands on its own zero, as wide as its widest section and as
// tall as its sections are long, with a thing for every section in the
// section's own look. The anti-test: nothing of it is outside its box.
//
//	tests: good.Bounds, good.Things
//	behaviour: apollo-csm is engine bell, service and command modules, meeting end to end in its box
//	ft:id=manufacture.stack.a_stack_is_its_sections_one_on_the_next
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-14
func TestAStackIsItsSectionsOneOnTheNext(t *testing.T) {
	made := mustMake(t, "apollo-csm", 5)
	box := made.Bounds()
	if math.Abs(box.Min.Y) > stackNear || math.Abs(box.Max.Y-apolloTall) > stackNear {
		t.Errorf("the stack stands from %v to %v, want nought to %v",
			box.Min.Y, box.Max.Y, apolloTall)
	}
	// the box holds the sections and the antenna that stands out past them
	if box.Max.X < apolloAcross/2 || box.Min.Z > -apolloAcross/2 {
		t.Errorf("the stack's box is %+v, narrower than %v", box, apolloAcross)
	}
	things, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	named := map[string]maths.Box{}
	for _, each := range things {
		inside := each.Shape.Bounds()
		named[each.Material.Name] = inside
		if inside.Min.Y < box.Min.Y-stackNear || inside.Max.Y > box.Max.Y+stackNear ||
			inside.Min.X < box.Min.X-stackNear || inside.Max.X > box.Max.X+stackNear {
			t.Errorf("the %s is %+v, outside the stack's box",
				each.Material.Name, inside)
		}
	}
	for _, want := range []string{"nozzle sps 1", "service module", "command module"} {
		if _, found := named[want]; !found {
			t.Fatalf("the stack has no %q", want)
		}
	}
	if across := named["service module"].Max.X * 2; math.Abs(across-apolloAcross) > stackNear {
		t.Errorf("the service module is %v across, want %v", across, apolloAcross)
	}
	// the sections meet: each begins where the one below it ends
	bell, module := named["nozzle sps 1"], named["service module"]
	if math.Abs(bell.Max.Y-module.Min.Y) > stackNear {
		t.Errorf("the bell ends at %v and the module begins at %v",
			bell.Max.Y, module.Min.Y)
	}
}

// What stands beside a stack stands round it, each against its foot's
// side: the Space Launch System is as wide as its core and a booster on
// either side, and as tall as the core's own sections.
//
//	tests: good.Bounds, good.Things
//	behaviour: SLS boosters reach a booster's width past the core on both sides, and Saturn V has none
//	ft:id=manufacture.stack.boosters_stand_beside_their_stack
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-14
func TestBoostersStandBesideTheirStack(t *testing.T) {
	const (
		core    = 8.4    // read: NASA, the core stage's width
		booster = 3.6576 // read: NASA, a booster's width, 12 feet
		skirt   = 4.9    // picked: the aft skirt's flare, as stacks.yaml gives it
		tall    = 86.7   // defined: 64.6 + 8.4 + 13.7
	)
	made := mustMake(t, "sls-block-1", 5)
	box := made.Bounds()
	reach := core/2 + booster/2 + skirt/2
	if math.Abs(box.Max.X-reach) > stackNear ||
		math.Abs(box.Max.Y-tall) > stackNear {
		t.Errorf("the stack's box is %+v, want %v out and %v tall", box,
			reach, tall)
	}
	parts, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	// the booster cases reach out on both sides of the core and no
	// further: one against each side. However many things they are
	// handed back as, that is where their metal is.
	low, high := math.Inf(1), math.Inf(-1)
	for _, each := range parts {
		if each.Material.Name != "booster case" {
			continue
		}
		at, inside := each.At(0).Origin.X, each.Shape.Bounds()
		low = math.Min(low, at+inside.Min.X)
		high = math.Max(high, at+inside.Max.X)
	}
	want := core/2 + booster
	if math.Abs(high-want) > stackNear || math.Abs(low+want) > stackNear {
		t.Errorf("the booster cases reach from %v to %v, want %v either side",
			low, high, want)
	}
	// the anti-test: a stack with nothing beside it is no wider than itself
	plain := mustMake(t, "sls-core-tank", 5).Bounds()
	if math.Abs(plain.Max.X-core/2) > stackNear {
		t.Errorf("a stack with no boosters reaches %v, want half of %v",
			plain.Max.X, core)
	}
}

// The Apollo-Saturn V stands NASA's 363 feet: its sections are made to
// add up to it, and this holds them to it, so a section changed without
// the tower's remainder being worked again is caught. The anti-test is
// the launch vehicle alone, which is well short of it.
//
//	tests: good.Bounds
//	behaviour: the Apollo-Saturn V is 363 feet tall, and the Saturn V alone over 20 m shorter
//	ft:id=manufacture.stack.the_apollo_saturn_stands_nas_as363_feet
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-14
func TestTheApolloSaturnStandsNASAs363Feet(t *testing.T) {
	const (
		feet     = 0.3048 // defined: a foot, in metres
		onThePad = 363.0  // read: NASA, Apollo 4 press kit, the vehicle's height in feet with its spacecraft and escape system
	)
	whole := mustMake(t, "saturn-v-apollo", 5).Bounds()
	if math.Abs(whole.Max.Y-onThePad*feet) > 1e-9 {
		t.Errorf("the Apollo-Saturn V stands %v m, want %v", whole.Max.Y,
			onThePad*feet)
	}
	alone := mustMake(t, "saturn-v", 5).Bounds()
	if !(alone.Max.Y < onThePad*feet-20) {
		t.Errorf("the Saturn V alone stands %v m: not well short of the "+
			"whole vehicle", alone.Max.Y)
	}
}

// A painted section is the colour of its paint and no mirror: the Space
// Launch System's core is the rust swatch, redder than it is blue, and
// its boosters are chalk, near white. The anti-test is the Apollo
// service module, bare aluminium, which is a metal still.
//
//	tests: good.Things
//	behaviour: the SLS core and boosters are paint, not metal, and Apollo's service module is bare metal
//	ft:id=manufacture.stack.a_painted_section_is_its_paint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-14
func TestAPaintedSectionIsItsPaint(t *testing.T) {
	parts, err := mustMake(t, "sls-block-1", 5).Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, each := range parts {
		look := each.Material
		switch look.Name {
		case "core stage":
			seen++
			if look.Metal != nil || !(look.Colour.R > look.Colour.B) {
				t.Errorf("the core stage is %+v, metal %v: not rust paint",
					look.Colour, look.Metal != nil)
			}
		case "booster case":
			seen++
			if look.Metal != nil || !(look.Colour.B > 0.5) {
				t.Errorf("a booster case is %+v, metal %v: not chalk paint",
					look.Colour, look.Metal != nil)
			}
		}
	}
	if seen < 2 {
		t.Fatalf("saw %d of the core stage and a booster case", seen)
	}
	bare, err := mustMake(t, "apollo-csm", 5).Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	if bare[1].Material.Metal == nil {
		t.Error("the Apollo service module, bare aluminium, is no metal")
	}
}

// A stack that cannot be built is refused when the file is read, by the
// name of what is wrong with it.
//
//	tests: readStacks
//	behaviour: a stack file with a bad size, material, paint, key or name is refused, naming the fault
//	ft:id=manufacture.stack.a_stack_that_cannot_be_built_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-14
func TestAStackThatCannotBeBuiltIsRefused(t *testing.T) {
	whole := string(stacksRaw)
	refused := map[string]struct{ was, is, names string }{
		"a section of no length": {"length: 4.52", "length: 0", "service module"},
		"a section of no width":  {"top: 0.6", "top: 0", "engine bell"},
		"a width below nought":   {"bottom: 2.501", "bottom: -1", "engine bell"},
		"a material not known":   {"material: titanium", "material: unobtainium", "unobtainium"},
		"a metal with no optics": {"material: titanium", "material: steel", "steel"},
		"a finish not known":     {"finish: weathered", "finish: sparkly", "sparkly"},
		"a craft with no name":   {"name: apollo-csm", "name: \"\"", "no name"},
		"a section with no part": {"part: service module", "part: \"\"", "apollo-csm"},
		"a key the file has not": {"length: 4.52", "lenght: 4.52", "lenght"},
		"a paint that is none":   {"paint: rust", "paint: mauve-ish", "mauve-ish"},
		"paint over no material": {"length: 64.6\n    material: aluminium", "length: 64.6\n    material: unobtainium", "unobtainium"},
		"paint on bare metal":    {"finish: weathered", "finish: weathered\n    paint: chalk", "not painted"},
		"no boosters beside":     {"booster\n    count: 2", "booster\n    count: 0", "sls-block-1"},
		"boosters underfoot":     {"raised: 0", "raised: -3", "sls-block-1"},
		"a booster of no width":  {"top: 0.6\n      length: 5.9496", "top: 0\n      length: 5.9496", "booster nose"},
	}
	for name, each := range refused {
		if !strings.Contains(whole, each.was) {
			t.Fatalf("%s: the file has no %q to change", name, each.was)
		}
		broken := strings.Replace(whole, each.was, each.is, 1)
		_, err := readStacks([]byte(broken))
		if err == nil {
			t.Errorf("%s: read without refusal", name)
			continue
		}
		if !strings.Contains(err.Error(), each.names) {
			t.Errorf("%s: refused as %q, which does not name %q", name, err,
				each.names)
		}
	}
	// whole files, for what the real one cannot be bent into
	bare := "stacks:\n- name: bare\n  says: nothing\n"
	tube := "  - part: tube\n    bottom: 1\n    top: 1\n    length: 1\n" +
		"    material: aluminium\n    finish: satin\n"
	files := map[string]string{
		"a craft with no sections": bare + "  sections: []\n",
		"a section read nowhere":   bare + "  sections:\n" + tube,
		"a name twice": bare + "  sections:\n" + tube + "    read: picked\n" +
			"- name: bare\n  says: again\n  sections:\n" + tube + "    read: picked\n",
	}
	for name, file := range files {
		_, err := readStacks([]byte(file))
		if err == nil || !strings.Contains(err.Error(), "bare") {
			t.Errorf("%s: read as %v, want a refusal that names the craft",
				name, err)
		}
	}
	// the anti-test: the same tube, read somewhere, is a craft
	sound := bare + "  sections:\n" + tube + "    read: picked\n"
	if read, err := readStacks([]byte(sound)); err != nil || len(read) != 1 {
		t.Errorf("a sound one-section craft read as %v, %v", read, err)
	}
}
