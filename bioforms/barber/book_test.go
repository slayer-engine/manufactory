// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package barber

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
)

// TestEveryWordIsTaken
//
//	tests: AllWords, Wear.Check
//	behaviour: every word of the books, by itself, is one a person may wear,
//	  and says what it is
//	ft:id=bioforms.barber.every_word_is_taken
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryWordIsTaken(t *testing.T) {
	all, err := AllWords()
	if err != nil {
		t.Fatal(err)
	}
	for kind, one := range map[string]struct {
		words []Word
		wear  func(string) Wear
	}{
		"cut":     {all.Cuts, func(name string) Wear { return Wear{Cut: name} }},
		"worn":    {all.Worn, func(name string) Wear { return Wear{Cut: "bob", Worn: name} }},
		"texture": {all.Textures, func(name string) Wear { return Wear{Cut: "bob", Texture: name} }},
		"parting": {all.Partings, func(name string) Wear { return Wear{Cut: "bob", Parting: name} }},
		"colour":  {all.Colours, func(name string) Wear { return Wear{Cut: "bob", Colour: name} }},
	} {
		if len(one.words) == 0 {
			t.Errorf("there is no %s", kind)
		}
		for _, word := range one.words {
			if err := one.wear(word.Name).Check(); err != nil || word.Says == "" {
				t.Errorf("%s %q says %q: %v", kind, word.Name, word.Says, err)
			}
		}
	}
	if err := (Wear{Cut: "crew", Colour: "#12ab9f"}).Check(); err != nil {
		t.Errorf("any colour: %v", err)
	}
}

// TestARowThatMakesNoSenseIsRefused
//
//	tests: readBook
//	behaviour: a mistake in a book is refused, by its file and its row
//	anti-test of: TestEveryWordIsTaken
//	ft:id=bioforms.barber.a_row_that_makes_no_sense_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestARowThatMakesNoSenseIsRefused(t *testing.T) {
	const usual = "says: x, texture: straight, worn: sleek, parting: none"
	for wrong, says := range map[string]string{
		usual + ", lengths: {top: 9}, blunt: 1, fade: 9":                       "no length and no line",
		usual + ", line: {front: 900}, fade: 9":                                "line's front",
		usual + ", line: {front: 1}, fade: 9, blunt: 7":                        "blunt",
		usual + ", line: {front: 1}, fade: 9, fringe: {long: 9}":               "fringe",
		usual + ", line: {front: 1}, fade: 9, curl: 1":                         "curl",
		"says: x, texture: wet, worn: sleek, parting: none, line: {}, fade: 9": "texture",
		"texture: straight, worn: sleek, parting: none, line: {}, fade: 9":     "known by",
	} {
		_, err := readBook([]byte("cuts:\n  odd: {"+wrong+"}\n"), wornFile, colourFile)
		if err == nil || !strings.Contains(err.Error(), says) ||
			!strings.Contains(err.Error(), "cuts.yaml") {
			t.Errorf("%s: %v does not say %q", wrong, err, says)
		}
	}
	for wrong, says := range map[string]string{
		"{says: x, lengths: grue, natural: \"#111111\"}":                         "grue",
		"{says: x, lengths: \"#111111\", natural: \"#111\"}":                     "#111",
		"{says: x, lengths: a, natural: a, panels: [{where: elbow, colour: a}]}": "elbow",
		"{says: x, lengths: a, natural: a, streaks: [{colour: a, share: 3}]}":    "share",
	} {
		_, err := readBook(cutFile, wornFile,
			[]byte("tones: {a: \"#101010\", brown: \"#202020\"}\ncolourways:\n  odd: "+wrong+"\n"))
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: %v does not say %q", wrong, err, says)
		}
	}
}

