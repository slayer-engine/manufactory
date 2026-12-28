// Package pelage is fur as numbers: how long, how thick and how dense a coat
// is, which way it lies over a body, and where it thins.
//
// It grows real strands on a posed skin, with bioforms/hair. Each strand is
// round and shaded as it is, so a coat of them shines across the way it lies,
// parts where the lie parts, and is soft at the edge against the light. None
// of it needs a fibre model, so any renderer that draws triangles draws it.
package pelage

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Place is a point or a way at rest, as a book writes it.
type Place [3]float64

// vec is the place as a vector.
func (at Place) vec() maths.Vec { return maths.V(at[0], at[1], at[2]) }

// Stroke is one pass of the brush: near At, out to about Reach metres, the
// hair lies Toward. A paired one is brushed again across the middle.
type Stroke struct {
	Name   string  `yaml:"name"`
	At     Place   `yaml:"at"`
	Toward Place   `yaml:"toward"`
	Reach  float64 `yaml:"reach"`
	Paired bool    `yaml:"paired"`
}

// Whorl is a place the hair turns out from, as at a dog's chest or rump.
// Twist is how far it winds as it leaves, in degrees: nought is straight out.
// Strong is how far it overrules the strokes, one being as much as a stroke.
type Whorl struct {
	Name   string  `yaml:"name"`
	At     Place   `yaml:"at"`
	Reach  float64 `yaml:"reach"`
	Twist  float64 `yaml:"twist"`
	Strong float64 `yaml:"strong"`
	Paired bool    `yaml:"paired"`
}

// Patch is a place where the coat is not as it is elsewhere: an egg at rest,
// its edge as soft as Soft, in which the length and the density are these
// shares of the coat's own. Density nought is bare skin.
type Patch struct {
	Name    string  `yaml:"name"`
	At      Place   `yaml:"at"`
	Size    Place   `yaml:"size"`
	Soft    float64 `yaml:"soft"`
	Length  float64 `yaml:"length"`
	Density float64 `yaml:"density"`
	Paired  bool    `yaml:"paired"`
}

// Guard is the few long hairs that stand past the rest and make the edge of an
// animal soft against the light. Left out, a coat has none.
type Guard struct {
	Share  float64 `yaml:"share"`  // of the strands, that are guard hairs
	Length float64 `yaml:"length"` // in times the rest's
	Lift   float64 `yaml:"lift"`   // how much further off the skin at the root
}

// The most guard hairs may be: past this they are the coat. Chosen.
const (
	mostGuards = .3
	mostGuard  = 4.  // times the rest's length
	mostRaised = 45. // degrees further off the skin
	guardLacks = .3  // of its length, that a guard hair may lack
)

// checked is whether there are none, or they can be grown.
func (one Guard) checked() bool {
	return one == Guard{} || one.Share > 0 && one.Share <= mostGuards &&
		one.Length >= 1 && one.Length <= mostGuard &&
		one.Lift >= 0 && one.Lift <= mostRaised
}

// Coat is one animal's fur. Lengths are metres, and angles degrees.
type Coat struct {
	Length  float64 `yaml:"length"`
	Radius  float64 `yaml:"radius"`  // of a strand at its root
	Density float64 `yaml:"density"` // strands to the square metre
	Lift    float64 `yaml:"lift"`    // off the skin at the root
	Settle  float64 `yaml:"settle"`  // off the skin at the tip; less than nought bends down
	Stray   float64 `yaml:"stray"`   // how far one strand leaves its neighbours' way
	Drift   float64 `yaml:"drift"`   // how far whole tufts do
	Tuft    float64 `yaml:"tuft"`    // how wide a tuft is
	Ragged  float64 `yaml:"ragged"`  // the share of its length a strand may lack
	Bends   int     `yaml:"bends"`   // the pieces a strand is made of
	Gloss   float64 `yaml:"gloss"`
	Satin   float64 `yaml:"satin"`
	Sleek   float64 `yaml:"sleek"` // how far the coat shines as one surface, not hair by hair
	Guard   Guard   `yaml:"guard"`

	Strokes []Stroke `yaml:"strokes"`
	Whorls  []Whorl  `yaml:"whorls"`
	Patches []Patch  `yaml:"patches"`

	least float64 // no hair is drawn thinner; what the picture asks, not the animal
}

// Skin is a body to grow on: its points as posed, where each was at rest, and
// faces wound to face outward. The coat is combed and painted at rest.
type Skin struct {
	Points, Rest []maths.Vec
	Faces        [][3]int
}

