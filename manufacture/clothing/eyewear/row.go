// Package eyewear makes glasses: a front to an outline, a bridge, arms on
// hinges and two lenses, from a file, fitted to somebody's own head. The
// bridge rests on their nose and the arms over their ears.
//
// A file is in millimetres, as the numbers inside a pair of glasses are, for
// a head of usual width. Fitting makes the whole pair a little wider or
// narrower, as an optician hands you the next size.
package eyewear

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"maps"
	"math"
	"path"
	"slices"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// ErrEyewear is a pair that cannot be made, or that there is not.
var ErrEyewear = errors.New("wardrobe/eyewear: no such glasses")

// Row is a pair of glasses as their file says them. Sizes are millimetres.
type Row struct {
	Name string `yaml:"-"`
	// Says is the pair in a line.
	Says string `yaml:"says"`
	Lens Lens   `yaml:"lens"`
	// Outline is the wearer's left lens, going round it: how far out from
	// the nose and how far up, as shares of half its size from its middle.
	// Straight joins the places by lines, for a cut and faceted front.
	Outline  [][2]float64 `yaml:"outline"`
	Straight bool         `yaml:"straight"`
	Rim      Rim          `yaml:"rim"`
	// Tip is more rim in one direction: the upswept corner of a cat's eye.
	Tip    Tip    `yaml:"tip"`
	Bridge Bridge `yaml:"bridge"`
	// Round is how much its edges are rounded, or Bevel how much is cut
	// off them flat.
	Round float64 `yaml:"round"`
	Bevel float64 `yaml:"bevel"`
	// Facets cut its face in big flats, as glass is cut.
	Facets *Facets `yaml:"facets"`
	// Hinge is how far above the lens's middle the arms join.
	Hinge float64 `yaml:"hinge"`
	// Wrap is the radius the front is bent to round the face, and Tilt how
	// far its foot leans in to the cheeks, in degrees.
	Wrap   float64 `yaml:"wrap"`
	Tilt   float64 `yaml:"tilt"`
	Temple Temple  `yaml:"temple"`
	Made   Made    `yaml:"made"`
	Tint   Tint    `yaml:"tint"`
}

// Facets are planes ground on a front's face, two to each of so many sides
// round a lens: they fall away from a ridge along the middle of the rim, Slope
// to one. With Points the ridge is cut across too, Cut to one, into a run of
// four-sided points each about so many millimetres long.
type Facets struct {
	Sides  int     `yaml:"sides"`
	Slope  float64 `yaml:"slope"`
	Points float64 `yaml:"points"`
	Cut    float64 `yaml:"cut"`
}

// Lens is the size of one lens, the gap between the two, the radius its face
// is ground to, and its refractive index.
//
// Whole is one lens over both eyes, as a shield is: the outline goes round the
// two halves of it, the same on both sides, and in at its foot for the nose.
type Lens struct {
	Whole  bool    `yaml:"whole"`
	Wide   float64 `yaml:"wide"`
	High   float64 `yaml:"high"`
	Bridge float64 `yaml:"bridge"`
	Base   float64 `yaml:"base"`
	Index  float64 `yaml:"index"`
}

// Rim is how wide the front is round each lens, and how deep from front to
// back. With Wire it is a wire that thick, and the widths are not used.
type Rim struct {
	Top    float64 `yaml:"top"`
	Outer  float64 `yaml:"outer"`
	Bottom float64 `yaml:"bottom"`
	Nose   float64 `yaml:"nose"`
	Deep   float64 `yaml:"deep"`
	Wire   bool    `yaml:"wire"`
	// None is a wire front with no wire round its lenses: the bridge and the
	// arms are screwed to the glass.
	None bool `yaml:"none"`
}

// Tip is where, in degrees up from straight out, how much, and over how many
// degrees.
type Tip struct {
	At   float64 `yaml:"at"`
	More float64 `yaml:"more"`
	Over float64 `yaml:"over"`
}

// Bridge is how far above the lens's middle it is, how thick from top to
// foot, and how far its middle arches over its ends. Bar is a second one, as
// aviators have, at its own height. Key is the radius of a round notch cut up
// into its foot, as a keyhole is.
type Bridge struct {
	Key   float64  `yaml:"key"`
	High  float64  `yaml:"high"`
	Thick float64  `yaml:"thick"`
	Arch  float64  `yaml:"arch"`
	Bar   *float64 `yaml:"bar"`
}

