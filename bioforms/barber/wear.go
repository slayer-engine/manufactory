package barber

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

// Wear is how one person wears their hair: a few words, each changed by
// itself. Only Cut must be given. A word left out is the cut's usual one, but
// that a texture asked for is worn air-dried where the cut's way would iron it.
type Wear struct {
	Cut     string `yaml:"cut"`
	Worn    string `yaml:"worn"`
	Texture string `yaml:"texture"`
	Parting string `yaml:"parting"`
	// Colour is a colourway, a tone or any "#rrggbb", and brown when it is
	// not given.
	Colour string `yaml:"colour"`
	// Length is times the cut's own, and once when it is not given.
	Length float64 `yaml:"length"`
	// Grown is how many months ago it was cut and coloured.
	Grown float64 `yaml:"grown"`
	Seed  uint64  `yaml:"seed"`
}

// monthly is how far hair grows in a month, in metres.
const monthly = .0125

// plainColour is the colour of hair that nobody has said the colour of.
const plainColour = "brown"

// style is what a person's words mean.
type style struct {
	cut     Cut
	worn    Worn
	texture Texture
	parting Parting
	way     Colourway
	known   *book
	length  float64
	grown   float64 // metres
	seed    uint64
}

// wornAs is the word for how it is worn: the person's, or the cut's usual one.
// But who asks for a texture means it to be seen, and not ironed out.
func (known *book) wornAs(wear Wear, cut Cut) string {
	const irons, instead = .5, "air-dried"
	if wear.Worn != "" {
		return wear.Worn
	}
	if wear.Texture != "" && known.worn[cut.Worn].Wave < irons {
		return instead
	}
	return cut.Worn
}

// worded looks up a person's words, the cut being known.
func (known *book) worded(wear Wear, cut Cut) (style, error) {
	made := style{cut: cut, known: known, seed: wear.Seed,
		length: cmp.Or(wear.Length, 1), grown: wear.Grown * monthly}
	var err error
	if made.worn, err = found("way of wearing it", known.wornAs(wear, cut),
		known.worn); err != nil {
		return made, err
	}
	if made.texture, err = found("texture", cmp.Or(wear.Texture, cut.Texture),
		known.textures); err != nil {
		return made, err
	}
	if made.parting, err = found("parting", cmp.Or(wear.Parting, cut.Parting),
		known.partings); err != nil {
		return made, err
	}
	made.way, err = known.colourway(cmp.Or(wear.Colour, plainColour))
	return made, err
}

// style is what the words mean, by the library's own books.
func (wear Wear) style() (style, error) {
	known, err := theBook()
	if err != nil {
		return style{}, err
	}
	cut, err := found("cut", wear.Cut, known.cuts)
	if err != nil {
		return style{}, err
	}
	if err := within([]limit{{"length", cmp.Or(wear.Length, 1), .3, 2.5},
		{"grown", wear.Grown, 0, 24}}); err != nil {
		return style{}, err
	}
	return known.worded(wear, cut)
}

// Check refuses words the barber does not know, without cutting anything.
func (wear Wear) Check() error {
	if _, err := wear.style(); err != nil {
		return fmt.Errorf("hair: %w", err)
	}
	return nil
}

// Reach is how far from the skin any of the hair can be, in metres.
func (wear Wear) Reach() (float64, error) {
	const tall = .30 // metres from the crown to the chin of a large head
	made, err := wear.style()
	if err != nil {
		return 0, err
	}
	return made.cut.longest(tall)*max(made.length, 1) + made.grown, nil
}

// Word is one word of a book, and what it says of itself.
type Word struct{ Name, Says string }

// Words are all the words of each kind, in order of their names.
type Words struct{ Cuts, Worn, Textures, Partings, Colours []Word }

// AllWords lists every word the barber knows, for a program that offers them.
func AllWords() (Words, error) {
	known, err := theBook()
	if err != nil {
		return Words{}, err
	}
	colours := listed(known.ways, func(way Colourway) string { return way.Says })
	return Words{
		Cuts:     listed(known.cuts, func(cut Cut) string { return cut.Says }),
		Worn:     listed(known.worn, func(worn Worn) string { return worn.Says }),
		Textures: listed(known.textures, func(one Texture) string { return one.Says }),
		Partings: listed(known.partings, Parting.says),
		Colours: append(colours, listed(known.tones,
			func(hex string) string { return "all of it " + hex })...),
	}, nil
}

// says is where a parting is, in words.
func (parting Parting) says() string {
	if parting.None {
		return "falls from the whorl all round"
	}
	return fmt.Sprintf("%g mm to the head's own left of the middle", parting.At)
}

// listed are some rows as words.
func listed[Row any](rows map[string]Row, says func(Row) string) []Word {
	var made []Word
	for _, name := range slices.Sorted(maps.Keys(rows)) {
		made = append(made, Word{Name: name, Says: says(rows[name])})
	}
	return made
}
