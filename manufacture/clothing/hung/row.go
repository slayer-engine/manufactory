// Package hung makes what is hung on somebody once they are dressed: pearls,
// a lanyard, a watch, a coil of rope at the hip. Each lies on whatever is
// outermost there, skin or cloth.
package hung

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// ErrHung is a thing that cannot be hung on anybody.
var ErrHung = errors.New("wardrobe/hung: this cannot be worn")

// Row is a thing as its file says it: a strand, a watch or a rope. Sizes are
// millimetres.
type Row struct {
	Name string `yaml:"-"`
	// Says is the thing in a line.
	Says   string  `yaml:"says"`
	Strand *Strand `yaml:"strand"`
	Watch  *Watch  `yaml:"watch"`
	Rope   *Rope   `yaml:"rope"`
	Chain  *Chain  `yaml:"chain"`
}

// Stuff is what a part is made of.
type Stuff struct {
	Colour [3]float64 `yaml:"colour"`
	Gloss  float64    `yaml:"gloss"`
	Satin  float64    `yaml:"satin"`
	// Metal is steel or gold, or nothing.
	Metal string `yaml:"metal"`
	// Lustre is how much of each colour a pearl's skin throws back face on:
	// more than paint does, and not all colours alike.
	Lustre *[3]float64 `yaml:"lustre"`
}

// Strand goes round the neck. Long is how long each is, in times round the
// neck, the inmost first.
type Strand struct {
	Stuff `yaml:",inline"`
	Long  []float64 `yaml:"long"`
	// Bead is how wide the beads are in front, and Back what share of that
	// they are at the nape. Without beads it is a tape so Wide.
	Bead float64 `yaml:"bead"`
	Back float64 `yaml:"back"`
	Wide float64 `yaml:"wide"`
	// Card hangs at the bottom.
	Card *Card `yaml:"card"`
}

// Card is a flat thing on a lanyard.
type Card struct {
	Stuff `yaml:",inline"`
	Wide  float64 `yaml:"wide"`
	High  float64 `yaml:"high"`
}

// Watch goes on a wrist, Hand left or right.
type Watch struct {
	Hand  string  `yaml:"hand"`
	Case  Stuff   `yaml:"case"`
	Dial  Stuff   `yaml:"dial"`
	Marks Stuff   `yaml:"marks"`
	Strap Stuff   `yaml:"strap"`
	Wide  float64 `yaml:"wide"`
	Deep  float64 `yaml:"deep"`
	Band  float64 `yaml:"band"`
}

// Rope is a coil that hangs at one hip from a carabiner.
type Rope struct {
	Stuff `yaml:",inline"`
	Hand  string  `yaml:"hand"`
	Thick float64 `yaml:"thick"`
	Turns int     `yaml:"turns"`
	Long  float64 `yaml:"long"`
	Clip  Stuff   `yaml:"clip"`
}

// kept is every thing's file.
//
//go:embed rows
var kept embed.FS

// book is every thing, by name, read once.
var book = sync.OnceValues(func() (map[string]Row, error) {
	files, err := kept.ReadDir("rows")
	made := map[string]Row{}
	for _, file := range files {
		raw, err := kept.ReadFile(path.Join("rows", file.Name()))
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

// Read is a thing from its file.
func Read(name string, raw []byte) (Row, error) {
	row := Row{Name: name}
	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	if err := strict.Decode(&row); err != nil {
		return row, fmt.Errorf("%w: %s: %w", ErrHung, name, err)
	}
	if row.Strand == nil && row.Watch == nil && row.Rope == nil && row.Chain == nil {
		return row, fmt.Errorf("%w: %s is no strand, watch, rope or chain", ErrHung, name)
	}
	if chain := row.Chain; chain != nil && !(chain.Long > 400 && chain.Long < 1200 && chain.Pearl.Wide >= 2 && chain.Pearl.Wide <= 12) {
		return row, fmt.Errorf("%w: %s is %g mm long in pearls of %g; 400 to 1200, in 2 to 12", ErrHung, name, chain.Long, chain.Pearl.Wide)
	}
	return row, nil
}

// Named is a thing of the wardrobe.
func Named(name string) (Row, error) {
	all, err := book()
	if err != nil {
		return Row{}, err
	}
	row, ok := all[name]
	if !ok {
		return Row{}, fmt.Errorf("%w: there is no %q", ErrHung, name)
	}
	return row, nil
}
