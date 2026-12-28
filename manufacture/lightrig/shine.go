package lightrig

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
)

// A Shine moves with time and is filtered by the pixel's width.
var (
	_ texture.Timed       = Shine{}
	_ texture.Footprinted = Shine{}
)

// table is one driver's levels, filled once a time and shared by every
// board on it.
type table struct {
	driver Driver
	lamps  int
	lock   sync.Mutex
	at     time.Duration
	last   []float64
}

// levels is the table at a time. A table handed out is never written to
// again.
func (shared *table) levels(at time.Duration) []float64 {
	shared.lock.Lock()
	defer shared.lock.Unlock()
	if shared.last == nil || shared.at != at {
		filled := make([]float64, shared.lamps)
		shared.driver.Fill(filled, at)
		shared.at, shared.last = at, filled
	}
	return shared.last
}

// Board is a driver on a rig.
type Board struct {
	rig   Rig
	table *table
	lock  sync.Mutex
	at    time.Duration
	last  *view
	first sync.Once
	still *view
}

// NewBoard puts a driver on a rig.
func NewBoard(rig Rig, driver Driver) (*Board, error) {
	if rig == nil || driver == nil {
		return nil, fmt.Errorf("%w: a board needs a rig and a driver",
			ErrRig)
	}
	return &Board{rig: rig,
		table: &table{driver: driver, lamps: rig.Len()}}, nil
}

// On is a board for another rig of as many lamps, such as a mirror,
// reading this board's own table.
func (board *Board) On(rig Rig) (*Board, error) {
	if rig == nil || rig.Len() != board.rig.Len() {
		return nil, fmt.Errorf("%w: one table drives rigs of one length",
			ErrRig)
	}
	return &Board{rig: rig, table: board.table}, nil
}

// Rig is the board's lamps.
func (board *Board) Rig() Rig { return board.rig }

// Levels is one level for each lamp at a time. It must not be written
// to.
func (board *Board) Levels(at time.Duration) []float64 {
	return board.table.levels(at)
}

// Shine is the light the lamps of a kind give off, as a texture of the
// mesh that holds them.
func (board *Board) Shine(kind int) Shine {
	return Shine{board: board, kind: kind}
}

// Paint is the body colour of the lamps of a kind, the same way.
func (board *Board) Paint(kind int) Shine {
	return Shine{board: board, kind: kind, paint: true}
}

// view is the board's table at a time, kept while it is the last asked.
func (board *Board) view(at time.Duration) *view {
	levels := board.table.levels(at)
	board.lock.Lock()
	defer board.lock.Unlock()
	if board.last == nil || board.at != at {
		board.at, board.last = at, &view{rig: board.rig, levels: levels}
	}
	return board.last
}

// start is the view at time nought, for a texture never ticked.
func (board *Board) start() *view {
	board.first.Do(func() { board.still = board.view(0) })
	return board.still
}

// Shine is one kind's lamps as a texture: a point on a lamp has that
// lamp's light, and a point on no lamp is dark. It is safe to ask from
// many goroutines at once.
type Shine struct {
	board *Board
	kind  int
	paint bool
	seen  *view
}

// Tick is the texture as its table stands at a time.
func (shine Shine) Tick(elapsed time.Duration) texture.Texture {
	shine.seen = shine.board.view(elapsed)
	return shine
}

// At is the light of the lamp the point is on.
func (shine Shine) At(point maths.Vec) maths.Light {
	return shine.Within(point, 0)
}

// Within is At for a pixel footprint wide. Where the pixel is wider than
// the lamps are apart, it is the mean of the lamps of the kind around
// the one the point is on, so far lamps do not sparkle.
func (shine Shine) Within(point maths.Vec, footprint float64) maths.Light {
	rig := shine.board.rig
	number, found := rig.Find(shine.kind, point)
	if !found {
		return maths.Light{}
	}
	seen := shine.seen
	if seen == nil {
		seen = shine.board.start()
	}
	base := meanReaches * reach(rig.Kinds())
	if !(footprint > base) {
		colour, glow := seen.light(number)
		return shine.pick(mean{colour: colour, glow: glow})
	}
	level := int(math.Ceil(math.Log2(min(footprint/base, widestCells))))
	edge := base * math.Exp2(float64(level))
	at := patch{kind: shine.kind, cell: cellAt(rig.Lamp(number).At, edge)}
	return shine.pick(seen.means(level, edge)[at])
}

// pick is the half of a lamp's light this texture paints.
func (shine Shine) pick(light mean) maths.Light {
	if shine.paint {
		return light.colour
	}
	return light.glow
}

// Averaging by pixel width.
const (
	// meanReaches is how many of the widest reach a pixel must be wider
	// than before lamps are averaged. Picked 2026-12-22: about the space
	// between the porcupine's lamps.
	meanReaches = 4
	// meanLevels is how many doublings of that width are averaged over.
	// Picked 2026-12-22: at sixteen a cell is wider than any hull.
	meanLevels = 17
	// widestCells is the widest pixel counted, in base widths.
	widestCells = 1 << (meanLevels - 1)
)

// patch is the lamps of one kind in one cell.
type patch struct {
	kind int
	cell cell
}

// mean is the average light of some lamps.
type mean struct {
	colour, glow maths.Light
	count        int
}

// view is one time's levels on one rig, with the means worked out as
// they are first asked for.
type view struct {
	rig    Rig
	levels []float64
	wide   [meanLevels]struct {
		once  sync.Once
		means map[patch]mean
	}
}

// light is a lamp's colour and glow at its level.
func (seen *view) light(number int) (colour, glow maths.Light) {
	kind := seen.rig.Lamp(number).Kind
	return seen.rig.Kinds()[kind].Curve.At(seen.levels[number])
}

// means is the average light of each kind in each cell of an edge, made
// once for each width.
func (seen *view) means(level int, edge float64) map[patch]mean {
	wide := &seen.wide[level]
	wide.once.Do(func() { wide.means = seen.average(edge) })
	return wide.means
}

// average sums every lamp into its cell and divides.
func (seen *view) average(edge float64) map[patch]mean {
	sums := map[patch]mean{}
	for number := range seen.rig.Len() {
		lamp := seen.rig.Lamp(number)
		at := patch{kind: lamp.Kind, cell: cellAt(lamp.At, edge)}
		colour, glow := seen.light(number)
		sum := sums[at]
		sum.colour = sum.colour.Add(colour)
		sum.glow = sum.glow.Add(glow)
		sum.count++
		sums[at] = sum
	}
	for at, sum := range sums {
		share := 1 / float64(sum.count)
		sum.colour = sum.colour.Scale(share)
		sum.glow = sum.glow.Scale(share)
		sums[at] = sum
	}
	return sums
}
