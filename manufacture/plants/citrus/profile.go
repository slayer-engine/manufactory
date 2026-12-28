// Package citrus grows citrus trees as they are kept in a tub: a short trunk
// on a graft, a head clipped once and grown out since, and flowers, green
// fruit and ripe fruit on it together. A species is a row of its book.
package citrus

import (
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/profilecheck"
	"github.com/slayer-engine/scrith/maths"
)

// BookName is the name the embedded book is read under.
const BookName = "citrus-profiles.yaml"

//go:embed profiles.yaml
var embedded []byte

// Embedded is a copy of the book built into the package.
func Embedded() []byte { return slices.Clone(embedded) }

// ErrProfile is a row no citrus could be grown from.
var ErrProfile = errors.New("manufacture: not a citrus that can be grown")

// Trunk is the stem below the head. Girth is its radius over the graft, which
// swells by Bulge at Graft above the soil.
type Trunk struct {
	Clear, Girth, Lean, Graft, Bulge float64
}

// Head is how the crown is grown. Wide and Tall are the half sizes it was
// clipped to, and GrownOut how far shoots have run past that since.
type Head struct {
	Wide, Tall  float64
	GrownOut    float64 `yaml:"grown-out"`
	Limbs       int
	Spread      float64
	Orders      int
	Fork, Limb  float64
	Contraction float64
	// Crowding is how near a twig may grow to others before it gives up.
	// It is what makes gaps.
	Crowding float64
	// Twig is the finest twig's radius, and Pipe the exponent by which the
	// branches over a fork add up to the one under it.
	Twig, Pipe float64
}

// Leaf is one leaf. Width is a share of its length, Wing half the width of
// its winged stalk, and Teeth how far its edge goes in and out.
type Leaf struct {
	Length                 [2]float64
	Width, Internode, Turn float64
	Teeth, Wing, Stalk     float64
	Recurve, Fold          float64
}

// Thorn is the thorns in the leaves' axils, on a Share of them.
type Thorn struct{ Length, Share float64 }

// Fruit is the fruit's size and how many hang at each age. Width and Nipple
// are shares of its length.
type Fruit struct {
	Length               [2]float64
	Width, Nipple, Stalk float64
	Ripe, Turning, Green int
	Fruitlets            int
}

// Flower is a petal's length and how many flowers are open and in bud.
type Flower struct {
	Petal      float64
	Open, Buds int
}

// Colours are linear reflectances, picked by eye.
type Colours struct {
	Bark, Twig, Above, Below, Young, Flush, Old, Rib [3]float64
	Unripe, Breaking, Rind, Petal                    [3]float64
	PetalBack                                        [3]float64 `yaml:"petal-back"`
	Anther                                           [3]float64
}

// Profile is one species' row of the book.
type Profile struct {
	Kind, Species, Status, By, Date, Source string
	Trunk                                   Trunk
	Head                                    Head
	Leaf                                    Leaf
	Thorn                                   Thorn
	Fruit                                   Fruit
	Flower                                  Flower
	Fallen                                  int
	Colours                                 Colours
}

// Book is a checked citrus book.
type Book struct{ rows map[string]Profile }

// Read reads and checks a book. It refuses a row with no maker or date, one
// named twice, and one no tree could be grown from.
func Read(file string, raw []byte) (*Book, error) {
	rows, err := profilecheck.PlantRows[Profile](file, raw, nil)
	if err != nil {
		return nil, err
	}
	book := &Book{rows: map[string]Profile{}}
	for _, row := range rows {
		_, twice := book.rows[row.Kind]
		if twice || !profilecheck.Authored(row.Kind, row.Status, row.By,
			row.Date, row.Source) {
			return nil, fmt.Errorf("%s: %q: %w", file, row.Kind, ErrProfile)
		}
		if err := row.Check(); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		book.rows[row.Kind] = row
	}
	return book, nil
}

// Get is the row of a kind, and whether there is one.
func (book *Book) Get(kind string) (Profile, bool) {
	row, found := book.rows[kind]
	return row, found
}

// Kinds are the book's kinds, in order.
func (book *Book) Kinds() []string {
	return slices.Sorted(maps.Keys(book.rows))
}

// within is one number of a row and what it may be.
type within struct {
	name             string
	value, low, high float64
}

// The most of each thing a tree may be asked for, so that a slip of the pen
// is refused and not grown.
const (
	mostLimbs  = 6
	mostOrders = 6
	mostFruit  = 60
	mostBloom  = 120
	mostFallen = 12
)

