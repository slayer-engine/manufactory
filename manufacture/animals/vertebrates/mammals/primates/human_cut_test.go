// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/barber"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// TestAHaircutGrowsOnAPerson
//
//	tests: Study.hairStyle, Human.Groom
//	behaviour: somebody with a head and a cut has the cut's hair in place of the
//	  study's, in plain colours a Metal tracer takes, and brows of the colour
//	  that grows; the hairline that was asked for stays
//	ft:id=manufacture.primates.cut.a_haircut_grows_on_a_person
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAHaircutGrowsOnAPerson(t *testing.T) {
	groom := &Grooming{Recede: 1, Cut: &barber.Wear{Cut: "crew", Colour: "money-piece"}}
	study := Study{Male: true, FacialHair: true, SurfaceSkin: true, Auricles: true,
		Eyes: &LivingEyes{}, Visage: &visage.Person{Man: 1}, Hair: groom}
	style, err := study.hairStyle(3)
	if err != nil {
		t.Fatal(err)
	}
	if style.Scalp != nil || style.Cut == nil || style.Cut.Line.FrontRise < .012 {
		t.Fatalf("the cut is %+v beside a scalp %+v", style.Cut, style.Scalp)
	}
	want, err := groom.Cut.Brows()
	if err != nil || style.Eyebrows.Material.Colour != want {
		t.Errorf("the brows are %v and not %v: %v", style.Eyebrows.Material.Colour, want, err)
	}
	human := headed(t, *study.Visage)
	grown, err := human.Groom(HumanHair{Cut: style.Cut})
	if err != nil {
		t.Fatal(err)
	}
	made, err := grown.At(human.points)
	if err != nil {
		t.Fatal(err)
	}
	for _, each := range made {
		if each.Material.Fibre != nil || !strings.HasPrefix(each.Material.Name, "hair, ") {
			t.Errorf("%q is not a plain hair colour", each.Material.Name)
		}
	}
	if len(made) < 2 {
		t.Errorf("two colours are %d things", len(made))
	}
}

// TestHairGrowsRoundAnEar
//
//	tests: Human.BarbersHead
//	behaviour: hair grows close over an ear and down in front of it, where the
//	  mesh keeps the skin with the ear, on a woman and on a man
//	ft:id=manufacture.primates.cut.hair_grows_round_an_ear
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestHairGrowsRoundAnEar(t *testing.T) {
	const close, burn = .014, .012 // metres over the ear, and ahead of it
	for _, who := range []visage.Person{{}, {Man: 1}} {
		head, err := headed(t, who).BarbersHead(Hairline{}, 1)
		if err != nil {
			t.Fatal(err)
		}
		var ear []maths.Vec
		for i, face := range head.Surface.Faces {
			if at := head.Surface.Points[face[0]]; head.Ear(i) && at.X > 0 {
				ear = append(ear, at)
			}
		}
		if len(ear) == 0 {
			t.Fatal("there is no ear")
		}
		box := geometry.GrowBox(maths.Box{Min: ear[0], Max: ear[0]}, ear[1:])
		over, ahead := 0, 0
		for i, face := range head.Surface.Faces {
			at := head.Surface.Points[face[0]]
			if at.X < 0 || head.Ear(i) || head.Edge(head.Surface.Chart[face[0]]) <= 0 {
				continue
			}
			if at.Y > box.Max.Y && at.Y < box.Max.Y+close &&
				at.Z > box.Min.Z && at.Z < box.Max.Z {
				over++
			}
			if at.Z > box.Max.Z && at.Z < box.Max.Z+burn &&
				at.Y > head.Eyes-burn && at.Y < head.Eyes {
				ahead++
			}
		}
		if over == 0 || ahead == 0 {
			t.Errorf("man %g: hair grows on %d faces over the ear and %d ahead of it",
				who.Man, over, ahead)
		}
	}
}

// TestNoHairGrowsOnAnEar
//
//	tests: Human.BarbersHead
//	behaviour: every face inside the groove behind an ear is told to be on it,
//	  and none that is a finger's breadth away in the skin
//	anti-test of: TestHairGrowsRoundAnEar
//	ft:id=manufacture.primates.cut.no_hair_grows_on_an_ear
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoHairGrowsOnAnEar(t *testing.T) {
	human := headed(t, visage.Person{})
	head, err := human.BarbersHead(Hairline{}, 1)
	if err != nil {
		t.Fatal(err)
	}
	known, err := theVisageSkin()
	if err != nil {
		t.Fatal(err)
	}
	for i := human.earFaces[0]; i < human.earFaces[1]; i++ {
		ring := 2.0
		for _, corner := range human.faces[i] {
			ring = min(ring, known.ear[human.worn.from[corner]])
		}
		if on := head.Ear(i); on != (ring >= 1) && math.Abs(ring-1) > onRing {
			t.Fatalf("a face at ring %.2f is on the ear: %t", ring, on)
		}
	}
	if head.Ear(human.earFaces[0]-1) || head.Ear(human.earFaces[1]) {
		t.Error("the skin past the ear is told to be ear")
	}
}

// TestAHaircutNeedsAHead
//
//	tests: Human.BarbersHead, Grooming.Validate
//	behaviour: the reference adult, who has no head of its own, is refused a
//	  haircut, and so are words the barber does not know and a hairline nobody has
//	anti-test of: TestAHaircutGrowsOnAPerson
//	ft:id=manufacture.primates.cut.a_haircut_needs_a_head
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAHaircutNeedsAHead(t *testing.T) {
	bob := &CutHair{Wear: barber.Wear{Cut: "bob"}}
	if _, err := awake(t).Groom(HumanHair{Cut: bob}); err == nil {
		t.Error("the reference head was cut")
	}
	if _, err := headed(t, visage.Person{}).BarbersHead(Hairline{FrontRise: 1}, 1); err == nil {
		t.Error("a hairline a metre up was taken")
	}
	if err := (Grooming{Cut: &barber.Wear{Cut: "bowl"}}).Validate(); err == nil {
		t.Error("a cut nobody knows was taken")
	}
}
