package finish

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// The smaller sizes of buckles and buttons, in metres. All picked.
const (
	wire       = .0017 // half the thickness of a buckle's wire
	wireSides  = 10
	buttonHigh = .0042
	spokes     = 32
	seated     = .0004 // how far off the cloth hard things sit
)

// metals are the hard things' own materials, by the name a pattern gives.
// There is no measured brass in the book, so brass is gold's own colours,
// dulled.
func metals(name string) *thing.Material {
	switch name {
	case "copper":
		return &thing.Material{Colour: maths.RGB(.40, .19, .11), Metal: thing.Copper(), Gloss: .60, Satin: .38}
	case "steel":
		return &thing.Material{Colour: maths.RGB(.36, .36, .36), Metal: thing.Titanium(), Gloss: .85, Satin: .25}
	case shell:
		return &thing.Material{Colour: maths.RGB(.72, .69, .62), Gloss: .8, Index: 1.6, Satin: .3}
	}
	return &thing.Material{Colour: maths.RGB(.42, .30, .12), Metal: thing.Gold(), Gloss: .62, Satin: .34}
}

// Hard is a hard thing's own material, by the name a pattern gives, for what
// is made elsewhere: copper, steel, shell, or brass.
func Hard(name string) *thing.Material { return metals(name) }

// Mirrored is a surface that throws back just so much of each colour face on,
// and more at a slant, as every one does: Fresnel's equations turned round for
// an index.
func Mirrored(share [3]float64) *thing.Metal {
	made := &thing.Metal{}
	for k, one := range share {
		root := math.Sqrt(min(max(one, .0005), .97))
		made.N[k] = (1 + root) / (1 - root)
	}
	return made
}

// metal puts one hard thing on a place.
func (made *finisher) metal(one pattern.Trim, here spot) error {
	if len(one.Size) == 0 {
		return fmt.Errorf("%w: a button or a buckle wants a size", ErrFinish)
	}
	here.at = here.at.Add(here.out.Scale(seated))
	garment := made.sheet.Cut.Garment.Name
	var done []thing.Thing
	var err error
	stuff := metals(one.Button + one.Rivet) // it is one or the other
	if one.Colour != nil {
		stuff.Colour = light(*one.Colour)
	}
	switch {
	case one.Rivet != "":
		done, err = lathed(here, dome(one.Size[0]/2), stuff, garment+" rivet")
	case one.Button == shell:
		done, err = lathed(here, dished(one.Size[0]/2), stuff, garment+" button")
	case one.Button != "":
		done, err = lathed(here, tack(one.Size[0]/2), stuff, garment+" button")
	case len(one.Size) < 2:
		return fmt.Errorf("%w: a buckle wants a width and a height", ErrFinish)
	case one.Buckle == "ring":
		done, err = ring(here, one.Size[0], one.Size[1], garment+" buckle")
	default:
		done, err = slide(here, one.Size[0], one.Size[1], garment+" buckle")
	}
	made.made = append(made.made, done...)
	return err
}

// shell is what a sewn-on button is made of.
const shell = "shell"

// dished is a sewn-on button's outline: a flat disc with a sunk middle.
func dished(radius float64) [][2]float64 {
	high := .16 * radius
	return [][2]float64{{0, .62 * high}, {.52 * radius, .62 * high}, {.60 * radius, .92 * high}, {.88 * radius, high},
		{.98 * radius, .78 * high}, {radius, .45 * high}, {.96 * radius, .1 * high}, {.90 * radius, -seated}, {0, -seated}}
}

// dome is a rivet's outline: out from the middle, and up.
func dome(radius float64) [][2]float64 {
	high := .42 * radius
	return [][2]float64{{0, high}, {.35 * radius, .95 * high}, {.68 * radius, .72 * high}, {.90 * radius, .38 * high},
		{radius, .10 * high}, {radius, -seated}, {0, -seated}}
}

// tack is a work button's outline: a rolled rim round a sunk middle.
func tack(radius float64) [][2]float64 {
	high := buttonHigh
	return [][2]float64{{0, .62 * high}, {.55 * radius, .60 * high}, {.66 * radius, .66 * high}, {.74 * radius, .92 * high},
		{.84 * radius, high}, {.94 * radius, .90 * high}, {radius, .66 * high}, {.95 * radius, .40 * high},
		{.62 * radius, .28 * high}, {.45 * radius, -seated}, {0, -seated}}
}

