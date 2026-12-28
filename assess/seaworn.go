package assess

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/groom"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// SeawornFamily is the family name of the suite an old ship is assessed by.
const SeawornFamily = "seaworn"

// ErrSeaworn is options for the suite that make no sense.
var ErrSeaworn = errors.New("manufactory/assess: invalid seaworn options")

// The codes an old ship's findings carry. Each was first a fault seen by eye
// on Architeuthis, 2026-12-22.
const (
	// CodePartUnworn is a part with no wear on a ship whose others have it.
	CodePartUnworn = "part-unworn"
	// CodePartFaceted is a round part whose flats show.
	CodePartFaceted = "part-faceted"
	// CodePartOutside is a part drawn past the box its maker says it fills.
	CodePartOutside = "part-outside"
	// CodeGrowthSprinkled is growth spread evenly, as nothing in the sea is.
	CodeGrowthSprinkled = "growth-sprinkled"
	// CodeGrowthGross is a growth larger than its kind gets.
	CodeGrowthGross = "growth-gross"
)

// Growth is one coat as it was asked for, and where each one stands.
type Growth struct {
	groom.Coat
	Roots []groom.Root
}

// SeawornPart is the Value of a subject's part: its skins in the ship's own
// space, how worn it is, what grows on it, and the box it should fill.
type SeawornPart struct {
	Skins  []groom.Skin
	Wear   float64
	Clear  bool // glass, which does not wear
	Rough  bool // its shape dents itself, so an uneven skin is meant
	Growth []Growth
	Specs  []SeawornSpec
	Shape  string
	Axis   maths.Vec // the way its sections follow one another
	Room   maths.Box
	// Faceted says the flats are wanted, and Normals is each skin face's
	// corner normals in turn, or nil where the skins are shaded flat.
	Faceted bool
	Normals [][3]maths.Vec
}

// SeawornOptions is the suite's limits.
type SeawornOptions struct {
	// Wear is the least a part may have, once any part has more.
	Wear float64
	// Crowd is the most the growths' mean distance to their nearest may be,
	// as a share of what it is when they are strewn at random.
	Crowd float64
	// Gross is the largest each growth gets, in metres across.
	Gross map[string]float64
}

// DefaultSeawornOptions is the limits for a ship seen whole; picked. The
// barnacle's is a foot and a little, the measure picked for this ship.
func DefaultSeawornOptions() SeawornOptions {
	return SeawornOptions{Wear: .3, Crowd: .75,
		Gross: map[string]float64{groom.Barnacle: .35, groom.Mussel: .25, groom.Weed: 3}}
}

// SeawornSuite is the checks an old ship is assessed by.
func SeawornSuite(options SeawornOptions) (sassess.Suite, error) {
	if !(options.Wear >= 0 && options.Wear <= 1) || !(options.Crowd > 0) {
		return sassess.Suite{}, ErrSeaworn
	}
	round, err := RoundnessCriterion()
	if err != nil {
		return sassess.Suite{}, err
	}
	checks := []sassess.Criterion{round}
	for id, check := range map[string]func(sassess.Subject) []sassess.Finding{
		CodePartUnworn:      options.unworn,
		CodePartOutside:     outside,
		CodeGrowthSprinkled: options.sprinkled,
		CodeGrowthGross:     options.gross,
		CodeOddValue:        odd,
	} {
		one, err := sassess.NewCriterion("seaworn."+id,
			func(_ context.Context, subject sassess.Subject) ([]sassess.Finding, error) {
				return check(subject), nil
			})
		if err != nil {
			return sassess.Suite{}, err
		}
		checks = append(checks, one)
	}
	return sassess.NewSuite(SeawornFamily, checks...)
}

// seaworn is each of a subject's parts that this suite can read.
func seaworn(subject sassess.Subject, each func(sassess.PartRef, SeawornPart)) {
	for _, ref := range subject.Parts() {
		if part, ok := ref.Value.(SeawornPart); ok {
			each(ref, part)
		}
	}
}

// unworn finds the part that was forgotten. A new ship has none.
func (options SeawornOptions) unworn(subject sassess.Subject) []sassess.Finding {
	most := 0.0
	seaworn(subject, func(_ sassess.PartRef, part SeawornPart) { most = max(most, part.Wear) })
	if most <= options.Wear {
		return nil
	}
	var found []sassess.Finding
	seaworn(subject, func(ref sassess.PartRef, part SeawornPart) {
		if part.Clear || part.Wear >= options.Wear {
			return
		}
		found = append(found, sassess.Finding{Code: CodePartUnworn,
			Severity: sassess.SeverityWarning, PartPath: ref.Path, Region: regionOf(ref.Bounds),
			Measurement: sassess.Measurement{Quantity: "wear", Unit: "share",
				Measured: part.Wear, Limit: options.Wear, Minimum: true},
			Message: fmt.Sprintf("%s looks new on a ship worn to %.2f", ref.Path, most),
			Hint: fmt.Sprintf("add to this part: worn: {wear: %.2g, seed: 7, rings: 0.7}, with a seed no "+
				"other part has. If it stays dry, behind glass, wear: 0.35 is enough. Brass on an old ship is "+
				"dark: colour: [0.26, 0.19, 0.095]", most)})
	})
	return found
}

