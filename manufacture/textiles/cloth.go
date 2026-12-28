// Package textiles is cloth: what it weighs, how it gives and bends, how
// thick it is and what its face looks like. Each cloth is a file, kept in
// the folder its kind path names.
package textiles

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// ErrCloth is a cloth there is not, or one that could not be woven.
var ErrCloth = errors.New("wardrobe/textiles: no such cloth")

// Cloth is one cloth.
type Cloth struct {
	Name string `yaml:"-"`
	// Says is the cloth in a line, and Source where its numbers came from.
	Says   string `yaml:"says"`
	Source string `yaml:"source"`
	// Weight is in kilograms a square metre, and Thick in metres.
	Weight float64 `yaml:"weight"`
	Thick  float64 `yaml:"thickness"`
	// Give is how far it stretches with ease along the warp and the weft,
	// as a share, before it stops; Pull is how hard it pulls back until
	// then, in newtons a metre of width.
	Give Pair `yaml:"give"`
	Pull Pair `yaml:"pull"`
	// Shear is how hard it is to skew, in newtons a metre.
	Shear float64 `yaml:"shear"`
	// Bend is how hard it is to bend along the warp and the weft, in
	// newton metres.
	Bend Pair `yaml:"bend"`
	// Starch is how many times stiffer it is new than when it is broken in,
	// which is how the numbers above have it. Nought is a cloth that does
	// not soften.
	Starch float64 `yaml:"starch"`
	// Breaks is the share of its stiffness left along a line it has folded
	// on, new: stiff cloth bends little, and then breaks sharp and hangs in
	// flat panels between. Nought is cloth that only curves.
	Breaks float64 `yaml:"breaks"`
	// Print is a pattern printed on it, by name, or nothing.
	Print string `yaml:"print"`
	// Face is what it looks like.
	Face Face `yaml:"face"`
}

// Pair is a number along the warp and one along the weft.
type Pair [2]float64

// Face is the look of a cloth.
type Face struct {
	// Weave is plain, twill, knit, rib, pile or smooth.
	Weave string `yaml:"weave"`
	// Colour is its own when no outfit gives another, and Back is the
	// colour of the threads that show between: white weft in denim.
	Colour Colour `yaml:"colour"`
	Back   Colour `yaml:"back"`
	// Pitch is from one thread, or one wale, to the next, in metres.
	Pitch float64 `yaml:"pitch"`
	// Depth is how much darker it is between them, from nought to one.
	Depth float64 `yaml:"depth"`
	// Slub is how uneven the yarn is, and Worn how much it has faded where
	// it rubs, both from nought to one.
	Slub float64 `yaml:"slub"`
	Worn float64 `yaml:"worn"`
	// Sheen is how much its face shines, and Satin how broadly.
	Sheen float64 `yaml:"sheen"`
	Satin float64 `yaml:"satin"`
}

// Colour is a share of red, green and blue light given back.
type Colour [3]float64

// Age is how worn a cloth is, from nought to one. It is written as a number,
// or as one of three words: new, broken in, old.
type Age float64

// ages are the words for how worn a cloth is.
var ages = map[string]Age{"new": .04, "broken in": .5, "old": .92}

// UnmarshalYAML reads a number or a word.
func (age *Age) UnmarshalYAML(node *yaml.Node) error {
	if one, known := ages[node.Value]; known {
		*age = one
		return nil
	}
	var number float64
	if err := node.Decode(&number); err != nil || !(number >= 0 && number <= 1) {
		return fmt.Errorf("%w: line %d: worn is new, broken in or old, or from 0 to 1, not %q", ErrCloth, node.Line, node.Value)
	}
	*age = Age(number)
	return nil
}

// Aged is the cloth when it is so worn: softer and paler the older it is.
func (cloth Cloth) Aged(age Age) Cloth {
	if cloth.Starch > 1 {
		stiff := math.Pow(cloth.Starch, 1-2*float64(age))
		cloth.Bend[0] *= stiff
		cloth.Bend[1] *= stiff
		cloth.Shear *= math.Sqrt(stiff)
	}
	if cloth.Breaks > 0 {
		cloth.Breaks += (1 - cloth.Breaks) * float64(age)
	}
	cloth.Face.Worn = float64(age)
	return cloth
}

// weaves are the faces a texture knows.
var weaves = []string{"plain", "twill", "knit", "rib", "pile", "smooth"}

// The ranges a real cloth's numbers lie in, from chiffon to leather.
const (
	lightest, heaviest = .02, 1.6
	thinnest, thickest = .0001, .012
	mostGive           = 1.2
)

// Check refuses numbers no cloth has.
func (cloth Cloth) Check() error {
	within := func(name string, value, low, high float64) error {
		if value >= low && value <= high {
			return nil
		}
		return fmt.Errorf("%w: %s has %s %g, not from %g to %g", ErrCloth, cloth.Name, name, value, low, high)
	}
	known := false
	for _, weave := range weaves {
		known = known || weave == cloth.Face.Weave
	}
	if !known {
		return fmt.Errorf("%w: %s has weave %q; there are %v", ErrCloth, cloth.Name, cloth.Face.Weave, weaves)
	}
	return errors.Join(within("weight", cloth.Weight, lightest, heaviest),
		within("thickness", cloth.Thick, thinnest, thickest),
		within("give", min(cloth.Give[0], cloth.Give[1]), 0, mostGive),
		within("give", max(cloth.Give[0], cloth.Give[1]), 0, mostGive),
		within("pull", min(cloth.Pull[0], cloth.Pull[1]), 1, 1e5),
		within("shear", cloth.Shear, .1, 1e4),
		within("starch", cloth.Starch, 0, 30), within("breaks", cloth.Breaks, 0, 1),
		within("bend", min(cloth.Bend[0], cloth.Bend[1]), 1e-8, 1e-1),
		within("pitch", cloth.Face.Pitch, 1e-5, .1))
}

// kept is every cloth's file.
//
//go:embed woven knitted pile hide
var kept embed.FS

// book is every cloth, by name, read once.
var book = sync.OnceValues(func() (map[string]Cloth, error) {
	made := map[string]Cloth{}
	err := fs.WalkDir(kept, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path.Ext(file) != ".yaml" {
			return err
		}
		raw, err := kept.ReadFile(file)
		if err != nil {
			return err
		}
		cloth, err := Read(strings.TrimSuffix(path.Base(file), ".yaml"), raw)
		made[cloth.Name] = cloth
		return err
	})
	return made, err
})

// Read is a cloth from its file.
func Read(name string, raw []byte) (Cloth, error) {
	cloth := Cloth{Name: name}
	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	if err := strict.Decode(&cloth); err != nil {
		return cloth, fmt.Errorf("%w: %s: %w", ErrCloth, name, err)
	}
	return cloth, cloth.Check()
}

// Named is a cloth of the book.
func Named(name string) (Cloth, error) {
	all, err := book()
	if err != nil {
		return Cloth{}, err
	}
	cloth, ok := all[name]
	if !ok {
		return Cloth{}, fmt.Errorf("%w: %q", ErrCloth, name)
	}
	return cloth, nil
}
