package registry

import "github.com/janearc/gophernology"

// Place is a place on earth: latitude and longitude in degrees, and
// elevation in metres. It is gophernology's, so that one place answers
// both the registry and the seasons.
type Place = gophernology.Place

// Date is a calendar day, gophernology's for the same reason.
type Date = gophernology.Date

// Range is where a thing lives: bounds of latitude and longitude in
// degrees, of elevation in metres, and its habitat in words. It has
// the shape of gophernology's range, and West above East crosses the
// antimeridian.
type Range struct {
	South, North, West, East float64
	Low, High                float64
	Habitat                  string
}

// Contains says whether a place is inside the range.
func (where Range) Contains(place Place) bool {
	return gophernology.Range{South: where.South, North: where.North,
		West: where.West, East: where.East, Low: where.Low,
		High: where.High}.Contains(place)
}

// Era is a span of time, in years before the present, Start the older
// end. An extant thing lives in Present, which is now.
type Era struct {
	Name       string
	Start, End float64
}

// Present is now: extant things live in it.
var Present = Era{Name: "present"}

// Overlaps says whether two eras share any time.
func (era Era) Overlaps(other Era) bool {
	return era.End <= other.Start && other.End <= era.Start
}

// Size is how big a thing grows along one dimension, in metres, from
// least to most. Dimension says which: height, length.
type Size struct {
	Dimension   string
	Least, Most float64
}

// Event is a dated event of a plant's year, gophernology's: first bloom,
// peak bloom, bud break. Its constants are gophernology's EventPeakBloom
// and the others.
type Event = gophernology.Event

// Estimate is when an event falls, with its early and late bounds, as
// gophernology says it.
type Estimate = gophernology.Estimate

// LeafStage is a stage of a plant's leaf year, gophernology's: dormant,
// leaf out, full leaf, and so on.
type LeafStage = gophernology.LeafStage

// Foliage is what a plant's leaves and flowers are doing on a date, as
// gophernology says it, with its sureness.
type Foliage = gophernology.State
