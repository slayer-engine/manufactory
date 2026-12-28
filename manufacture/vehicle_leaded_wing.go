package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// A leaded wing is an insect's wing made as a church window is. Its long veins
// run from the root out to the margin, front edge first, and are bars of the
// part's own finish. Between each two the glass is cut in pieces, and every
// piece is held in lead. The wing lies out along x, its front edge toward minus
// z, in the frame of the hinge at its root.

// vehicleLeadedWing is what a leaded wing is made from.
type vehicleLeadedWing struct {
	// Veins are the long veins, the front edge first and the back edge last.
	Veins []wingVein `yaml:"veins"`
	// Cuts are how the glass between each vein and the next is cut.
	Cuts []wingCut `yaml:"cuts"`
	// Front and Back are the glass along either edge, root to tip, as the
	// share of red, green and blue that gets through it.
	Front [][3]float64 `yaml:"front"`
	Back  [][3]float64 `yaml:"back"`
	// Margin colours the last piece of every band, at the wing's rim.
	Margin [3]float64 `yaml:"margin"`
	// Mark is the dark cell a wasp has on its front edge, and MarkAt how far
	// along the first band it is, from nought to one.
	Mark   [3]float64 `yaml:"mark"`
	MarkAt float64    `yaml:"mark-at"`
	// Thick is the glass's thickness and Lead how wide the lead is.
	Thick float64 `yaml:"thick"`
	Lead  float64 `yaml:"lead"`
	// Milk is how much of its own colour the glass gives back, as opal glass
	// does; the rest goes through.
	Milk float64 `yaml:"milk"`
	// Glow is the light the glass gives of itself, as a share of its colour:
	// a little keeps its colours at night with nothing bright beyond it.
	Glow float64 `yaml:"glow,omitempty"`
	// Vary is how far one piece's colour strays from the next's.
	Vary float64 `yaml:"vary"`
	// Port turns it over for the other side.
	Port bool `yaml:"port,omitempty"`
}

// wingVein is one long vein: how wide at its root, and its places out from it.
type wingVein struct {
	Name   string       `yaml:"name"`
	Wide   float64      `yaml:"wide"`
	Points [][3]float64 `yaml:"points"`
}

// wingCut is how the glass between two veins is cut: how many pieces along it,
// and how many side by side.
type wingCut struct {
	Along int `yaml:"along"`
	Rows  int `yaml:"rows"`
}

// The numbers a wing is drawn with. All are picked by eye.
const (
	wingSteps   = 240  // places kept along each vein
	wingFine    = .05  // the longest straight side of a piece, metres
	wingGap     = .30  // how far the glass stops inside its lead's edge
	wingTaper   = .72  // how much of its width a vein has lost at the margin
	wingBarTall = .80  // how tall a vein is for its width
	wingWobble  = .022 // how far hand-made glass leans, radians
	wingShades  = 13   // steps to a colour, so that glasses are dozens
	wingStray   = .62  // how far a piece strays along the band, in its length
	leadedLean  = .50  // and across it, in a row's width
	leadedClear = .004 // the least of a colour any glass lets through
	wingRim     = 7.0  // how late the margin's curve is felt along a band
	mostPieces  = 400  // pieces along one band
)

// checkLeadedWing refuses a wing that cannot be made, and says what it wants.
func (spec vehiclePartSpec) checkLeadedWing() (maths.Box, error) {
	w := spec.LeadedWing
	if w == nil || len(w.Veins) < 2 || len(w.Veins) > 24 {
		return maths.Box{}, fmt.Errorf("a leaded wing wants its leaded-wing, " +
			"with 2 to 24 veins")
	}
	if len(w.Cuts) != len(w.Veins)-1 {
		return maths.Box{}, fmt.Errorf("a wing of %d veins wants %d cuts, one between "+
			"each two: it has %d", len(w.Veins), len(w.Veins)-1, len(w.Cuts))
	}
	for i, cut := range w.Cuts {
		if cut.Along < 1 || cut.Along > mostPieces || cut.Rows < 1 || cut.Rows > 12 {
			return maths.Box{}, fmt.Errorf("cut %d wants 1 to %d along and 1 to 12 rows",
				i+1, mostPieces)
		}
	}
	if err := w.checkLooks(); err != nil {
		return maths.Box{}, err
	}
	return w.checkVeins(spec.side(1))
}

// checkLooks refuses glass that is no colour, or has no thickness.
func (w vehicleLeadedWing) checkLooks() error {
	if !vehicleDims(w.Thick, w.Lead) || !(w.Milk >= 0 && w.Milk < 1) ||
		!(w.Vary >= 0 && w.Vary <= 1) || !(w.MarkAt >= 0 && w.MarkAt <= 1) {
		return fmt.Errorf("a wing wants thick and lead in metres, and milk, vary and " +
			"mark-at from 0 to 1")
	}
	if !(w.Glow >= 0 && w.Glow <= 10) || (w.Glow > 0 && w.Milk == 0) {
		return fmt.Errorf("a wing's glow is from 0 to 10, and only glass with some " +
			"milk in it can show one")
	}
	if len(w.Front) == 0 || len(w.Back) == 0 {
		return fmt.Errorf("a wing wants its glass along the front and the back, root to tip")
	}
	all := append(append([][3]float64{w.Margin, w.Mark}, w.Front...), w.Back...)
	for _, colour := range all {
		for _, share := range colour {
			if !(share >= 0 && share <= 1) {
				return fmt.Errorf("glass %v is a share of the light, 0 to 1", colour)
			}
		}
	}
	return nil
}