// Temple is an arm: how long from the hinge round to its end, how high it is
// at the hinge and at the end, and how thick.
type Temple struct {
	Long  float64 `yaml:"long"`
	High  float64 `yaml:"high"`
	End   float64 `yaml:"end"`
	Thick float64 `yaml:"thick"`
	// Sharp is the share cut off each corner of a faceted arm.
	Sharp float64 `yaml:"sharp"`
	// Tips is how much of a wire arm's end is in a sleeve.
	Tips float64 `yaml:"tips"`
}

// Made is what each part is made of. A part not said is as the front is, and
// Back is the layer behind the front's, of a front laid up in two colours.
type Made struct {
	Front  Stuff  `yaml:"front"`
	Back   *Stuff `yaml:"back"`
	Temple *Stuff `yaml:"temple"`
	Tips   *Stuff `yaml:"tips"`
	Pads   *Stuff `yaml:"pads"`
	Hinge  *Stuff `yaml:"hinge"`
	Brow   *Brow  `yaml:"brow"`
	// Block is a small block of metal let into each end of the front, where
	// the arm joins.
	Block *Stuff `yaml:"block"`
	// Bridge is a round bar in place of the front's own bridge.
	Bridge *Stuff `yaml:"bridge"`
	// Flowers of cut stones are piled on the front's outer corners.
	Flowers *Flowers `yaml:"flowers"`
}

// Brow is the part of a front over each lens when it is of something else,
// between two angles up from straight out, in degrees.
type Brow struct {
	Stuff `yaml:",inline"`
	From  float64 `yaml:"from"`
	To    float64 `yaml:"to"`
}

// Stuff is one material: a colour, polished; or clear, when the colour is
// what gets through a centimetre of it; or a metal by name.
type Stuff struct {
	Colour [3]float64 `yaml:"colour"`
	Clear  bool       `yaml:"clear"`
	Metal  string     `yaml:"metal"`
	// Mirror has the colour be what it throws back face on, as a stone with
	// foil behind it does, and Back is then the stone's own.
	Mirror bool `yaml:"mirror"`
	// Glitter is how wide its flakes are, in millimetres: a lacquer full of
	// bright scraps, each facing its own way.
	Glitter float64 `yaml:"glitter"`
	// Pattern is a small lattice of Back on Colour, so many millimetres from
	// one to the next. Mottle is Back clouded all through Colour, as tortoise
	// is, in clouds so big: a cut edge shows the same clouds as the face.
	Back    [3]float64 `yaml:"back"`
	Pattern float64    `yaml:"pattern"`
	Mottle  float64    `yaml:"mottle"`
}

// Tint is the share of red, green and blue light a lens lets through at its
// top, and Fade how much of the tint is left at its foot: one is an even
// tint. Nothing said is clear glass.
type Tint struct {
	Through *[3]float64 `yaml:"through"`
	Fade    float64     `yaml:"fade"`
	// Coat is how much of each colour a coating on the lens throws back, seen
	// face on. Nothing said is plain glass, 0.04 of each.
	Coat *[3]float64 `yaml:"coat"`
}

// The thinnest and the thickest a lens may be, in millimetres. A tint fades
// as the glass gets thinner, for a lens is one glass all through; so it can
// fade no further than thinnest over thickest.
const (
	thinnest = .8
	thickest = 3.0
)

// leastFade is as far as a tint can fade.
const leastFade = thinnest / thickest

// Check refuses numbers no pair of glasses has.
func (row Row) Check() error {
	within := func(name string, value, low, high float64) error {
		if value >= low && value <= high {
			return nil
		}
		return fmt.Errorf("%w: %s has %s %g, not from %g to %g", ErrEyewear, row.Name, name, value, low, high)
	}
	if len(row.Outline) < 4 {
		return fmt.Errorf("%w: %s has an outline of %d places; four at least", ErrEyewear, row.Name, len(row.Outline))
	}
	fade := row.Tint.Fade
	if row.Tint.Through == nil {
		fade = 1
	}
	narrow, wide := 36., 66.
	if row.Lens.Whole {
		narrow, wide = 110, 160
	}
	return errors.Join(within("lens wide", row.Lens.Wide, narrow, wide), within("lens high", row.Lens.High, 18, 60),
		within("lens bridge", row.Lens.Bridge, 12, 26), within("lens base", row.Lens.Base, 60, 600),
		within("lens index", row.Lens.Index, 1.3, 1.9), within("rim deep", row.Rim.Deep, .8, 6),
		within("wrap", row.Wrap, 100, 2000), within("tilt", row.Tilt, 0, 15),
		within("temple long", row.Temple.Long, 110, 170), within("temple thick", row.Temple.Thick, .6, 6),
		within("tint fade", fade, leastFade, 1), row.convex())
}

