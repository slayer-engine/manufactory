package visage

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// fold is a line that the skin of a cheek folds along when what is beside it is
// drawn toward it. The mouth's corner goes up and out in a smile, and the cheek
// stands over it. A row of actions.yaml says each number.
type fold struct {
	// Line is where it lies on the usual adult's left: across, up, and how
	// strong it is there.
	Line   []place    `yaml:"line"`
	Toward [2]float64 `yaml:"toward"`
	By     [2]string  `yaml:"by"`
	From   float64    `yaml:"from"`
	Full   float64    `yaml:"full"`
	Deep   float64    `yaml:"deep"`
	Wide   float64    `yaml:"wide"`
	Proud  float64    `yaml:"proud"`
	Beside float64    `yaml:"beside"`

	// curve goes through the line's places in many short steps, and by are the
	// numbers of the places By names.
	curve []place
	by    [2]int
}

// prepareFolds finds the places that the folds go by.
func (made *muscles) prepareFolds() error {
	made.folds = slices.Sorted(maps.Keys(made.Folds))
	for _, name := range made.folds {
		one := made.Folds[name]
		if len(one.Line) < 2 || one.Wide <= 0 || one.Beside <= 0 || one.Full <= one.From {
			return fmt.Errorf("visage: the fold %s has no line, or no width", name)
		}
		for end, by := range one.By {
			number, known := made.shaper.number[by]
			if !known {
				return fmt.Errorf("visage: the fold %s: no handle is called %s", name, by)
			}
			one.by[end] = number
		}
		one.curve = curved(one.Line)
	}
	return nil
}

// curved is a smooth line through some places, in short steps.
func curved(line []place) []place {
	const steps = 8
	at := func(i int) place { return line[max(0, min(len(line)-1, i))] }
	var made []place
	for i := range len(line) - 1 {
		for step := range steps {
			var next place
			for axis := range next {
				next[axis] = catmullRom(at(i - 1)[axis], at(i)[axis], at(i + 1)[axis],
					at(i + 2)[axis], float64(step)/steps)
			}
			made = append(made, next)
		}
	}
	return append(made, at(len(line)))
}

// besideMouth is the skin round the mouth as far as the ears, by where it is on
// the usual adult.
var besideMouth patches

// The folds are whole on the front of the face, as far back as the first of
// these, and past the second there are none: the neck is behind the jaw there,
// and as high, and has nothing to do with them.
const foldsWhole, foldsEnd = -44, -72

// findCheeks finds it. The insides of the mouth and the nose are none of it.
func findCheeks(levels int) (*patch, error) {
	// the last ring of each, from the skin in, that is not yet lip or lid
	last := map[string]int{"": 0, "mouth": 2, "eye": 2}
	rest, err := Over(levels, func(spot Spot) maths.Vec { return spot.Rest })
	if err != nil {
		return nil, err
	}
	outside, err := Over(levels, func(spot Spot) maths.Vec {
		if ring, known := last[spot.Part]; known && spot.Ring <= ring {
			return maths.V(1, 0, 0)
		}
		return maths.Vec{}
	})
	if err != nil {
		return nil, err
	}
	return newPatch(levels, rest, func(point int) bool {
		// as far as any fold reaches, or its last faint edge is a row of specks
		const whole, from, to, low, high = .9, 8, 68, -98, -17
		at, aside := rest[point], math.Abs(rest[point].X)
		return outside[point].X > whole && aside > from && aside < to &&
			at.Y > low && at.Y < high && at.Z > foldsEnd
	})
}

// drawn is how much of a fold there is at its beginning and at its end on one
// side, nought to one, by how far the places it goes by have come toward it.
func (head *Head) drawn(one *fold, side int) (made [2]float64) {
	for end, number := range one.by {
		gone := head.gone.handle(number, side).Sub(*head.still.gone.handle(number, side))
		if side == right {
			gone = flipped(gone)
		}
		toward := gone.X*one.Toward[0] + gone.Y*one.Toward[1]
		made[end] = maths.Smooth(one.From, one.Full, toward)
	}
	return made
}

// folding is how much there is of every fold, on both sides and at both ends, and
// whether there is any.
func (head *Head) folding(done *muscles) (much [][2][2]float64, some bool) {
	much = make([][2][2]float64, len(done.folds))
	for i, name := range done.folds {
		for side := range much[i] {
			much[i][side] = head.drawn(done.Folds[name], side)
			some = some || much[i][side] != [2]float64{}
		}
	}
	return much, some
}

// foldCheeks folds a skin so finely divided beside the mouth, if what the face
// does draws it there.
func (head *Head) foldCheeks(points []maths.Vec, levels int) error {
	done, err := theMuscles()
	if err != nil {
		return err
	}
	much, some := head.folding(done)
	if levels < Fine || !some {
		return nil
	}
	found, err := besideMouth.of(levels, findCheeks)
	if err != nil {
		return err
	}
	found.raise(points, func(at maths.Vec) float64 {
		side, high := left, 0.0
		if at.X < 0 {
			side, at = right, flipped(at)
		}
		for i, name := range done.folds {
			high += done.Folds[name].high(at, much[i][side]) *
				(1 + head.values[side]["age-cheeks"])
		}
		return high
	})
	return nil
}

// high is how far the skin stands out at a place because of the fold, and in,
// where it is less than nought: in along the line, and out beside it, where the
// cheek hangs over.
func (one *fold) high(at maths.Vec, much [2]float64) float64 {
	const begins, ends = .1, .65 // of the line, where the one end hands to the other
	off, share, strong := one.from(at)
	amount := strong * mix(much[0], much[1], maths.Smooth(begins, ends, share)) *
		maths.Smooth(foldsEnd, foldsWhole, at.Z)
	const round = .7 // of beside: half as wide as what stands out is
	return one.Deep * amount * (one.Proud*hump((off-one.Beside)/(round*one.Beside)) -
		hump(off/one.Wide))
}

// hump is one at nought and round about it, much as a bell is, and nothing at all
// two away: a bell never ends, and what cuts it off can be seen.
func hump(off float64) float64 {
	const ends = 2
	left := max(0, 1-off*off/(ends*ends))
	return left * left * left
}

// from is how far a place is off the line as seen from ahead, more than nought on
// the cheek's side, and which share of the line is nearest to it, and how strong
// it is there.
func (one *fold) from(at maths.Vec) (off, share, strong float64) {
	here, near := maths.V(at.X, at.Y, 0), math.Inf(1)
	count := float64(len(one.curve) - 1)
	for i := range one.curve[1:] {
		a, b := one.curve[i], one.curve[i+1]
		from, to := maths.V(a[0], a[1], 0), maths.V(b[0], b[1], 0)
		way := to.Sub(from)
		along := max(0, min(1, here.Sub(from).Dot(way)/way.Dot(way)))
		away := here.Sub(from.Add(way.Scale(along)))
		if away.Len() < near {
			near = away.Len()
			off = math.Copysign(near, way.X*away.Y-way.Y*away.X)
			share, strong = (float64(i)+along)/count, mix(a[2], b[2], along)
		}
	}
	return off, share, strong
}
