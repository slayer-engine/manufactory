package clothing

import (
	"errors"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The names of a bra's materials.
const (
	SilkName = "bra silk"
	LaceName = "bra lace"
	RingName = "bra steel ring"
)

// ErrBra is a bra that cannot be laid down.
var ErrBra = errors.New("manufactory/clothing: a bra needs a table with room " +
	"for it, .20 metres in radius or more, or nought for a floor")

// Bra is a soft silk bra as it was dropped, on nobody. It lies about the
// origin, y up from what it lies on.
type Bra struct {
	// Table is the radius of the round table it was dropped on, in metres:
	// what passes the edge hangs down. Nought is a floor with no edge.
	Table float64
	// Silk and Lace are its colours, as linear reflectances.
	Silk, Lace maths.Light
	Seed       uint64
}

// DefaultBra is black silk with a black lace edge, on the floor.
func DefaultBra() Bra {
	return Bra{Silk: maths.RGB(.0105, .0095, .0120), Lace: maths.RGB(.021, .019, .022), Seed: 1}
}

// The cloth's sizes, in metres; picked by eye for a thing on a table.
const (
	cupRound  = .068  // a cup's half width
	cupHigh   = .042  // how high it still stands
	silkThick = .0022 // the cups' cloth
	threadFat = .0005 // the lace's thread, its half width
	edgeRound = .010  // the turn of the cloth over the table's edge
)

// dropped is a place on the cloth, given flat as x, height and z, once the
// table's edge has had its way. Lengths along the cloth are kept.
func (bra Bra) dropped(x, lift, z float64) maths.Vec {
	rim, out := bra.Table-edgeRound, math.Hypot(x, z)
	if bra.Table == 0 || out <= rim {
		return maths.V(x, lift, z)
	}
	past := out - rim
	turn := min(past/edgeRound, math.Pi/2)
	hang := max(past-edgeRound*math.Pi/2, 0)
	sine, cosine := math.Sincos(turn)
	far := rim + (edgeRound+lift)*sine
	return maths.V(x/out*far, (edgeRound+lift)*cosine-edgeRound-hang, z/out*far)
}

// cup is one soft cup where it lies: its middle, which way its strap goes,
// and the cup it was folded on to, if any.
type cup struct {
	x, z, turn float64
	seed       uint64
	under      *cup
}

// pointed is how far the edge goes out at an angle from the strap, as a
// share of the cup's half width: it comes to a point where the strap is sewn.
func pointed(angle float64) float64 {
	return 1 + .30*math.Pow(max(math.Cos(angle), 0), 7)
}

// high is how high the cup's cloth stands at a place on the table: over the
// cup under it, and nought off both.
func (one *cup) high(x, z float64) float64 {
	if one == nil {
		return 0
	}
	x0, z0 := x-one.x, z-one.z
	angle := math.Atan2(x0, z0) - one.turn
	r := math.Hypot(x0, z0) / (cupRound * pointed(angle))
	slack := noise.Fractal(one.seed, x*15, 0, z*15, 3)
	s, c := math.Sincos(one.turn)
	across, ahead := x0*c-z0*s, x0*s+z0*c
	// two hard creases where it was sat on by nothing but its own weight
	crease := .0085*math.Exp(-math.Pow((across+.55*ahead-.012+.010*slack)/.0060, 2)) +
		.0060*math.Exp(-math.Pow((ahead-.4*across+.022-.012*slack)/.0050, 2))
	own := cupHigh*math.Pow(max(1-r*r, 0), .60)*(1+.34*slack) - crease*max(1-r*r, 0)
	below := one.under.high(x, z)
	if below > 0 {
		below += silkThick + .0016
	}
	// the greater of the two, eased where they meet
	const ease = .006
	return max(own, below) + .25*ease*math.Pow(max(1-math.Abs(own-below)/ease, 0), 2)*min(below/ease, 1)
}

// at is a place on the cup, at an angle from its strap and a share of the
// way out to its edge.
func (one *cup) at(angle, r float64) (x, z float64) {
	s, c := math.Sincos(angle + one.turn)
	far := r * cupRound * pointed(angle)
	return one.x + far*s, one.z + far*c
}

// sewn is the cup's cloth.
func (bra Bra) sewn(one *cup) sheet {
	return draw(113, 113, func(u, v float64) maths.Vec {
		// a square net drawn in to a round one
		a, b := 2*u-1, 1-2*v
		p, q := a*math.Sqrt(1-b*b/2), b*math.Sqrt(1-a*a/2)
		x, z := one.at(math.Atan2(p, q)-one.turn, min(math.Hypot(p, q), 1))
		return bra.dropped(x, silkThick*1.5+one.high(x, z), z)
	})
}

// thread is a round thread along a path.
func thread(count int, fat float64, place func(v float64) maths.Vec) sheet {
	return tube(count, 6, false, func(u, v float64) maths.Vec {
		way := place(min(v+.0008, 1)).Sub(place(max(v-.0008, 0))).Unit()
		side := way.Cross(maths.V(0, 1, 0)).Unit()
		s, c := math.Sincos(2 * math.Pi * u)
		return place(v).Add(side.Scale(fat * c)).Add(way.Cross(side).Scale(fat * s))
	})
}

// lace is the edging of a cup's open side: rows of eyelets worked in
// thread, and a scalloped edge past the silk.
func (bra Bra) lace(one *cup) []sheet {
	const eyelets, from, to = 34, -1.75, 1.75
	worked := func(r, swing, phase float64, scallop bool) sheet {
		return thread(1100, threadFat, func(v float64) maths.Vec {
			angle := from + (to-from)*v
			wave := math.Sin(math.Pi*eyelets*v + phase)
			if scallop {
				wave = math.Abs(math.Sin(math.Pi * eyelets / 2 * v))
			}
			x, z := one.at(angle, r+swing*wave)
			return bra.dropped(x, silkThick*1.5+.0009+one.high(x, z), z)
		})
	}
	var made []sheet
	for _, r := range [4]float64{.82, .90, .98, 1.06} {
		made = append(made, worked(r, .040, 0, false), worked(r, .040, math.Pi, false))
	}
	return append(made, worked(.775, 0, 0, false), worked(1.10, .075, 0, true), worked(1.085, .045, 0, true))
}

// ribbon is a strip of cloth along a run of places, each x, height over
// what it lies on, and z. It rolls on to its edge and back as it goes, by
// up to roll radians, and is flat at both ends.
func (bra Bra) ribbon(run []maths.Vec, wide, roll float64, on *cup, seed uint64) sheet {
	return draw(max(36*len(run), 48), 11, func(u, v float64) maths.Vec {
		at := course(run, v)
		way := course(run, min(v+.004, 1)).Sub(course(run, max(v-.004, 0)))
		way.Y = 0
		way = way.Unit()
		free := min(1, 5*math.Sin(math.Pi*v))
		s, c := math.Sincos(roll * free * math.Sin(7*v*math.Pi+4*noise.Fractal(bra.Seed+seed, v*5, 0, 0, 2)))
		off := (u - .5) * wide
		x, z := at.X-way.Z*off*c, at.Z+way.X*off*c
		rumple := noise.Fractal(bra.Seed+seed, x*46, 0, z*46, 2)
		lift := at.Y + off*s + math.Abs(s)*wide/2 + .0050*free*max(rumple+.15, 0)
		return bra.dropped(x, lift+on.high(x, z), z)
	})
}

// course is a smooth curve through a run of places.
func course(run []maths.Vec, share float64) maths.Vec {
	last := len(run) - 1
	k := min(int(share*float64(last)), last-1)
	t := share*float64(last) - float64(k)
	a, b, c, d := run[max(k-1, 0)], run[k], run[k+1], run[min(k+2, last)]
	return b.Scale(2).Add(c.Sub(a).Scale(t)).
		Add(a.Scale(2).Sub(b.Scale(5)).Add(c.Scale(4)).Sub(d).Scale(t * t)).
		Add(b.Scale(3).Sub(a).Sub(c.Scale(3)).Add(d).Scale(t * t * t)).Scale(.5)
}

// ring is a small wire ring lying flat, longer one way than the other.
func (bra Bra) ring(x, lift, z, long, wide, turn float64) sheet {
	const wire = .0007
	ts, tc := math.Sincos(turn)
	return tube(12, 40, true, func(u, v float64) maths.Vec {
		s, c := math.Sincos(-2 * math.Pi * u)
		rise, out := math.Sincos(2 * math.Pi * v)
		p, q := (long+wire*out)*c, (wide+wire*out)*s
		return bra.dropped(x+p*tc-q*ts, lift+wire*rise, z+p*ts+q*tc)
	})
}

// clasp is the fastening at an end of the band: two rows of little wire
// hooks or eyes across it, back from the end along the run.
func (bra Bra) clasp(run []maths.Vec, rows int) []sheet {
	end := run[len(run)-1]
	way := end.Sub(course(run, .985))
	way.Y = 0
	way = way.Unit()
	turn := math.Atan2(way.Z, way.X)
	var made []sheet
	for row := range rows {
		back := .0015 - .0085*float64(row)
		for _, off := range [2]float64{-.0065, .0065} {
			made = append(made, bra.ring(end.X+way.X*back-way.Z*off, end.Y+.0014,
				end.Z+way.Z*back+way.X*off, .0034, .0021, turn))
		}
	}
	return made
}

// Dropped is the bra where it fell, folded on itself: one cup in the other,
// the two ends of the band bunched beside them with the clasp undone, and a
// strap that found the table's edge.
func (bra Bra) Dropped() ([]thing.Thing, error) {
	if bra.Table != 0 && !(bra.Table >= .20) {
		return nil, ErrBra
	}
	silk := &thing.Material{Name: SilkName, Colour: bra.Silk, Gloss: .03, Satin: .62}
	lace := &thing.Material{Name: LaceName, Colour: bra.Lace, Satin: .8}
	steel := &thing.Material{Name: RingName, Colour: maths.RGB(.55, .55, .56),
		Gloss: .9, Satin: .25, Metal: &thing.Metal{
			N: [3]float64{2.9, 2.9, 2.6}, K: [3]float64{3.1, 3.0, 2.8}}}
	flat := func(places ...[3]float64) []maths.Vec {
		run := make([]maths.Vec, len(places))
		for i, one := range places {
			run[i] = maths.V(one[0], one[1], one[2])
		}
		return run
	}
	first := &cup{x: -.050, z: .150, turn: -.35, seed: bra.Seed + 20}
	second := &cup{x: -.014, z: .158, turn: .30, seed: bra.Seed + 31, under: first}
	hooks := flat([3]float64{.030, .002, .118}, [3]float64{.090, .002, .098},
		[3]float64{.150, .003, .092}, [3]float64{.172, .005, .122},
		[3]float64{.140, .008, .148}, [3]float64{.098, .011, .130},
		[3]float64{.092, .014, .095}, [3]float64{.128, .016, .082},
		[3]float64{.158, .016, .100})
	eyes := flat([3]float64{-.088, .002, .118}, [3]float64{-.128, .002, .080},
		[3]float64{-.135, .003, .030}, [3]float64{-.170, .004, .020},
		[3]float64{-.180, .006, .062}, [3]float64{-.150, .010, .098},
		[3]float64{-.120, .013, .070}, [3]float64{-.128, .015, .036})
	long := flat([3]float64{-.079, .003, .229}, [3]float64{-.092, .003, .300},
		[3]float64{-.128, .003, .372}, [3]float64{-.180, .003, .350},
		[3]float64{-.182, .003, .245}, [3]float64{-.165, .005, .160},
		[3]float64{-.150, .016, .100})
	short := flat([3]float64{.012, .004, .240}, [3]float64{.046, .004, .246},
		[3]float64{.082, .004, .214}, [3]float64{.066, .005, .172},
		[3]float64{.010, .005, .150}, [3]float64{-.020, .005, .122},
		[3]float64{.030, .006, .092}, [3]float64{.084, .021, .112})
	type piece struct {
		cloth sheet
		thick float64
		of    *thing.Material
	}
	pieces := []piece{
		{bra.sewn(first), silkThick, silk}, {bra.sewn(second), silkThick, silk},
		{bra.ribbon(hooks, .030, .75, nil, 1), silkThick * .6, silk},
		{bra.ribbon(eyes, .030, .75, nil, 5), silkThick * .6, silk},
		{bra.ribbon(long, .011, .5, nil, 2), silkThick * .5, silk},
		{bra.ribbon(short, .011, .4, second, 3), silkThick * .5, silk},
		{bra.ring(-.084, .0052, .262, .0066, .0050, 1.4), 0, steel},
		{bra.ring(.070, .0066, .232, .0066, .0050, -.8), 0, steel},
	}
	for _, one := range [2]*cup{first, second} {
		for _, row := range bra.lace(one) {
			pieces = append(pieces, piece{row, threadFat * .5, lace})
		}
	}
	for _, one := range append(bra.clasp(hooks, 1), bra.clasp(eyes, 3)...) {
		pieces = append(pieces, piece{one, 0, steel})
	}
	made := make([]thing.Thing, 0, len(pieces))
	for _, piece := range pieces {
		one, err := piece.cloth.thick(piece.thick, piece.of)
		if err != nil {
			return nil, err
		}
		made = append(made, one)
	}
	return made, nil
}