// convex refuses a straight outline with a corner that goes in: the front is
// cut from planes.
func (row Row) convex() error {
	if !row.Straight {
		return nil
	}
	count, sign := len(row.Outline), 0.0
	for k, b := range row.Outline {
		a, c := row.Outline[(k+count-1)%count], row.Outline[(k+1)%count]
		turn := (b[0]-a[0])*(c[1]-b[1]) - (b[1]-a[1])*(c[0]-b[0])
		if turn*sign < 0 {
			return fmt.Errorf("%w: %s is straight and its outline goes in at place %d", ErrEyewear, row.Name, k+1)
		}
		sign = turn
	}
	return nil
}

// around is how many places a lens's outline is drawn by.
const around = 180

// outlined is the wearer's left lens, going round it anticlockwise as the
// numbers have it, about its own middle, in even steps.
func (row Row) outlined() []pattern.Flat {
	count := len(row.Outline)
	at := func(k int) pattern.Flat {
		one := row.Outline[(k+count)%count]
		return pattern.Flat{one[0] * row.Lens.Wide / 2, one[1] * row.Lens.High / 2}
	}
	const fine = 24
	var run []pattern.Flat
	for k := range count {
		a, b, c, d := at(k-1), at(k), at(k+1), at(k+2)
		for step := range fine {
			t := float64(step) / fine
			var one pattern.Flat
			for axis := range one {
				if row.Straight {
					one[axis] = b[axis] + t*(c[axis]-b[axis])
					continue
				}
				one[axis] = b[axis] + .5*t*(c[axis]-a[axis]+t*(2*a[axis]-5*b[axis]+4*c[axis]-d[axis]+
					t*(3*(b[axis]-c[axis])+d[axis]-a[axis])))
			}
			run = append(run, one)
		}
	}
	area := 0.0
	for k, a := range run {
		b := run[(k+1)%len(run)]
		area += a[0]*b[1] - a[1]*b[0]
	}
	if area < 0 {
		for i, j := 0, len(run)-1; i < j; i, j = i+1, j-1 {
			run[i], run[j] = run[j], run[i]
		}
	}
	return evenly(run, around)
}

// evenly is a closed line in so many even steps.
func evenly(run []pattern.Flat, steps int) []pattern.Flat {
	long := func(k int) float64 {
		a, b := run[k%len(run)], run[(k+1)%len(run)]
		return math.Hypot(b[0]-a[0], b[1]-a[1])
	}
	whole := 0.0
	for k := range run {
		whole += long(k)
	}
	var made []pattern.Flat
	gone, k := 0.0, 0
	for i := range steps {
		want := whole * float64(i) / float64(steps)
		for want > gone+long(k) {
			gone += long(k)
			k++
		}
		share := (want - gone) / long(k)
		a, b := run[k%len(run)], run[(k+1)%len(run)]
		made = append(made, pattern.Flat{a[0] + share*(b[0]-a[0]), a[1] + share*(b[1]-a[1])})
	}
	return made
}

// kept is every pair's file.
//
//go:embed pairs
var kept embed.FS

// book is every pair, by name, read once.
var book = sync.OnceValues(func() (map[string]Row, error) {
	files, err := kept.ReadDir("pairs")
	made := map[string]Row{}
	for _, file := range files {
		raw, err := kept.ReadFile(path.Join("pairs", file.Name()))
		if err != nil {
			return nil, err
		}
		row, err := Read(strings.TrimSuffix(file.Name(), ".yaml"), raw)
		if err != nil {
			return nil, err
		}
		made[row.Name] = row
	}
	return made, err
})

// Read is a pair from its file.
func Read(name string, raw []byte) (Row, error) {
	row := Row{Name: name}
	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	if err := strict.Decode(&row); err != nil {
		return row, fmt.Errorf("%w: %s: %w", ErrEyewear, name, err)
	}
	return row, row.Check()
}

// Names are every pair of the wardrobe's, in order.
func Names() ([]string, error) {
	all, err := book()
	return slices.Sorted(maps.Keys(all)), err
}

// Named is a pair of the wardrobe.
func Named(name string) (Row, error) {
	all, err := book()
	if err != nil {
		return Row{}, err
	}
	row, ok := all[name]
	if !ok {
		return Row{}, fmt.Errorf("%w: %q", ErrEyewear, name)
	}
	return row, nil
}