// outside finds a part drawn past its own box, which a renderer that trusts
// the box would cut off.
func outside(subject sassess.Subject) []sassess.Finding {
	const slack = .001 // of the part's own size: a lip rounded over its edge
	var found []sassess.Finding
	seaworn(subject, func(ref sassess.PartRef, part SeawornPart) {
		low, high := part.Room.Min.Sub(ref.Bounds.Min), ref.Bounds.Max.Sub(part.Room.Max)
		past := max(low.X, low.Y, low.Z, high.X, high.Y, high.Z)
		limit := slack * ref.Bounds.Max.Sub(ref.Bounds.Min).Len()
		if past <= limit {
			return
		}
		found = append(found, sassess.Finding{Code: CodePartOutside,
			Severity: sassess.SeverityViolation, PartPath: ref.Path, Region: regionOf(ref.Bounds),
			Measurement: sassess.Measurement{Quantity: "past-box", Unit: "m", Measured: past, Limit: limit},
			Message:     fmt.Sprintf("%s reaches %.3f m past the box it says it fills", ref.Path, past),
			Hint: "a renderer trusts the box and will cut the rest off. Move the part's points in, or, for a new " +
				"shape, widen the box its localBounds case gives"})
	})
	return found
}

// sprinkled finds growth strewn evenly. The measure is Clark and Evans's: the
// mean distance to the nearest, over what it is for points strewn at random
// on the same area. recalled, not read this session.
func (options SeawornOptions) sprinkled(subject sassess.Subject) []sassess.Finding {
	const few = 60 // under this many the measure says little
	var found []sassess.Finding
	seaworn(subject, func(ref sassess.PartRef, part SeawornPart) {
		area := 0.0
		for _, skin := range part.Skins {
			for _, face := range skin.Faces {
				a, b, c := skin.Points[face[0]], skin.Points[face[1]], skin.Points[face[2]]
				area += b.Sub(a).Cross(c.Sub(a)).Len() / 2
			}
		}
		for _, growth := range part.Growth {
			if len(growth.Roots) < few || area == 0 {
				continue
			}
			strewn := .5 / math.Sqrt(float64(len(growth.Roots))/area)
			share := nearestMean(growth.Roots, strewn) / strewn
			if share <= options.Crowd {
				continue
			}
			found = append(found, sassess.Finding{Code: CodeGrowthSprinkled,
				Severity: sassess.SeverityWarning, PartPath: ref.Path, Region: regionOf(ref.Bounds),
				Measurement: sassess.Measurement{Quantity: "nearest-over-random", Unit: "share",
					Measured: share, Limit: options.Crowd},
				Message: fmt.Sprintf("the %s on %s is sprinkled, not in colonies", growth.Grow, ref.Path),
				Hint: fmt.Sprintf("sea growth crowds in a few places and leaves the rest bare. Set cover: %.2g "+
					"and per-square-metre: %.0f", growth.Cover/2, min(400, 2.5*growth.Per))})
		}
	})
	return found
}

// nearestMean is the mean distance from each root to the nearest other,
// looked for no farther than some spans off.
func nearestMean(roots []groom.Root, span float64) float64 {
	const far = 4
	type cell [3]int32
	of := func(at maths.Vec) cell {
		return cell{int32(math.Floor(at.X / span)), int32(math.Floor(at.Y / span)), int32(math.Floor(at.Z / span))}
	}
	grid := map[cell][]int{}
	for i, root := range roots {
		grid[of(root.At)] = append(grid[of(root.At)], i)
	}
	sum := 0.0
	for i, root := range roots {
		here, best := of(root.At), far*span
		for ring := int32(0); ring <= far && best > float64(ring-1)*span; ring++ {
			for x := -ring; x <= ring; x++ {
				for y := -ring; y <= ring; y++ {
					for z := -ring; z <= ring; z++ {
						if max(x, -x, y, -y, z, -z) != ring {
							continue
						}
						for _, j := range grid[cell{here[0] + x, here[1] + y, here[2] + z}] {
							if j != i {
								best = min(best, roots[j].At.Sub(root.At).Len())
							}
						}
					}
				}
			}
		}
		sum += best
	}
	return sum / float64(len(roots))
}

// gross finds the largest of each growth, where it is larger than its kind
// gets.
func (options SeawornOptions) gross(subject sassess.Subject) []sassess.Finding {
	var found []sassess.Finding
	seaworn(subject, func(ref sassess.PartRef, part SeawornPart) {
		for _, growth := range part.Growth {
			limit, known := options.Gross[growth.Grow]
			if !known || len(growth.Roots) == 0 {
				continue
			}
			largest := growth.Roots[0]
			for _, root := range growth.Roots {
				if root.Size > largest.Size {
					largest = root
				}
			}
			if largest.Size <= limit {
				continue
			}
			found = append(found, sassess.Finding{Code: CodeGrowthGross,
				Severity: sassess.SeverityWarning, PartPath: ref.Path,
				Region: sassess.PointRegion(largest.At, largest.Size),
				Measurement: sassess.Measurement{Quantity: "across", Unit: "m",
					Measured: largest.Size, Limit: limit},
				Message: fmt.Sprintf("a %s on %s is %.2f m across", growth.Grow, ref.Path, largest.Size),
				Hint:    fmt.Sprintf("set most: %.2g; past that a %s makes the ship look like a model", limit, growth.Grow)})
		}
	})
	return found
}

// regionOf is a part's whole box, seen from its middle.
func regionOf(box maths.Box) sassess.Region {
	return sassess.Region{Area: box, Focus: box.Min.Add(box.Max).Scale(.5)}
}