// TestAWrongWordListsTheRightOnes
//
//	tests: Wear.Check
//	behaviour: a word nobody knows is refused, and the error says which there are
//	anti-test of: TestEveryWordIsTaken
//	ft:id=bioforms.barber.a_wrong_word_lists_the_right_ones
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWrongWordListsTheRightOnes(t *testing.T) {
	for _, wrong := range []Wear{{}, {Cut: "bowl"}, {Cut: "bob", Worn: "bowl"},
		{Cut: "bob", Texture: "bowl"}, {Cut: "bob", Parting: "bowl"},
		{Cut: "bob", Colour: "bowl"}, {Cut: "bob", Length: 8},
		{Cut: "bob", Grown: -1}, {Cut: "bob", Colour: "#12"}} {
		if err := wrong.Check(); err == nil {
			t.Errorf("%+v was taken", wrong)
		}
	}
	if err := (Wear{Cut: "bowl"}).Check(); !strings.Contains(err.Error(), "pixie") {
		t.Errorf("%v does not say what cuts there are", err)
	}
}

// rooted is a hair with chances of its own, for tests of its colours.
func rooted(number int, in spot) *root {
	at := float64(number) * .0137
	return &root{spot: in, seed: 3, site: hair.Site{Face: number,
		Point: maths.V(at, 1.6, 0), Weights: [3]float64{.3, .3, .4}}}
}

// TestAColourwayRunsFromRootToEnd
//
//	tests: dye.tint
//	behaviour: painted hair is dark at the root, then its own colour or a
//	  streak's, then light, each hair changing at a place of its own; grown
//	  hair shows more root; and a hair of one colour has one
//	ft:id=bioforms.barber.a_colourway_runs_from_root_to_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAColourwayRunsFromRootToEnd(t *testing.T) {
	pot := potOf(t, "balayage")
	changes, painted := map[float64]bool{}, 0
	for number := range 40 {
		one := rooted(number, spot{})
		tint := pot.tint(one, .4, 0)
		if pot.colours[tint.Length/len(shades)] == "dark-blonde" {
			painted++ // in a streak
		}
		for _, part := range []struct {
			tone int
			want []string
		}{{tint.Root, []string{"espresso"}}, {tint.End, []string{"blonde"}},
			{tint.Length, []string{"chestnut", "dark-blonde"}}} {
			if got := pot.colours[part.tone/len(shades)]; !slices.Contains(part.want, got) {
				t.Fatalf("hair %d has %s where %v goes", number, got, part.want)
			}
		}
		if !(tint.Grown > 0 && tint.Grown < tint.Dipped && tint.Dipped < 1) {
			t.Errorf("hair %d changes at %.2f and %.2f", number, tint.Grown, tint.Dipped)
		}
		if grown := pot.tint(one, .4, .05); grown.Grown <= tint.Grown {
			t.Errorf("hair %d shows no more root after four months", number)
		}
		changes[tint.Dipped] = true
	}
	if len(changes) < 30 {
		t.Errorf("forty hairs change colour in %d places", len(changes))
	}
	if painted == 0 || painted > 20 {
		t.Errorf("%d of forty hairs are in the painted streaks", painted)
	}
	plain := potOf(t, "copper").tint(rooted(1, spot{}), .4, .1)
	if plain.Grown != 0 || plain.Dipped != 0 {
		t.Errorf("hair that grew copper has %+v", plain)
	}
}

// potOf is a colour made up.
func potOf(t *testing.T, colour string) dye {
	t.Helper()
	made, err := (Wear{Cut: "bob", Colour: colour}).style()
	if err != nil {
		t.Fatal(err)
	}
	pot, err := made.dye()
	if err != nil {
		t.Fatal(err)
	}
	return pot
}

// TestAPanelIsWhereItSays
//
//	tests: dye.tint
//	behaviour: a split head is one colour on the left and another on the right
//	ft:id=bioforms.barber.a_panel_is_where_it_says
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPanelIsWhereItSays(t *testing.T) {
	pot := potOf(t, "split")
	for left, want := range map[bool]string{true: "black", false: "cherry"} {
		tint := pot.tint(rooted(5, spot{left: left}), .2, 0)
		if got := pot.colours[tint.Length/len(shades)]; got != want {
			t.Errorf("left %v is %s and not %s", left, got, want)
		}
	}
}

