package swimming

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// How the beat follows speed. A tail's stroke is the same at every speed and
// its beats rise with it: Fish 1993, for bottlenose dolphins, a fifth of the
// body's length from top to bottom. Three quarters of odontocete swims lie
// between Strouhal 0.20 and 0.30: Rohr and Fish 2004.
const (
	Strouhal    = .26 // beats times stroke over speed; chosen in that range
	Stroke      = .20 // top to bottom of the flukes' stroke, of its length
	idleBeat    = .25 // beats a second with no speed at all; chosen
	lazyBeat    = .35 // how quick a beat is with no work in it, of a full one
	smoothWay   = .05 // seconds its line is smoothed over; chosen
	smoothLean  = .22 // seconds its lean is; chosen
	leanMost    = 70  // degrees it leans into the hardest turn; chosen
	leanAt      = 5.  // metres a second squared of turning that leans it well
	lookRate    = .55 // how often it looks about, in radians a second; chosen
	lookSwims   = .3  // how much of a look is left when it swims; chosen
	headingLean = .15 // metres a second its first heading counts for; chosen
)

// row is a course at one moment.
type row struct {
	place          maths.Vec // where its middle is
	going          maths.Vec // how fast through the scene
	heading, pitch float64   // which way it goes through the water
	speed          float64   // how fast through the water
	roll           float64   // how far it leans to its left
	beats          float64   // how many times the tail has beaten
	rate           float64   // beats a second
	work           float64   // how hard the tail works
	air            float64   // how far it is out of the water
}

// table is a course kept as rows.
type table struct{ rows []row }

// newTable works the rows out: the way first, then what hangs on its speed.
func newTable(made *course) table {
	kept := table{rows: make([]row, way.Rows(made.spec.Ends()))}
	for i := range kept.rows {
		kept.rows[i].place = made.way(way.Second(i))
	}
	kept.goings()
	kept.headings(made)
	kept.leans(made)
	kept.beating(made)
	return kept
}

// goings works out how fast it goes through the scene.
func (kept table) goings() {
	last := len(kept.rows) - 1
	for i := range kept.rows {
		before, after := max(i-1, 0), min(i+1, last)
		kept.rows[i].going = kept.rows[after].place.Sub(kept.rows[before].place).
			Scale(1 / (float64(after-before) * way.TableStep))
	}
}

// headings works out which way it goes through the water, and how fast,
// from its smoothed line. A body that hardly moves keeps its first heading.
func (kept table) headings(made *course) {
	water := vec(made.spec.Water)
	past := make([][3]float64, len(kept.rows))
	for i, one := range kept.rows {
		v := one.going.Sub(water)
		past[i] = [3]float64{v.X, v.Y, v.Z}
	}
	past = smoothed(past, smoothWay)
	bias := kept.first(made, water)
	turned := math.Atan2(-bias.Z, bias.X)
	for i, v := range past {
		x, z := v[0]+bias.X, v[2]+bias.Z
		turned = way.NearTurn(math.Atan2(-z, x), turned)
		kept.rows[i].heading = turned
		kept.rows[i].pitch = math.Atan2(v[1], math.Hypot(x, z))
		kept.rows[i].speed = maths.V(v[0], v[1], v[2]).Len()
	}
}

// first is a small push the way it first heads, so that a body at rest in
// the water still has a way to face.
func (kept table) first(made *course, water maths.Vec) maths.Vec {
	way := maths.XAxis
	if from := made.spec.From; from != nil {
		angle := from.Heading * maths.Degree
		way = maths.V(math.Cos(angle), 0, -math.Sin(angle))
	}
	for _, one := range kept.rows {
		past := one.going.Sub(water)
		past.Y = 0
		if past.Len() > slowestWater {
			way = past.Unit()
			break
		}
	}
	return way.Scale(headingLean)
}

