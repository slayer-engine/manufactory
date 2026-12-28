package assess

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeMarkFaint is lettering, or a badge, that cannot be read when the whole
// model is looked at: too like what it lies on, or too thin.
const CodeMarkFaint = "mark-faint"

const (
	// markContrast is the least the lighter of a mark and its ground may be,
	// as so many times the darker, each with a twentieth added for the light
	// that every surface gives back. Red on the same red is 1.
	markContrast = 1.5
	markHaze     = .05
	// markTint is how far apart two tints are that a patch is told by, though
	// it is as bright as what it lies on: brass on silver is .3, and a stroke
	// is too thin to be told so.
	markTint = .15
	// markPixels is how many across a whole model is drawn, and markThick
	// how many a stroke must cover to be a line and not a stain.
	markPixels = 1600
	markThick  = 1.5
	// markRound is how far round a word its ground is looked for, in metres.
	markRound = .01
)

// markFamilies are the names, before the stroke, of what is there to be read.
var markFamilies = []string{"badge", "letter", "lettering", "script"}

// FaintCriterion asks of lettering whether it can be read where it lies.
func FaintCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.faint",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			return faint(subject), nil
		})
}

// word is the strokes of one brightness under one family name.
type word struct {
	family string
	first  string // the path of its first stroke
	bright float64
	tint   maths.Vec
	thin   float64      // its thinnest line, or nought when it has none
	own    map[int]bool // its strokes, by their place among the parts
	box    maths.Box
}

// faint is each word that cannot be read.
func faint(subject sassess.Subject) []sassess.Finding {
	var words []*word
	var parts []LookPart
	for _, ref := range subject.Parts() {
		part, known := ref.Value.(LookPart)
		if !known {
			continue
		}
		parts = append(parts, part)
		family, _, split := strings.Cut(ref.Path, "/")
		if !part.Mark || !split || !slices.Contains(markFamilies, family) {
			continue
		}
		index := slices.IndexFunc(words, func(one *word) bool {
			return one.family == family && one.bright == part.Bright &&
				apart(one.box, ref.Bounds) < markRound*10
		})
		if index < 0 {
			words = append(words, &word{family: family, first: ref.Path,
				bright: part.Bright, tint: part.Tint, box: ref.Bounds, own: map[int]bool{}})
			index = len(words) - 1
		}
		one := words[index]
		one.box = joined(one.box, ref.Bounds)
		one.own[len(parts)-1] = true
		if part.Wide > 0 && (one.thin == 0 || part.Wide < one.thin) {
			one.thin = part.Wide
		}
	}
	if len(words) == 0 {
		return nil
	}
	seen := looks(parts, subject.Bounds())
	size := subject.Bounds().Max.Sub(subject.Bounds().Min)
	pixel := max(size.X, size.Y, size.Z) / markPixels
	var found []sassess.Finding
	for _, one := range words {
		found = append(found, one.trouble(seen, parts, pixel)...)
	}
	return found
}

// trouble is what keeps a word from being read.
func (one *word) trouble(seen []look, parts []LookPart,
	pixel float64) []sassess.Finding {
	var found []sassess.Finding
	made := func(quantity, unit string, measured, limit float64, message,
		hint string) {
		found = append(found, sassess.Finding{Code: CodeMarkFaint,
			Severity: sassess.SeverityWarning, PartPath: one.first,
			Region: regionOf(one.box), Measurement: sassess.Measurement{
				Quantity: quantity, Unit: unit, Measured: measured,
				Limit: limit, Minimum: true},
			Message: message, Hint: hint})
	}
	middle := middle(one.box)
	where := fmt.Sprintf("the %s at [%.2f, %.2f, %.2f]", one.family, middle.X,
		middle.Y, middle.Z)
	if ground, known := one.ground(seen, parts); known && (one.thin > 0 ||
		ground.Tint.Sub(one.tint).Len() < markTint) {
		ground := ground.Bright
		light, dark := max(ground, one.bright)+markHaze,
			min(ground, one.bright)+markHaze
		if ratio := light / dark; ratio < markContrast {
			under := (ground+markHaze)/markContrast - markHaze
			over := (ground+markHaze)*markContrast - markHaze
			way := fmt.Sprintf("brighter than %.2f", over)
			if under > .02 {
				way = fmt.Sprintf("darker than %.2f, or %s", under, way)
			}
			made("contrast", "times", ratio, markContrast, fmt.Sprintf(
				"%s cannot be read: its brightness is %.2f and what it lies on "+
					"is %.2f", where, one.bright, ground), fmt.Sprintf(
				"Give every part named %s/ there another finish, or a colour: "+
					"[red, green, blue], %s. Brightness is 0.2 of red, 0.7 of "+
					"green and 0.1 of blue. window-glass is 0.04, dark 0.07, "+
					"gunmetal 0.25, metal 0.67, chrome 0.76.", one.family, way))
		}
	}
	if least := markThick * pixel; one.thin > 0 && one.thin < least {
		made("stroke", "m", one.thin, least, fmt.Sprintf("%s is drawn in lines "+
			"%.1f mm wide, too thin to be seen when the whole model is", where,
			1000*one.thin), fmt.Sprintf("Set wide: %.4f or more on every part "+
			"named %s/ there, and make each letter at least %.0f mm high.",
			math.Ceil(least*2000)/2000, one.family, 7000*least))
	}
	return found
}

// ground is how bright the parts round a word's strokes are, from the side it
// is seen best, and whether any is seen.
func (one *word) ground(seen []look, parts []LookPart) (LookPart, bool) {
	var best []LookPart
	for i := range seen {
		view := &seen[i]
		var here []LookPart
		span := func(way maths.Vec) (float64, float64) {
			a, b := one.box.Min.Dot(way), one.box.Max.Dot(way)
			return min(a, b) - markRound, max(a, b) + markRound
		}
		left, right := span(view.right)
		low, high := span(view.up)
		back, front := span(view.toward)
		for row := max(0, int((low-view.low[1])/view.pitch)); row <= min(
			view.high-1, int((high-view.low[1])/view.pitch)); row++ {
			for column := max(0, int((left-view.low[0])/view.pitch)); column <=
				min(view.wide-1, int((right-view.low[0])/view.pitch)); column++ {
				met := view.at(column, row)
				if met.part >= 0 && !one.own[met.part] &&
					met.deep >= back && met.deep <= front {
					here = append(here, parts[met.part])
				}
			}
		}
		if len(here) > len(best) {
			best = here
		}
	}
	if len(best) == 0 {
		return LookPart{}, false
	}
	slices.SortFunc(best, func(a, b LookPart) int {
		return cmp.Compare(a.Bright, b.Bright)
	})
	return best[len(best)/2], true
}