// TestATextureAskedForIsSeen
//
//	tests: Wear.style
//	behaviour: a bob is ironed, but one asked for curly is not, unless somebody
//	  says that it is
//	ft:id=bioforms.barber.a_texture_asked_for_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATextureAskedForIsSeen(t *testing.T) {
	for _, one := range []struct {
		wear Wear
		seen bool
	}{
		{Wear{Cut: "bob"}, false},
		{Wear{Cut: "bob", Texture: "curly"}, true},
		{Wear{Cut: "bob", Texture: "curly", Worn: "sleek"}, false},
		{Wear{Cut: "wolf", Texture: "curly"}, true},
	} {
		made, err := one.wear.style()
		if err != nil {
			t.Fatal(err)
		}
		if seen := made.worn.Wave > .5; seen != one.seen {
			t.Errorf("%+v: its wave is times %g", one.wear, made.worn.Wave)
		}
	}
}

// TestEachFaultIsFoundByItself
//
//	tests: Wear.Faults
//	behaviour: a good reading has no fault, and each thing that can be wrong
//	  with one is named, alone
//	ft:id=bioforms.barber.each_fault_is_found_by_itself
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEachFaultIsFoundByItself(t *testing.T) {
	wolf := Wear{Cut: "wolf"}
	good := Reading{Cover: 1, Front: .3, Rough: 3, Layers: 3, Together: .9,
		Long: map[string]float64{"crown": 75}}
	if found, err := wolf.Faults(good); err != nil || len(found) != 0 {
		t.Fatalf("a good head has %v: %v", found, err)
	}
	for name, spoil := range map[string]func(*Reading){
		Helmet:       func(read *Reading) { read.Rough = 0 },
		Spikes:       func(read *Reading) { read.Rough = 20 },
		Frizz:        func(read *Reading) { read.Together = .1 },
		WigLine:      func(read *Reading) { read.Front = 1 },
		SquareTemple: func(read *Reading) { read.Corner = 40 },
		SeenScalp:    func(read *Reading) { read.Cover = .2 },
		WideParting:  func(read *Reading) { read.Part = 6 },
		Strips:       func(read *Reading) { read.Gap = 32 },
		OneLength:    func(read *Reading) { read.Layers = 1 },
		ThroughSkin:  func(read *Reading) { read.Through = .1 },
		OverFace:     func(read *Reading) { read.Face = .1 },
	} {
		bad := good
		spoil(&bad)
		found, err := wolf.Faults(bad)
		if err != nil || len(found) != 1 || found[0].Name != name {
			t.Errorf("%s: found %v: %v", name, found, err)
		}
	}
	good.Layers = 1
	if found, _ := (Wear{Cut: "bob"}).Faults(good); len(found) != 0 {
		t.Errorf("a bob is one length, and is told %v", found)
	}
}

// TestATrailGoesOnPastItsEnd
//
//	tests: trail.place
//	behaviour: a place along a hair is on it, and past its end straight on
//	ft:id=bioforms.barber.a_trail_goes_on_past_its_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATrailGoesOnPastItsEnd(t *testing.T) {
	on := trail{at: []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(1, -2, 0)},
		gone: []float64{0, 1, 3}}
	for along, want := range map[float64]maths.Vec{0: maths.V(0, 0, 0),
		.5: maths.V(.5, 0, 0), 2: maths.V(1, -1, 0), 4: maths.V(1, -3, 0)} {
		if got := on.place(along); got.Sub(want).Len() > 1e-12 {
			t.Errorf("at %g it is %v and not %v", along, got, want)
		}
	}
	if math.Abs(on.long()-3) > 1e-12 {
		t.Errorf("it is %g long", on.long())
	}
}
