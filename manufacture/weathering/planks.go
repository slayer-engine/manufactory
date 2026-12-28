package weathering

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Planks is a timber deck: boards that lie along Z, tarred between, their
// varnish worn off where feet have been. Space places it, as it does Metal.
type Planks struct {
	Space maths.Subspace
	Base  maths.Light
	Seed  uint64
	Wear  float64
}

// The boards, in metres; picked after a ship's deck.
const (
	Board     = .135 // a board's width
	boardLong = 2.4
	caulk     = .006 // the tar between two boards
)

// bare is timber whose varnish has gone; picked by eye.
var bare = maths.RGB(.21, .135, .078)

// At is the paint at a place, seen from no distance.
func (deck Planks) At(point maths.Vec) maths.Light { return deck.Within(point, 0) }

// Within is the paint under a pixel footprint metres wide. Seams and grain
// smaller than the pixel fade to their mean instead of sparkling.
func (deck Planks) Within(point maths.Vec, footprint float64) maths.Light {
	at := deck.Space.Out(point)
	near := func(size float64) float64 { return ease(1.5*size, .4*size, footprint) }
	across := at.X / Board
	board := math.Floor(across)
	along := at.Z/boardLong + noise.Hash2(deck.Seed, int64(board), 0)
	butt := math.Floor(along)
	tone := noise.Hash2(deck.Seed+1, int64(board), int64(butt))
	colour := deck.Base.Scale(.72 + .56*tone)

	// the grain runs with the board, and no two boards share it
	shift := 40 * tone
	grain := noise.Fractal(deck.Seed+2, at.X*46+shift, at.Y*46, at.Z*1.7+shift, 3)
	figure := noise.Fractal(deck.Seed+3, at.X*9+shift, at.Y*9, at.Z*.8+shift, 3)
	colour = colour.Scale(1 + .55*grain*near(.02) + .40*figure)

	trod := noise.Fractal(deck.Seed+4, at.X*.9, at.Y*.9, at.Z*.6, 3)
	scuff := noise.Fractal(deck.Seed+5, at.X*21, at.Y*21, at.Z*5, 2)
	colour = mix(colour, bare.Scale(.8+.4*tone), deck.Wear*.75*ease(-.02, .34, trod+.35*scuff))

	side := (.5 - math.Abs(across-board-.5)) * Board
	end := (.5 - math.Abs(along-butt-.5)) * boardLong
	return mix(colour, soot, .9*ease(caulk, caulk*.5, math.Min(side, end))*near(caulk*2))
}