// checkVeins refuses a vein that goes nowhere, and bounds the rest.
func (w vehicleLeadedWing) checkVeins(hand float64) (maths.Box, error) {
	var box maths.Box
	for i, vein := range w.Veins {
		if !vehicleDims(vein.Wide) || len(vein.Points) < 2 || len(vein.Points) > 64 {
			return maths.Box{}, fmt.Errorf("vein %q wants a width and 2 to 64 points", vein.Name)
		}
		for k, p := range vein.Points {
			if !vehicleValues(p[:], 10000) ||
				(k > 0 && vehicleVec(p).Near(vehicleVec(vein.Points[k-1]), 1e-5)) {
				return maths.Box{}, fmt.Errorf("vein %q point %d is the one before again",
					vein.Name, k+1)
			}
		}
		room := vein.Wide + .3
		for k, at := range runOf(vein.Points).at {
			at.X *= hand
			out := maths.V(room, room, room)
			one := maths.NewBox(at.Sub(out), at.Add(out))
			if i == 0 && k == 0 {
				box = one
			}
			box = enclosing(box, one)
		}
	}
	return box, nil
}

// side is which hand a wing or a carapace is drawn for.
func (spec vehiclePartSpec) side(hand float64) float64 {
	if (spec.LeadedWing != nil && spec.LeadedWing.Port) ||
		(spec.Carapace != nil && spec.Carapace.Port) {
		return -hand
	}
	return hand
}

// run is a smooth line through some points, kept at even steps of its length.
type run struct {
	at   []maths.Vec
	long float64
}

// runOf carries a line smoothly through its points.
func runOf(points [][3]float64) run {
	const fine = 24
	var dense []maths.Vec
	last := len(points) - 1
	for k := range last {
		a, b := vehicleVec(points[max(k-1, 0)]), vehicleVec(points[k])
		c, d := vehicleVec(points[k+1]), vehicleVec(points[min(k+2, last)])
		for i := range fine {
			dense = append(dense, catmullRom(a, b, c, d, float64(i)/fine))
		}
	}
	return paced(append(dense, vehicleVec(points[last])), wingSteps)
}

// paced is a line of places again, at even steps of its length.
func paced(dense []maths.Vec, steps int) run {
	far := make([]float64, len(dense))
	for i := 1; i < len(dense); i++ {
		far[i] = far[i-1] + dense[i].Sub(dense[i-1]).Len()
	}
	made := run{long: far[len(far)-1]}
	k := 0
	for i := range steps + 1 {
		want := made.long * float64(i) / float64(steps)
		for k < len(dense)-2 && far[k+1] < want {
			k++
		}
		share := 0.0
		if far[k+1] > far[k] {
			share = min(max((want-far[k])/(far[k+1]-far[k]), 0), 1)
		}
		made.at = append(made.at, drawnBetween(dense[k], dense[k+1], share))
	}
	return made
}

// place is where the line is at a share of its length.
func (line run) place(share float64) maths.Vec {
	last := len(line.at) - 1
	along := min(max(share, 0), 1) * float64(last)
	k := min(int(along), last-1)
	return drawnBetween(line.at[k], line.at[k+1], along-float64(k))
}

// blade is a wing with its veins run: a place on it is a band, a share along
// that band and a share across it.
type blade struct {
	vehicleLeadedWing
	veins []run
	hand  float64
	seed  uint64
}

// bladed runs the wing's veins.
func (spec vehiclePartSpec) bladed(hand float64) blade {
	made := blade{vehicleLeadedWing: *spec.LeadedWing,
		hand: spec.side(hand), seed: spec.Seed}
	for _, vein := range spec.LeadedWing.Veins {
		made.veins = append(made.veins, runOf(vein.Points))
	}
	return made
}

// place is a place on the wing. Toward the margin the band's end is bent out
// to a smooth curve through the ends of all the veins, so that the rim is one
// line and not a row of corners.
func (made blade) place(band int, along, across float64) maths.Vec {
	flat := drawnBetween(made.veins[band].place(along), made.veins[band+1].place(along), across)
	end := func(k int) maths.Vec {
		return made.veins[min(max(k, 0), len(made.veins)-1)].place(1)
	}
	rim := catmullRom(end(band-1), end(band), end(band+1), end(band+2), across)
	chord := drawnBetween(end(band), end(band+1), across)
	at := flat.Add(rim.Sub(chord).Scale(math.Pow(min(max(along, 0), 1), wingRim)))
	at.X *= made.hand
	return at
}

