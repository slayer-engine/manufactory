package clothing

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// cut is the coat's shape at one height: half its width, and how far its
// front and back stand from the middle line, in metres.
type cut struct{ y, half, front, back float64 }

// pattern is the straight boxy cut, from the hem up to the neck; picked
// against the adult male's sections.
var pattern = []cut{
	{.72, .208, .200, .170}, {.90, .192, .188, .168}, {1.05, .180, .168, .142},
	{1.22, .188, .178, .146}, {1.30, .194, .168, .146}, {1.36, .205, .128, .134},
	{1.40, .170, .100, .116}, {1.44, .100, .082, .104},
}

// The torso's table: how many ways round and heights up it is held, and
// its middle line's place fore of the spine, in metres.
const (
	round      = 128
	step       = .008
	middleZ    = .008
	hemHeight  = .722
	neckline   = 1.436
	squareness = 2.5 // of the superellipse; 2 is an ellipse
)

// levels is how many heights the table holds.
const levels = 92

// trunkTable is the coat's outer radius round the trunk, by height.
type trunkTable struct{ radius [levels][round]float64 }

// cutAt is the pattern at a height.
func cutAt(y float64) cut {
	low := pattern[0]
	for _, high := range pattern[1:] {
		if y <= high.y {
			share := min(max((y-low.y)/(high.y-low.y), 0), 1)
			mix := func(a, b float64) float64 { return a + (b-a)*share }
			return cut{y, mix(low.half, high.half), mix(low.front, high.front),
				mix(low.back, high.back)}
		}
		low = high
	}
	return low
}

// designed is the pattern's radius at an angle from straight ahead,
// turning towards the wearer's left.
func (one cut) designed(angle float64) float64 {
	sine, cosine := math.Sincos(angle)
	deep := one.back
	if cosine > 0 {
		deep = one.front
	}
	return math.Pow(math.Pow(math.Abs(sine)/one.half, squareness)+
		math.Pow(math.Abs(cosine)/deep, squareness), -1/squareness)
}

// around is the angle and radius of a place about the middle line.
func around(at maths.Vec) (angle, radius float64) {
	angle = math.Atan2(at.X, at.Z-middleZ)
	return math.Mod(angle+2*math.Pi, 2*math.Pi), math.Hypot(at.X, at.Z-middleZ)
}

// support is the least radius that clears the skin by room, at each place
// of the table.
func support(skin []maths.Vec, room float64) *trunkTable {
	var need trunkTable
	for _, at := range skin {
		angle, radius := around(at)
		level := int(math.Round((at.Y - hemHeight) / step))
		way := int(math.Round(angle / (2 * math.Pi) * round))
		for up := level - 2; up <= level+2; up++ {
			if up < 0 || up >= levels {
				continue
			}
			for turn := way - 2; turn <= way+2; turn++ {
				k := (turn + round) % round
				need.radius[up][k] = max(need.radius[up][k], radius+room)
			}
		}
	}
	return &need
}

// fit is the pattern, let out wherever the skin needs it, and eased.
func fit(skin []maths.Vec, room float64) *trunkTable {
	need := support(skin, room)
	var made trunkTable
	for level := range levels {
		one := cutAt(hemHeight + float64(level)*step)
		for k := range round {
			made.radius[level][k] = max(need.radius[level][k],
				one.designed(2*math.Pi*float64(k)/round))
		}
	}
	for range easings {
		before := made
		for level := range levels {
			down, up := max(level-1, 0), min(level+1, levels-1)
			for k := range round {
				mean := (before.radius[down][k] + before.radius[up][k] +
					before.radius[level][(k+1)%round] + before.radius[level][(k+round-1)%round]) / 4
				made.radius[level][k] = max(need.radius[level][k], mean)
			}
		}
	}
	return &made
}

// easings is how many times the fitted cloth is let fall smooth.
const easings = 24

// at is the table's radius at an angle and height.
func (table *trunkTable) at(angle, y float64) float64 {
	turn := math.Mod(angle/(2*math.Pi)+4, 1) * round
	up := min(max((y-hemHeight)/step, 0), float64(levels-1)-1e-6)
	k, level := int(turn)%round, int(up)
	right, high := turn-math.Floor(turn), up-float64(level)
	low := table.radius[level][k]*(1-right) + table.radius[level][(k+1)%round]*right
	top := table.radius[level+1][k]*(1-right) + table.radius[level+1][(k+1)%round]*right
	return low*(1-high) + top*high
}

// folds is how far the cloth stands out in its folds at a place: a few
// heavy hanging ones low down, and drag from the armpits. Never inward.
func folds(seed uint64, angle, y float64) float64 {
	wander := noise.Fractal(seed, 2.2*math.Cos(angle), 2.2*math.Sin(angle), 1.7*y, 3)
	hang := .5 + .5*math.Sin(7*angle+5*wander)
	low := ease(1.24, .86, y)
	deep := .011 * low * hang * hang * hang
	side := math.Abs(math.Sin(angle))
	drag := .5 + .5*math.Sin(95*(y-.11*side)+4*wander)
	deep += .0045 * drag * drag * side * side * ease(1.02, 1.12, y) *
		ease(1.30, 1.18, y)
	return deep + .0022*max(0, wander+.3)
}

// on is the place on the coat's trunk at an angle and height, lifted out
// by lift metres.
func (made *tailor) on(angle, y, lift float64) maths.Vec {
	radius := made.table.at(angle, y) + folds(made.coat.Seed, angle, y) + lift
	sine, cosine := math.Sincos(angle)
	return maths.V(radius*sine, y, middleZ+radius*cosine)
}

// opening is the half angle of the throat's V at a height.
func opening(y float64) float64 {
	return .62 * math.Pow(min(max((y-vPoint)/(neckline-vPoint), 0), 1), .85)
}

// vPoint is the height the front parts at.
const vPoint = 1.215