// leans works out how far it rolls: into its turns, as its leg says, as its
// rolls say, and now and then to look about.
func (kept table) leans(made *course) {
	leans := make([][3]float64, len(kept.rows))
	last := len(kept.rows) - 1
	for i := range kept.rows {
		before, after := max(i-1, 0), min(i+1, last)
		turning := (kept.rows[after].heading - kept.rows[before].heading) /
			(float64(after-before) * way.TableStep)
		pull := turning * kept.rows[i].speed
		leans[i][0] = leanMost * maths.Degree * math.Tanh(pull/leanAt)
	}
	leans = smoothed(leans, smoothLean)
	temper, seed := made.spec.Temper, made.spec.Seed
	for i := range kept.rows {
		at := way.Second(i)
		asked := made.legs.leaning(at)
		roll := leans[i][0] + (asked.asked-leans[i][0])*asked.counts
		look := way.Drift(seed, driftLook, lookRate, at)
		much := lookSwims + (1-lookSwims)*made.riding(at)
		roll += temper.Looks * maths.Degree * look * math.Abs(look) * much *
			(1 - made.inAir(at))
		kept.rows[i].roll = roll + made.rolled(at)
	}
}

// Beats is how many times a second a body so long beats, swimming steadily
// at a speed.
func Beats(speed, length float64) float64 {
	return math.Hypot(idleBeat, Strouhal*speed/(Stroke*length))
}

// beating works out the tail: how hard it works, and the sum of its beats,
// which runs on without a jump however its speed changes.
func (kept table) beating(made *course) {
	beat := 1.
	if made.spec.Temper.Beat != nil {
		beat = *made.spec.Temper.Beat
	}
	sum := way.Chance(made.spec.Seed, driftStart, 0)
	for i := range kept.rows {
		at := way.Second(i)
		one := &kept.rows[i]
		one.work, one.air = made.work(at), made.inAir(at)
		quick := lazyBeat + (1-lazyBeat)*math.Min(one.work, 1)
		one.rate = beat * quick * Beats(one.speed, made.body.Length)
		sum += one.rate * way.TableStep
		one.beats = sum
	}
}

// smoothed is three numbers a row, each averaged with its neighbours under a
// bell so many seconds wide.
func smoothed(values [][3]float64, wide float64) [][3]float64 {
	const reach = 3 // bells' widths each side that count
	far := int(math.Ceil(reach * wide / way.TableStep))
	bell := make([]float64, far+1)
	for i := range bell {
		u := float64(i) * way.TableStep / wide
		bell[i] = math.Exp(-u * u / 2)
	}
	made := make([][3]float64, len(values))
	for i := range values {
		var sum [3]float64
		total := 0.
		for j := -far; j <= far; j++ {
			near := values[min(max(i+j, 0), len(values)-1)]
			weight := bell[max(j, -j)]
			total += weight
			for axis := range sum {
				sum[axis] += weight * near[axis]
			}
		}
		for axis := range sum {
			made[i][axis] = sum[axis] / total
		}
	}
	return made
}

// at is the course at any moment: between two rows by how near it is to
// each, and past either end straight on at the speed it had.
func (kept table) at(moment float64) row {
	place := (moment + way.LeadIn) / way.TableStep
	last := float64(len(kept.rows) - 1)
	held := math.Min(math.Max(place, 0), last)
	i := min(int(held), len(kept.rows)-2)
	a, b, t := kept.rows[i], kept.rows[i+1], held-float64(i)
	mix := func(from, to float64) float64 { return from + (to-from)*t }
	made := row{place: a.place.Scale(1 - t).Add(b.place.Scale(t)),
		going:   a.going.Scale(1 - t).Add(b.going.Scale(t)),
		heading: mix(a.heading, b.heading), pitch: mix(a.pitch, b.pitch),
		speed: mix(a.speed, b.speed), roll: mix(a.roll, b.roll),
		beats: mix(a.beats, b.beats), rate: mix(a.rate, b.rate),
		work: mix(a.work, b.work), air: mix(a.air, b.air)}
	past := (place - held) * way.TableStep
	made.place = made.place.Add(made.going.Scale(past))
	made.beats += made.rate * past
	return made
}

// toward is the way it goes through the water, one long.
func (one row) toward() maths.Vec {
	level := math.Cos(one.pitch)
	return maths.V(level*math.Cos(one.heading), math.Sin(one.pitch),
		-level*math.Sin(one.heading))
}

// facing is how the body stands: headed, pitched, and leant to its left.
func (one row) facing() maths.Orientation {
	return maths.Rotation(maths.YAxis, one.heading).
		Then(maths.Rotation(maths.ZAxis, one.pitch)).
		Then(maths.Rotation(maths.XAxis, -one.roll))
}