// out is the way out of the wing's upper face at a place.
func (made blade) out(band int, along, across float64) maths.Vec {
	const near = .01
	a := made.place(band, min(along+near, 1), across).
		Sub(made.place(band, max(along-near, 0), across))
	b := made.place(band, along, min(across+near, 1)).
		Sub(made.place(band, along, max(across-near, 0)))
	up := b.Cross(a)
	if up.Y < 0 {
		up = up.Neg()
	}
	return up.Unit()
}

// wingPiece is one piece of glass: its corners in its band, in metres along and
// across it, its middle, and its colour.
type wingPiece struct {
	band   int
	cell   [][2]float64
	seed   [2]float64
	colour [3]float64
	number int
}

// size is how long a band is and how wide at its middle, in metres.
func (made blade) size(band int) (long, wide float64) {
	long = (made.veins[band].long + made.veins[band+1].long) / 2
	wide = made.place(band, .6, 0).Sub(made.place(band, .6, 1)).Len()
	return long, max(wide, .01)
}

// seeds are the places the pieces of a band grow round, row by row. The rows
// are set over by half, so that where there are more than one the lead between
// them runs in the six-sided net a wing has toward its back edge.
func (made blade) seeds(band int) [][2]float64 {
	cut := made.Cuts[band]
	long, wide := made.size(band)
	var places [][2]float64
	for row := range cut.Rows {
		for k := range cut.Along {
			stray := noise.Hash2(made.seed, int64(band*100+row), int64(k)) - .5
			lean := noise.Hash2(made.seed+7, int64(band*100+row), int64(k)) - .5
			along := (float64(k) + .5 + .5*float64(row%2) + wingStray*stray) / float64(cut.Along)
			if cut.Rows > 1 {
				along -= .25 / float64(cut.Along)
			}
			across := (float64(row) + .5 + leadedLean*lean) / float64(cut.Rows)
			places = append(places, [2]float64{along * long, across * wide})
		}
	}
	return places
}

// pieces cuts a band's glass: each piece is what is nearer its own seed than
// any other's.
func (made blade) pieces(band int) []wingPiece {
	long, wide := made.size(band)
	seeds := made.seeds(band)
	var cut []wingPiece
	for i, one := range seeds {
		cell := [][2]float64{{0, 0}, {long, 0}, {long, wide}, {0, wide}}
		for j, other := range seeds {
			if i != j {
				cell = nearerThan(cell, one, other, 0)
			}
		}
		if len(cell) < 3 {
			continue
		}
		piece := wingPiece{band: band, cell: cell, seed: one, number: i}
		piece.colour = made.tint(piece, long, wide)
		cut = append(cut, piece)
	}
	return cut
}

// tint is a piece's colour: by how far out it is and how far back, strayed a
// little, with the rim's and the mark's own.
func (made blade) tint(piece wingPiece, long, wide float64) [3]float64 {
	draw := func(what int) float64 {
		return noise.Hash2(made.seed+31, int64(piece.band*1000+piece.number), int64(what)) - .5
	}
	if made.MarkAt > 0 && piece.band == 0 && cellHolds(piece.cell, [2]float64{made.MarkAt * long, wide / 2}) {
		return made.Mark
	}
	along := piece.seed[0]/long + .30*made.Vary*draw(1)
	back := (float64(piece.band)+piece.seed[1]/wide)/float64(len(made.Cuts)) + .5*made.Vary*draw(2)
	front, rear := blendAt(made.Front, along), blendAt(made.Back, along)
	rim := 0.0
	for _, corner := range piece.cell {
		if corner[0] > long*(1-1e-6) {
			rim = .75
		}
	}
	bright := math.Exp(1.3 * made.Vary * draw(3))
	var colour [3]float64
	for i := range colour {
		share := min(max(back, 0), 1)
		colour[i] = (front[i]*(1-share)+rear[i]*share)*(1-rim) + made.Margin[i]*rim
		colour[i] = min(max(colour[i]*bright, leadedClear), 1)
	}
	return colour
}

// blendAt is a row of colours read at a share of the way along it.
func blendAt(row [][3]float64, share float64) [3]float64 {
	along := min(max(share, 0), 1) * float64(len(row)-1)
	k := min(int(along), max(len(row)-2, 0))
	next, part := min(k+1, len(row)-1), along-float64(k)
	var made [3]float64
	for i := range made {
		made[i] = row[k][i]*(1-part) + row[next][i]*part
	}
	return made
}

// cellHolds is whether a many-sided cell with no hollow in it has a place
// inside.
func cellHolds(cell [][2]float64, at [2]float64) bool {
	side := 0.0
	for i, p := range cell {
		q := cell[(i+1)%len(cell)]
		turn := (q[0]-p[0])*(at[1]-p[1]) - (q[1]-p[1])*(at[0]-p[0])
		if turn*side < 0 {
			return false
		}
		if turn != 0 {
			side = turn
		}
	}
	return true
}
