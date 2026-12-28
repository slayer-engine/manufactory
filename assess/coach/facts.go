package coach

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// Facts are the few published things that fix a car. They stay in its file,
// so that what is built can be held to them: a model has its own length, and
// the car has the one written here.
type Facts struct {
	Year      int     `yaml:"year"`
	Doors     int     `yaml:"doors"`
	Body      string  `yaml:"body"`
	Length    float64 `yaml:"length"`
	Width     float64 `yaml:"width"`
	Height    float64 `yaml:"height"`
	Wheelbase float64 `yaml:"wheelbase"`
	Tyre      float64 `yaml:"tyre"`
}

// KnownFor is one of the five things people know a car by: what it is, the
// part of the file that carries it, and the side it is seen from.
type KnownFor struct {
	Name string `yaml:"name"`
	Part string `yaml:"part"`
	Seen string `yaml:"seen"`
	// Shows is what a line of the body does, where the body itself carries
	// it, and At is where along the car, in shares of its length from the
	// nose: from and to, or one place.
	Shows string    `yaml:"shows,omitempty"`
	At    []float64 `yaml:"at,omitempty"`
}

// knownMany is how many things a car is known by.
const knownMany = 5

// bodies are the words a car's body is told by.
var bodies = []string{"saloon", "coupe", "hatchback", "estate", "open"}

// fact is one of them as it is asked for: its key, what it means, and the
// least and most a car can have, in metres unless it is a year or a count.
type fact struct {
	key, means  string
	least, most float64
	value       func(Facts) float64
}

// asked are the facts in the order they are asked for. The limits are wide:
// they are there to find a slip of units and not an odd car.
var asked = []fact{
	{"year", "the first year of this very shape", 1885, 2035,
		func(f Facts) float64 { return float64(f.Year) }},
	{"doors", "2 or 4; a hatch is not counted; 0 if it has none", 0, 5,
		func(f Facts) float64 { return float64(f.Doors) }},
	{"length", "nose to tail, with bumpers", 2.2, 7,
		func(f Facts) float64 { return f.Length }},
	{"width", "without mirrors", 1.1, 2.3,
		func(f Facts) float64 { return f.Width }},
	{"height", "ground to roof", .9, 2.3,
		func(f Facts) float64 { return f.Height }},
	{"wheelbase", "front hub to rear hub", 1.6, 4.2,
		func(f Facts) float64 { return f.Wheelbase }},
	{"tyre", "across the whole tyre, standing up", .45, .95,
		func(f Facts) float64 { return f.Tyre }},
}

// tyreHelp says how to get a tyre's size from what is written on it.
const tyreHelp = "A tyre marked 205/55 R16 is 16 x 0.0254 + 2 x 0.205 x 0.55 " +
	"= 0.632 m across."

// missing are the keys of the facts that are not given yet. No doors at all
// is an answer only for an open car.
func (draft Draft) missing() []string {
	var facts Facts
	if draft.Facts != nil {
		facts = *draft.Facts
	}
	var keys []string
	for _, one := range asked {
		if one.value(facts) == 0 &&
			!(one.key == "doors" && facts.Body == "open") {
			keys = append(keys, one.key)
		}
	}
	if facts.Body == "" {
		keys = append(keys, "body")
	}
	return keys
}

// odd are the facts that cannot be so, each with what is likely meant.
func (facts Facts) odd() []string {
	const thousand = 1000
	var said []string
	for _, one := range asked {
		value := one.value(facts)
		switch {
		case value == 0 || value >= one.least && value <= one.most:
		case value/thousand >= one.least && value/thousand <= one.most:
			said = append(said, fmt.Sprintf("%s: %s is in millimetres, and "+
				"facts are in metres. Write %s: %s", one.key, number(value),
				one.key, number(value/thousand)))
		default:
			said = append(said, fmt.Sprintf("%s: %s cannot be right for a "+
				"car: it is %s, between %s and %s", one.key, number(value),
				one.means, number(one.least), number(one.most)))
		}
	}
	if facts.Body != "" && !slices.Contains(bodies, facts.Body) {
		said = append(said, fmt.Sprintf("body: %s is not a word known here. "+
			"Write one of %s", facts.Body, strings.Join(bodies, ", ")))
	}
	if facts.Wheelbase > 0 && facts.Wheelbase >= facts.Length &&
		facts.Length > 0 {
		said = append(said, "wheelbase: it is longer than the whole car. "+
			"Look at length and wheelbase again")
	}
	return said
}

// usable is whether the facts are all given and can all be so.
func (draft Draft) usable() bool {
	return draft.Facts != nil && len(draft.missing()) == 0 &&
		len(draft.Facts.odd()) == 0
}

// known are the things the car is known by that are filled in.
func (draft Draft) known() []KnownFor {
	return slices.DeleteFunc(slices.Clone(draft.KnownBy),
		func(one KnownFor) bool { return one.Name == "" || one.Part == "" })
}

// text is the facts as they are written in the file, with what each one means
// beside those that are still empty.
func (draft Draft) factsText() string {
	var facts Facts
	if draft.Facts != nil {
		facts = *draft.Facts
	}
	var said strings.Builder
	said.WriteString("facts:   # the real car's, as published, in metres\n")
	for i, one := range asked {
		if i == 2 { // after the year and the doors
			body := facts.Body
			fmt.Fprintf(&said, "  body: %s%s\n", body, remark(body == "",
				"one of "+strings.Join(bodies, ", ")))
		}
		value, given := one.value(facts), ""
		if value != 0 || one.key == "doors" && facts.Body == "open" {
			given = number(value)
		}
		fmt.Fprintf(&said, "  %s: %s%s\n", one.key, given,
			remark(given == "", one.means))
	}
	return said.String()
}

// remark is a comment after a key, where it is wanted.
func remark(wanted bool, words string) string {
	if !wanted {
		return ""
	}
	return "  # " + words
}

// knownText is the five things as they are written in the file, those given
// already first and an empty line for each of the others.
func (draft Draft) knownText() string {
	var said strings.Builder
	said.WriteString("known-by:   # the five things people know this car by\n")
	given := draft.known()
	for _, one := range given {
		shows := ""
		if one.Shows != "" {
			shows = fmt.Sprintf(", shows: %s, at: %s", one.Shows, row(one.At...))
		}
		fmt.Fprintf(&said, "  - {name: %s, part: %s, seen: %s%s}\n",
			quoted(one.Name), one.Part, one.Seen, shows)
	}
	for range knownMany - len(given) {
		said.WriteString("  - {name: , part: , seen: }\n")
	}
	return said.String()
}

// quoted is a name fit to stand between commas in yaml.
func quoted(name string) string {
	if strings.ContainsAny(name, ",:{}[]#\"'") {
		return fmt.Sprintf("%q", name)
	}
	return name
}

// number is a number as it is written in a file: to the millimetre, with no
// noughts at its end.
func number(value float64) string {
	const fine = 1000
	value = math.Round(value*fine) / fine
	if value == 0 {
		return "0" // never minus nought
	}
	return strings.TrimRight(strings.TrimRight(
		fmt.Sprintf("%.3f", value), "0"), ".")
}