// ErrCoat is a coat that cannot be grown.
var ErrCoat = errors.New("pelage: a coat needs a length of up to 1 m, a radius " +
	"under a tenth of it, a density over nought, angles of -90 to 90, 2 to 16 " +
	"bends, shares of 0 to 1, a tuft over nought, and one stroke or more")

// share is whether a number is from nought to one.
func share(v float64) bool { return v >= 0 && v <= 1 }

// Validate says whether the coat can be grown.
func (coat Coat) Validate() error {
	angle := func(v float64) bool { return v >= -90 && v <= 90 }
	good := coat.Length > 0 && coat.Length <= 1 && coat.Radius > 0 &&
		coat.Radius < coat.Length/10 && coat.Density > 0 &&
		!math.IsInf(coat.Density, 0) && coat.Lift >= 0 && angle(coat.Lift) &&
		angle(coat.Settle) && coat.Stray >= 0 && angle(coat.Stray) &&
		coat.Drift >= 0 && angle(coat.Drift) && coat.Tuft > 0 &&
		share(coat.Ragged) && coat.Bends >= 2 && coat.Bends <= 16 &&
		share(coat.Gloss) && share(coat.Satin) && share(coat.Sleek) && len(coat.Strokes) > 0
	if !good {
		return ErrCoat
	}
	if !coat.Guard.checked() {
		return fmt.Errorf("%w: guard needs a share of up to %g, a length of 1 to "+
			"%g and a lift of up to %g", ErrCoat, mostGuards, mostGuard, mostRaised)
	}
	for _, one := range coat.Strokes {
		if !(one.Reach > 0) || !(one.Toward.vec().Len() > 0) {
			return fmt.Errorf("%w: stroke %q needs a reach and a way", ErrCoat, one.Name)
		}
	}
	for _, one := range coat.Whorls {
		if !(one.Reach > 0) || !(one.Strong > 0) {
			return fmt.Errorf("%w: whorl %q needs a reach and a strength", ErrCoat, one.Name)
		}
	}
	for _, one := range coat.Patches {
		if !(one.Size[0] > 0 && one.Size[1] > 0 && one.Size[2] > 0 && one.Soft > 0 &&
			one.Length > 0 && one.Length <= 4 && one.Density >= 0 && one.Density <= 4) {
			return fmt.Errorf("%w: patch %q needs sizes, a soft edge, a length "+
				"over 0 and up to 4, and a density of 0 to 4", ErrCoat, one.Name)
		}
	}
	return nil
}

// Coarser is the coat for further off: one strand for every few, each as much
// wider, so that it covers the skin as well and shines the same way.
func (coat Coat) Coarser(few float64) Coat {
	coat.Density /= few
	coat.Radius *= few
	return coat
}

// AtLeast is the coat with no hair drawn thinner than a width, in metres, and
// as many fewer as that makes them wider: see hair.Groom.Thinned. For a coat
// that will be seen from further off as well, it is the width when nearest.
func (coat Coat) AtLeast(width float64) Coat {
	coat.least = width
	return coat
}

// near is how much something at a distance counts, by its reach.
func near(gap, reach float64) float64 { return math.Exp(-gap * gap / (reach * reach)) }

// across is a place on the other side of the animal.
func across(at maths.Vec) maths.Vec { return maths.V(at.X, at.Y, -at.Z) }

// sides is a place and a way, and again across the middle if paired.
func sides(at, way maths.Vec, paired bool) [][2]maths.Vec {
	if !paired {
		return [][2]maths.Vec{{at, way}}
	}
	return [][2]maths.Vec{{at, way}, {across(at), across(way)}}
}

// Lie is the way the hair lies at a rest point of skin that faces out. It is
// along the skin, and of length one, or nought where the lie has no way: at
// the middle of a whorl.
func (coat Coat) Lie(at, out maths.Vec) maths.Vec {
	sum, whole := maths.Vec{}, 0.
	for _, one := range coat.Strokes {
		for _, side := range sides(one.At.vec(), one.Toward.vec().Unit(), one.Paired) {
			// the tail keeps a place far from every stroke from having no way
			much := near(at.Sub(side[0]).Len(), one.Reach) +
				1e-6/(1+at.Sub(side[0]).Len()/one.Reach)
			sum = sum.Add(side[1].Scale(much))
			whole += much
		}
	}
	way := sum.Scale(1 / whole)
	for _, one := range coat.Whorls {
		for number, side := range sides(one.At.vec(), maths.Vec{}, one.Paired) {
			gap := at.Sub(side[0])
			gap = gap.Sub(out.Scale(gap.Dot(out)))
			much := one.Strong * near(at.Sub(side[0]).Len(), one.Reach)
			turn := one.Twist * math.Pi / 180
			if number == 1 {
				turn = -turn
			}
			away := gap.Unit()
			away = away.Scale(math.Cos(turn)).Add(out.Cross(away).Scale(math.Sin(turn)))
			held := math.Min(1, much)
			way = way.Scale(1 - held).Add(away.Scale(much))
		}
	}
	return way.Sub(out.Scale(way.Dot(out))).Unit()
}

