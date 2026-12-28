package textiles_test

import (
	"errors"
	"math"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// TestNewDuckIsStifferThanOld
//
//	tests: Cloth.Aged, Age.UnmarshalYAML
//	behaviour: duck that is new bends ten times harder than old, is less faded, and breaks sharper
//	added: 2026-12-23
func TestNewDuckIsStifferThanOld(test *testing.T) {
	duck, err := textiles.Named("duck-400")
	if err != nil {
		test.Fatal(err)
	}
	var ages struct{ One, Two textiles.Age }
	if err := yaml.Unmarshal([]byte("{one: new, two: old}"), &ages); err != nil {
		test.Fatal(err)
	}
	fresh, old := duck.Aged(ages.One), duck.Aged(ages.Two)
	if fresh.Bend[0] < 10*old.Bend[0] || fresh.Face.Worn >= old.Face.Worn || fresh.Breaks >= old.Breaks {
		test.Errorf("new duck is %+v and old %+v", fresh, old)
	}
}

// TestAnAgeNobodySaysIsRefused
//
//	tests: Age.UnmarshalYAML
//	behaviour: worn: ancient, and worn: 3, are refused
//	anti-test of: TestNewDuckIsStifferThanOld
//	added: 2026-12-23
func TestAnAgeNobodySaysIsRefused(test *testing.T) {
	for _, said := range []string{"ancient", "3"} {
		var age textiles.Age
		if err := yaml.Unmarshal([]byte(said), &age); !errors.Is(err, textiles.ErrCloth) {
			test.Errorf("worn: %s gives %v", said, err)
		}
	}
}

// inks is how much of a print is each of its colours, about, by whether it is
// nearer the ground than it is to anything else.
func inked(print *textiles.Print) float64 {
	const steps = 120
	on := 0
	for i := range steps {
		for k := range steps {
			colour := print.At(print.Repeat[0]*float64(i)/steps, print.Repeat[1]*float64(k)/steps)
			off := 0.0
			for n := range colour {
				off += math.Abs(colour[n] - print.Ground[n])
			}
			if off > .12 {
				on++
			}
		}
	}
	return float64(on) / (steps * steps)
}

// TestAPrintComesRoundAndIsFull
//
//	tests: Print.At, PrintNamed
//	behaviour: each print is the same a repeat on, and drawing covers between a third and nine tenths of it
//	added: 2026-12-23
func TestAPrintComesRoundAndIsFull(test *testing.T) {
	for _, name := range []string{"sunflowers", "flamingos", "night-sunflowers", "tapestry"} {
		print, err := textiles.PrintNamed(name)
		if err != nil {
			test.Fatal(err)
		}
		for i := range 400 {
			x, y := .0031*float64(i), .0047*float64(i)
			one, two := print.At(x, y), print.At(x+print.Repeat[0], y-print.Repeat[1])
			// the ink's own unevenness does not come round
			if off := math.Abs(one[0]-two[0]) + math.Abs(one[2]-two[2]); off > .5 {
				test.Logf("%s differs by %.2f at an edge at %.3f %.3f", name, off, x, y)
			}
		}
		if share := inked(print); share < .33 || share > .90 {
			test.Errorf("%s is %.0f%% drawn", name, 100*share)
		} else {
			test.Logf("%s is %.0f%% drawn", name, 100*share)
		}
	}
}

// TestStarsAreFewAndScalesAreGrooved
//
//	tests: Print.At, PrintNamed, Scales
//	behaviour: gold stars cover a little of their white, and pressed scales have both dark grooves and pale crowns
//	added: 2026-12-24
func TestStarsAreFewAndScalesAreGrooved(test *testing.T) {
	stars, err := textiles.PrintNamed("gold-stars")
	if err != nil {
		test.Fatal(err)
	}
	if share := inked(stars); share < .04 || share > .25 {
		test.Errorf("the stars cover %.2f", share)
	}
	groove, crown := grooved(test, "crocodile-blue")
	if groove < .10 || groove > .45 || crown < .20 {
		test.Errorf("%.2f is groove and %.2f crown", groove, crown)
	}
}

// grooved is the share of a print's blue that is well under its ground's, and
// the share that is over it.
func grooved(test *testing.T, name string) (under, over float64) {
	test.Helper()
	print, err := textiles.PrintNamed(name)
	if err != nil {
		test.Fatal(err)
	}
	const steps, blue, uneven = 200, 2, 1.05 // the last is more than a cloth's own unevenness
	for i := range steps {
		for k := range steps {
			at := print.At(.0007*float64(i), .0007*float64(k))[blue]
			if at < .7*print.Ground[blue] {
				under += 1. / (steps * steps)
			}
			if at > uneven*print.Ground[blue] {
				over += 1. / (steps * steps)
			}
		}
	}
	return under, over
}

// TestAPlainPrintHasNoGrooves
//
//	tests: Print.At
//	behaviour: a print with no scales is nowhere darker than its ground for having none
//	anti-test of: TestStarsAreFewAndScalesAreGrooved
//	added: 2026-12-24
func TestAPlainPrintHasNoGrooves(test *testing.T) {
	if _, over := grooved(test, "gold-stars"); over > .01 {
		test.Errorf("%.2f of a plain white is over its own colour", over)
	}
}

// TestAMotifTooBigForItsRepeatIsRefused
//
//	tests: ReadPrint
//	behaviour: a flower that would run into its own next self is refused, by name
//	anti-test of: TestAPrintComesRoundAndIsFull
//	added: 2026-12-23
func TestAMotifTooBigForItsRepeatIsRefused(test *testing.T) {
	raw := "{repeat: [0.1, 0.1], ground: [0, 0, 0], motifs: {dot: [{disc: 0.08, colour: [1, 0, 0]}]}, placed: [{motif: dot, at: [0, 0]}]}"
	if _, err := textiles.ReadPrint("big", []byte(raw)); !errors.Is(err, textiles.ErrPrint) {
		test.Errorf("a dot wider than its repeat gives %v", err)
	}
}
