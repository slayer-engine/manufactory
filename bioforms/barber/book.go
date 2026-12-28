package barber

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/janearc/puzzlemouth/yamlfile"
)

// The books: every word this package knows is a row of one of them.
var (
	//go:embed cuts.yaml
	cutFile []byte
	//go:embed worn.yaml
	wornFile []byte
	//go:embed colours.yaml
	colourFile []byte
)

// Worn is one way of wearing any cut, as worn.yaml has it.
type Worn struct {
	Says    string  `yaml:"says"`
	Lock    float64 `yaml:"lock"`
	Gather  float64 `yaml:"gather"`
	Lift    float64 `yaml:"lift"`
	Body    float64 `yaml:"body"`
	Mess    float64 `yaml:"mess"`
	Strays  float64 `yaml:"strays"`
	Wave    float64 `yaml:"wave"`
	Roll    float64 `yaml:"roll"`
	Turn    float64 `yaml:"turn"`
	Pressed float64 `yaml:"pressed"`
	Gloss   float64 `yaml:"gloss"`
	Satin   float64 `yaml:"satin"`
}

// check refuses a way of wearing hair that hair would not stand.
func (worn Worn) check() error {
	if worn.Says == "" {
		return fmt.Errorf("it does not say what it looks like")
	}
	return within([]limit{{"lock", worn.Lock, 3, 60}, {"gather", worn.Gather, 0, 1},
		{"lift", worn.Lift, 0, 3}, {"body", worn.Body, 0, 3},
		{"mess", worn.Mess, 0, 90}, {"strays", worn.Strays, 0, .3},
		{"wave", worn.Wave, 0, 3}, {"roll", worn.Roll, 0, 30},
		{"turn", worn.Turn, -1, 1}, {"pressed", worn.Pressed, 0, 1},
		{"gloss", worn.Gloss, 0, 1}, {"satin", worn.Satin, .05, 1}})
}

// Texture is what grows, before anybody has done anything to it.
type Texture struct {
	Says  string  `yaml:"says"`
	Wide  float64 `yaml:"wide"`
	Long  float64 `yaml:"long"`
	Loose float64 `yaml:"loose"`
	Winds bool    `yaml:"winds"`
}

// check refuses a wave, or a turn, too tight to be drawn by a strand of so many
// pieces.
func (texture Texture) check() error {
	if texture.Says == "" {
		return fmt.Errorf("it does not say what it looks like")
	}
	const wave, turn = 25, 8 // the shortest, in millimetres
	shortest := float64(wave)
	if texture.Winds {
		shortest = turn
	}
	return within([]limit{{"wide", texture.Wide, 0, 30},
		{"long", texture.Long, shortest, 400}, {"loose", texture.Loose, 0, 1}})
}

// Parting is where the hair is parted, in millimetres to the head's own left.
type Parting struct {
	At   float64 `yaml:"at"`
	None bool    `yaml:"none"`
}

// check refuses a parting over the ear.
func (parting Parting) check() error {
	return within([]limit{{"at", parting.At, -60, 60}})
}

// book is every word the barber knows.
type book struct {
	cuts     map[string]Cut
	worn     map[string]Worn
	textures map[string]Texture
	partings map[string]Parting
	tones    map[string]string
	ways     map[string]Colourway
}

// theBook is the library's own. A row that does not read is a mistake in it.
var theBook = sync.OnceValues(func() (*book, error) {
	return readBook(cutFile, wornFile, colourFile)
})

// readBook reads and checks the three files.
func readBook(cutRaw, wornRaw, colourRaw []byte) (*book, error) {
	var cuts struct {
		Cuts map[string]Cut `yaml:"cuts"`
	}
	var worn struct {
		Worn     map[string]Worn    `yaml:"worn"`
		Textures map[string]Texture `yaml:"textures"`
		Partings map[string]Parting `yaml:"partings"`
	}
	var colours struct {
		Tones map[string]string    `yaml:"tones"`
		Ways  map[string]Colourway `yaml:"colourways"`
	}
	for _, err := range []error{
		yamlfile.Read("cuts.yaml", cutRaw, &cuts),
		yamlfile.Read("worn.yaml", wornRaw, &worn),
		yamlfile.Read("colours.yaml", colourRaw, &colours),
	} {
		if err != nil {
			return nil, err
		}
	}
	made := &book{cuts: cuts.Cuts, worn: worn.Worn, textures: worn.Textures,
		partings: worn.Partings, tones: colours.Tones, ways: colours.Ways}
	return made, made.check()
}

// check is every row's own check, and that each word a row uses is known.
func (known *book) check() error {
	for _, err := range []error{
		checked("worn.yaml", known.worn, Worn.check),
		checked("worn.yaml", known.textures, Texture.check),
		checked("worn.yaml", known.partings, Parting.check),
		checked("colours.yaml", known.tones, checkHex),
		checked("colours.yaml", known.ways, known.checkWay),
		checked("cuts.yaml", known.cuts, known.checkCut),
	} {
		if err != nil {
			return err
		}
	}
	return nil
}

// checked checks rows in order of their names, so that a book with two
// mistakes always tells of the same one.
func checked[Row any](file string, rows map[string]Row, check func(Row) error) error {
	if len(rows) == 0 {
		return fmt.Errorf("%s: it lacks rows", file)
	}
	for _, name := range slices.Sorted(maps.Keys(rows)) {
		if err := check(rows[name]); err != nil {
			return fmt.Errorf("%s: %s: %w", file, name, err)
		}
	}
	return nil
}

// checkCut is a cut's own check, and that its usual words are words.
func (known *book) checkCut(cut Cut) error {
	if err := cut.check(); err != nil {
		return err
	}
	_, err := known.worded(Wear{}, cut)
	return err
}

// found is the row a word names, or an error that lists the words there are.
func found[Row any](kind, word string, rows map[string]Row) (Row, error) {
	row, known := rows[word]
	if !known {
		return row, fmt.Errorf("no %s is %q; there are %s", kind, word,
			strings.Join(slices.Sorted(maps.Keys(rows)), ", "))
	}
	return row, nil
}