// Here is the shares of the coat's length and density at a rest point.
func (coat Coat) Here(at maths.Vec) (length, density float64) {
	length, density = 1, 1
	for _, one := range coat.Patches {
		for _, side := range sides(one.At.vec(), maths.Vec{}, one.Paired) {
			gap := at.Sub(side[0])
			far := maths.V(gap.X/one.Size[0], gap.Y/one.Size[1], gap.Z/one.Size[2]).Len()
			much := maths.Smooth(0, 1, (1-far)/one.Soft)
			length += (one.Length - length) * much
			density += (one.Density - density) * much
		}
	}
	return length, density
}

// Grow is the coat on a skin, in the paint given. The paint is read at the
// rest point of each strand's root, so a strand is one colour from end to end.
func (coat Coat) Grow(skin Skin, paint texture.Texture, seed uint64) ([]thing.Thing, error) {
	grown, err := coat.Root(skin, paint, seed)
	if err != nil {
		return nil, err
	}
	made, err := grown.AtLeast(skin.Points, coat.least)
	if err != nil {
		return nil, fmt.Errorf("pelage: %w", err)
	}
	return made, nil
}

// Root is the coat's roots set in a skin, for a skin that will be moved: At
// builds the same hairs on its corners wherever they have gone. A coat rooted
// again for every pose is another coat every time, and seems to boil.
func (coat Coat) Root(skin Skin, paint texture.Texture, seed uint64) (*hair.Groom, error) {
	if err := coat.Validate(); err != nil {
		return nil, err
	}
	most := 1.
	for _, one := range coat.Patches {
		most = math.Max(most, one.Density)
	}
	layer := hair.Layer{Seed: seed, Density: coat.Density * most,
		Segments: coat.Bends, Sides: 3, Sleek: coat.Sleek,
		Material: &thing.Material{Name: "fur", Texture: paint, Gloss: coat.Gloss,
			Satin: coat.Satin, Index: 1.55},
		Profile: func(site hair.Site) hair.Strand { return coat.strand(site, most, seed) }}
	grown, err := hair.New(hair.Surface{Points: skin.Points, Chart: skin.Rest,
		Faces: skin.Faces}, []hair.Layer{layer})
	if err != nil {
		return nil, fmt.Errorf("pelage: %w", err)
	}
	if grown, err = grown.Thinned(coat.least); err != nil {
		return nil, fmt.Errorf("pelage: %w", err)
	}
	return grown, nil
}

// strand is the one hair rooted at a site. most is the share of the coat's
// density that the sites were thrown at.
func (coat Coat) strand(site hair.Site, most float64, seed uint64) hair.Strand {
	const degree = math.Pi / 180
	at := site.Chart
	draw := func(which uint64) float64 {
		return noise.Hash3(seed+which, int64(site.Face), int64(site.Weights[1]*(1<<40)),
			int64(site.Weights[2]*(1<<40)))
	}
	even := func(which uint64) float64 { return draw(which) + draw(which+1) - 1 }
	length, density := coat.Here(at)
	lie := coat.Lie(at, site.ChartNormal)
	turn := degree * (coat.Stray*even(11) + 2*coat.Drift*noise.Gradient(seed+13,
		at.X/coat.Tuft, at.Y/coat.Tuft, at.Z/coat.Tuft))
	lie = lie.Scale(math.Cos(turn)).
		Add(site.ChartNormal.Cross(lie).Scale(math.Sin(turn)))
	lift := degree * coat.Lift * (1 + .6*even(15))
	long := coat.Length * length * (1 - coat.Ragged*draw(17))
	if draw(21) < coat.Guard.Share {
		long = coat.Length * length * coat.Guard.Length * (1 - guardLacks*draw(17))
		lift += degree * coat.Guard.Lift
	}
	return hair.Strand{Coverage: density / most, Flow: site.ChartFlow(lie),
		Length: long, Radius: math.Min(coat.Radius*(.8+.4*draw(18)), long/10),
		RootLift: math.Max(0, math.Min(math.Pi/2, lift)),
		TipLift:  degree * coat.Settle, Sweep: degree * coat.Stray * even(19)}
}