// limits are the row's numbers with the least and most of each.
func (row Profile) limits() []within {
	trunk, head, leaf, fruit := row.Trunk, row.Head, row.Leaf, row.Fruit
	return []within{
		{"trunk clear", trunk.Clear, .05, 2},
		{"trunk girth", trunk.Girth, .004, .2},
		{"trunk lean", trunk.Lean, 0, 25},
		{"trunk graft", trunk.Graft, .02, trunk.Clear * .8},
		{"trunk bulge", trunk.Bulge, 0, trunk.Girth},
		{"head wide", head.Wide, .08, 3},
		{"head tall", head.Tall, .08, 3},
		{"head grown-out", head.GrownOut, 0, head.Wide},
		{"head limbs", float64(head.Limbs), 2, mostLimbs},
		{"head spread", head.Spread, 10, 85},
		{"head orders", float64(head.Orders), 2, mostOrders},
		{"head fork", head.Fork, 10, 80},
		{"head limb", head.Limb, .04, 2},
		{"head contraction", head.Contraction, .4, .95},
		{"head crowding", head.Crowding, 0, .5},
		{"head twig", head.Twig, .0004, trunk.Girth / 3},
		{"head pipe", head.Pipe, 2, 3},
		{"leaf shortest", leaf.Length[0], .01, leaf.Length[1]},
		{"leaf longest", leaf.Length[1], .01, .3},
		{"leaf width", leaf.Width, .15, .9},
		{"leaf internode", leaf.Internode, .004, .1},
		{"leaf turn", leaf.Turn, 60, 180},
		{"leaf teeth", leaf.Teeth, 0, .002},
		{"leaf wing", leaf.Wing, .0005, .02},
		{"leaf stalk", leaf.Stalk, .003, .05},
		{"leaf recurve", leaf.Recurve, 0, 90},
		{"leaf fold", leaf.Fold, 0, 45},
		{"thorn length", row.Thorn.Length, 0, .06},
		{"thorn share", row.Thorn.Share, 0, 1},
		{"fruit shortest", fruit.Length[0], .008, fruit.Length[1]},
		{"fruit longest", fruit.Length[1], .008, .25},
		{"fruit width", fruit.Width, .4, 1.3},
		{"fruit nipple", fruit.Nipple, 0, .25},
		{"fruit stalk", fruit.Stalk, .004, .06},
		{"fruit count", float64(row.fruits()), 0, mostFruit},
		{"flower petal", row.Flower.Petal, .004, .04},
		{"flower count", float64(row.Flower.Open + row.Flower.Buds), 0,
			mostBloom},
		{"fallen", float64(row.Fallen), 0, mostFallen},
	}
}

// fruits is how many fruit the row asks for, of every age.
func (row Profile) fruits() int {
	return row.Fruit.Ripe + row.Fruit.Turning + row.Fruit.Green +
		row.Fruit.Fruitlets
}

// Check refuses a row no citrus could be grown from, and says which number.
func (row Profile) Check() error {
	for _, one := range row.limits() {
		if !(one.value >= one.low && one.value <= one.high) {
			return fmt.Errorf("%s: %s is %g, not from %g to %g: %w", row.Kind,
				one.name, one.value, one.low, one.high, ErrProfile)
		}
	}
	for _, count := range []int{row.Fruit.Ripe, row.Fruit.Turning,
		row.Fruit.Green, row.Fruit.Fruitlets, row.Flower.Open,
		row.Flower.Buds} {
		if count < 0 {
			return fmt.Errorf("%s: a count under nought: %w", row.Kind,
				ErrProfile)
		}
	}
	return nil
}

// Height is about how high the tree stands over its soil: the trunk, the
// head it was clipped to and what has grown out since.
func (row Profile) Height() float64 {
	return row.crown().Y + row.Head.Tall + row.Head.GrownOut
}

// crown is the middle of the head.
func (row Profile) crown() maths.Vec {
	return maths.V(0, row.Trunk.Clear+row.Head.Tall*crownSunk, 0)
}

// crownSunk is how far over the fork the head's middle is, as a share of its
// half height: the lowest leaves hang about as low as the fork.
const crownSunk = 1.18

// out is how far out of the clipped head a place is: under one is inside it.
func (row Profile) out(place maths.Vec, past float64) float64 {
	from := place.Sub(row.crown())
	wide, tall := row.Head.Wide+past, row.Head.Tall+past
	return math.Sqrt((from.X*from.X+from.Z*from.Z)/(wide*wide) +
		from.Y*from.Y/(tall*tall))
}

// light turns a row's colour into a reflectance.
func light(colour [3]float64) maths.Light {
	return maths.RGB(colour[0], colour[1], colour[2])
}