// lathed turns an outline about a place's way out.
func lathed(here spot, line [][2]float64, material *thing.Material, name string) ([]thing.Thing, error) {
	one := &skin{}
	last := len(line) - 1
	top := one.add(here.at.Add(here.out.Scale(line[0][1])), maths.Vec{}, here.out)
	for k := 1; k < last; k++ {
		for turn := range spokes {
			sine, cosine := math.Sincos(2 * math.Pi * float64(turn) / spokes)
			aside := here.right.Scale(cosine).Add(here.up.Scale(sine))
			a, b := line[k-1], line[k+1]
			out := aside.Scale(a[1] - b[1]).Add(here.out.Scale(b[0] - a[0]))
			one.add(here.at.Add(aside.Scale(line[k][0])).Add(here.out.Scale(line[k][1])), maths.Vec{}, out)
		}
	}
	foot := one.add(here.at.Add(here.out.Scale(line[last][1])), maths.Vec{}, here.out.Neg())
	ring := func(k, turn int) int { return 1 + (k-1)*spokes + turn%spokes }
	handed := here.right.Cross(here.up).Dot(here.out) > 0
	face := func(a, b, c int) {
		if !handed {
			b, c = c, b
		}
		one.faces = append(one.faces, [3]int{a, b, c})
	}
	for turn := range spokes {
		face(top, ring(1, turn), ring(1, turn+1))
		face(foot, ring(last-1, turn+1), ring(last-1, turn))
		for k := 1; k < last-1; k++ {
			face(ring(k, turn), ring(k+1, turn), ring(k+1, turn+1))
			face(ring(k, turn), ring(k+1, turn+1), ring(k, turn+1))
		}
	}
	material.Name = name
	done, err := one.thing(material)
	return []thing.Thing{done}, err
}

// ring is a plain ring that both ends of a belt are looped round.
func ring(here spot, wide, high float64, name string) ([]thing.Thing, error) {
	const bends = 40
	var loop []maths.Vec
	for step := range bends {
		sine, cosine := math.Sincos(2 * math.Pi * float64(step) / bends)
		loop = append(loop, here.at.Add(here.right.Scale(cosine*(wide/2-wire))).
			Add(here.up.Scale(sine*(high/2-wire))).Add(here.out.Scale(wire)))
	}
	metal := metals("brass")
	metal.Name = name
	done, err := wired(loop, true, metal)
	return []thing.Thing{done}, err
}

// slide is a buckle a strap runs through: a frame of wire with a bar.
func slide(here spot, wide, high float64, name string) ([]thing.Thing, error) {
	const corner, bends = .005, 6
	place := func(x, y float64) maths.Vec {
		return here.at.Add(here.right.Scale(x)).Add(here.up.Scale(y)).Add(here.out.Scale(wire))
	}
	var loop []maths.Vec
	for k, middle := range [4][2]float64{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}} {
		for step := range bends {
			sine, cosine := math.Sincos(math.Pi / 2 * (float64(k) + float64(step)/(bends-1)))
			loop = append(loop, place(middle[0]*(wide/2-corner)+corner*cosine, middle[1]*(high/2-corner)+corner*sine))
		}
	}
	metal := metals("brass")
	metal.Name = name
	frame, err := wired(loop, true, metal)
	if err != nil {
		return nil, err
	}
	bar, err := wired([]maths.Vec{place(-wide/2, 0), place(0, 0), place(wide/2, 0)}, false, metal)
	return []thing.Thing{frame, bar}, err
}

// wired is a round wire along a run of places, closed or open at its ends.
func wired(run []maths.Vec, closed bool, material *thing.Material) (thing.Thing, error) {
	one := &skin{}
	count := len(run)
	var before maths.Vec
	for k, at := range run {
		a, b := run[max(k-1, 0)], run[min(k+1, count-1)]
		if closed {
			a, b = run[(k+count-1)%count], run[(k+1)%count]
		}
		along := b.Sub(a).Unit()
		side := before.Sub(along.Scale(before.Dot(along)))
		if side.Len() < .1 {
			side = along.Cross(maths.V(.31, .62, .72))
		}
		side = side.Unit()
		before = side
		up := along.Cross(side)
		for turn := range wireSides {
			sine, cosine := math.Sincos(2 * math.Pi * float64(turn) / wireSides)
			out := side.Scale(cosine).Add(up.Scale(sine))
			one.add(at.Add(out.Scale(wire)), maths.Vec{}, out)
		}
	}
	steps := count - 1
	if closed {
		steps = count
	}
	for k := range steps {
		for turn := range wireSides {
			a, b := k*wireSides+turn, k*wireSides+(turn+1)%wireSides
			c, d := (k+1)%count*wireSides+(turn+1)%wireSides, (k+1)%count*wireSides+turn
			one.faces = append(one.faces, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	return one.thing(material)
}
