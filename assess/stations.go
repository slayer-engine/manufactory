package assess

import (
	"fmt"
	"math"
	"slices"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// The limits of the table.
const (
	// largeShare is the share of the length a part's longest side must
	// reach to have a row; a foil has one at any size.
	largeShare = .08
	// sameSweep is how close, in degrees, two edges are to be called alike.
	sameSweep = 1.0
)

// Station is one large part's place on the model.
type Station struct {
	Name  string
	Count int // how many there are of this name
	// From and To are where it starts and ends, as a share of the length
	// from the nose.
	From, To float64
	// Above is its height above the body, as a share of the body's depth.
	Above float64
	// On is where its middle sits, keel 0 and deck 1.
	On   float64
	Foil *FoilShape
	// Rise is how a part that is no foil goes up from the body.
	Rise *Rise
}

// FoilShape is what a foil's two edges do, from root to tip.
type FoilShape struct {
	// Front and Back are the sweep of the leading and trailing edges in
	// degrees, positive when the edge goes aft toward the tip.
	Front, Back float64
	Taper       float64 // tip chord over root chord
	Steeper     string  // "front", "back" or "same"
}

// StationTable is a model's facts, measured from what was built.
type StationTable struct {
	Name, Body            string
	Length, Width, Height float64
	Rows                  []Station
	// Notes are what a part worked out for itself from what it was given, a
	// line each.
	Notes []string
}

// Stations measures a subject's parts. The nose is at the least Z.
func Stations(subject sassess.Subject) StationTable {
	bounds := subject.Bounds()
	size := bounds.Max.Sub(bounds.Min)
	table := StationTable{Name: subject.Name(), Length: size.Z,
		Width: size.X, Height: size.Y}
	parts := solidsOf(subject)
	body := largest(parts)
	if body == nil {
		return table
	}
	table.Body = plain(body.ref.Path)
	at := map[string]int{}
	for _, one := range parts {
		long := one.box.Max.Sub(one.box.Min)
		if one.part.Foil == nil &&
			max(long.X, long.Y, long.Z) < largeShare*size.Z {
			continue
		}
		name := plain(one.ref.Path)
		if row, seen := at[name]; seen {
			table.Rows[row].Count++
			continue
		}
		at[name] = len(table.Rows)
		table.Rows = append(table.Rows, station(name, one, body, bounds))
	}
	return table
}

// plain is a part's path without the number that tells copies apart.
func plain(path string) string {
	name, _, _ := strings.Cut(path, "#")
	return name
}

// largest is the part with the most room in its box, glass left out.
func largest(parts []*solid) *solid {
	var made *solid
	for _, one := range parts {
		if !one.part.Glass &&
			(made == nil || bulk([]*solid{one}) > bulk([]*solid{made})) {
			made = one
		}
	}
	return made
}

// station is one part's row.
func station(name string, one, body *solid, bounds maths.Box) Station {
	long := bounds.Max.Z - bounds.Min.Z
	keel, deck := depthAt(body, one.box)
	depth := deck - keel
	row := Station{Name: name, Count: 1,
		From:  (one.box.Min.Z - bounds.Min.Z) / long,
		To:    (one.box.Max.Z - bounds.Min.Z) / long,
		Above: max(0, one.box.Max.Y-deck) / depth,
		On:    ((one.box.Min.Y+one.box.Max.Y)/2 - keel) / depth}
	switch {
	case one.part.Foil != nil:
		shape := foilShape(*one.part.Foil)
		row.Foil = &shape
	case one != body && row.Above >= leastRise:
		row.Rise = riseOf(one, deck)
	}
	return row
}

// leastRise is how far a part must stand over the body, in body depths,
// before the table says how its two ends rise.
const leastRise = .05

// Rise is how a part that stands on the body goes up at each end.
type Rise struct {
	// Front and Back are the lengths, in metres, over which it rises.
	Front, Back float64
	// Steeper is the end that rises in the shorter length: "front",
	// "back", or "same".
	Steeper string
}

// riseOf measures how a part leaves the deck at its two ends: from a tenth
// of its height over the deck to nine tenths.
func riseOf(one *solid, deck float64) *Rise {
	high := one.box.Max.Y - deck
	reach := func(share float64) (from, to float64) {
		from, to = math.MaxFloat64, -math.MaxFloat64
		for _, face := range one.part.Faces {
			for _, p := range face {
				if p.Y >= deck+share*high {
					from, to = min(from, p.Z), max(to, p.Z)
				}
			}
		}
		return from, to
	}
	lowFrom, lowTo := reach(.1)
	topFrom, topTo := reach(.9)
	made := &Rise{Front: topFrom - lowFrom, Back: lowTo - topTo,
		Steeper: "same"}
	switch much := .2 * (made.Front + made.Back); {
	case made.Back-made.Front > much:
		made.Steeper = "front"
	case made.Front-made.Back > much:
		made.Steeper = "back"
	}
	return made
}

// depthAt is the body's keel and deck along the stretch a part takes up,
// or of the whole body where it has no skin there.
func depthAt(body *solid, part maths.Box) (keel, deck float64) {
	keel, deck = math.MaxFloat64, -math.MaxFloat64
	for _, face := range body.part.Faces {
		for _, p := range face {
			if p.Z >= part.Min.Z && p.Z <= part.Max.Z {
				keel, deck = min(keel, p.Y), max(deck, p.Y)
			}
		}
	}
	if deck <= keel {
		return body.box.Min.Y, body.box.Max.Y
	}
	return keel, deck
}

// foilShape measures a foil's two edges.
func foilShape(edges FoilEdges) FoilShape {
	sweep := func(edge int) float64 {
		out := edges.Tip[edge].Sub(edges.Root[edge])
		return math.Atan2(out.Z, math.Hypot(out.X, out.Y)) * 180 / math.Pi
	}
	chord := func(end [2]maths.Vec) float64 {
		return math.Abs(end[1].Z - end[0].Z)
	}
	made := FoilShape{Front: sweep(0), Back: sweep(1), Steeper: "same"}
	if root := chord(edges.Root); root > 0 {
		made.Taper = chord(edges.Tip) / root
	}
	switch lean := math.Abs(made.Front) - math.Abs(made.Back); {
	case lean < -sameSweep:
		made.Steeper = "front"
	case lean > sameSweep:
		made.Steeper = "back"
	}
	return made
}

// String is the table in plain lines.
func (table StationTable) String() string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s: length %.2f m, width %.2f m, height %.2f m\n",
		table.Name, table.Length, table.Width, table.Height)
	fmt.Fprintf(&out, "body is %s. from and to: share of length from the "+
		"nose. above: height over the body,\nin body depths. on: keel 0, "+
		"deck 1. steeper: the edge nearer square across the body.\n",
		table.Body)
	rows := slices.Clone(table.Rows)
	slices.SortStableFunc(rows, func(a, b Station) int {
		return int(math.Copysign(1, a.From-b.From))
	})
	for _, row := range rows {
		fmt.Fprintf(&out, "%s x%d: from %.2f to %.2f, above %.2f, on %.2f",
			row.Name, row.Count, row.From, row.To, row.Above, row.On)
		if foil := row.Foil; foil != nil {
			fmt.Fprintf(&out, "; front sweep %.0f deg, back sweep %.0f deg, "+
				"tip/root %.2f, steeper %s", foil.Front, foil.Back,
				foil.Taper, foil.Steeper)
		}
		if rise := row.Rise; rise != nil {
			fmt.Fprintf(&out, "; front rises in %.2f m, back falls in "+
				"%.2f m, steeper %s", rise.Front, rise.Back, rise.Steeper)
		}
		out.WriteByte('\n')
	}
	for _, note := range table.Notes {
		out.WriteString(note + "\n")
	}
	return out.String()
}
