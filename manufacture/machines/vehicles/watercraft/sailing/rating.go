package sailing

import "math"

// The Universal Rule, by which the big American classes were raced: a longer or
// more canvassed boat rates higher, and a heavier one lower. From 1909,
//
//	rating = 0.18 x L x sqrt(sail) / cube root of displacement
//
// in feet, square feet and cubic feet. Read at
// navalmarinearchive.com/research/yacht_rating/universal_1903-35.html, 2026-12-23.
//
// L is the waterline, as it is in that page's table for the 76 foot class, all
// of whose rows come to 76 by it. The rule also added to L for a boat too full in
// her ends. That is left out here, so a boat with very full ends rates a little
// more than this says.

// RatingJ is what a boat of the 76 foot class, which is called J, may rate.
const RatingJ = 76

// The rule's own number, and how many feet there are in a metre.
const (
	ratingShare = .18
	feet        = 1 / .3048
)

// Rating is what she rates in feet with so many square metres of sail.
func (hull *Hull) Rating(sail float64) float64 {
	weight := hull.Of(Displacement) / SeaWater * feet * feet * feet
	return ratingShare * hull.Of(Waterline) * feet *
		math.Sqrt(sail*feet*feet) / math.Cbrt(weight)
}
