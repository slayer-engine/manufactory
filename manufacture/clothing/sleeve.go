package clothing

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// The sleeve's grid and its stations from cuff to the head's crown.
const (
	sleeveRows = 120
	sleeveCols = 96
)

// station is a sleeve's middle and radius at one share of its length.
type station struct {
	at     float64
	centre maths.Vec
	radius float64
}

// stations are the sleeve's run for one arm, cuff first.
func stations(arm limb, sign float64) []station {
	in := func(p maths.Vec, x, y float64) maths.Vec { return p.Add(maths.V(sign*x, y, 0)) }
	cuff := arm.wrist.Add(arm.elbow.Sub(arm.wrist).Unit().Scale(-.004))
	return []station{
		{0, cuff, .047},
		{.10, arm.wrist.Add(arm.elbow.Sub(arm.wrist).Scale(.18)), .049},
		{.38, arm.elbow.Add(arm.wrist.Sub(arm.elbow).Scale(.18)), .058},
		{.46, arm.elbow, .061},
		{.64, arm.shoulder.Add(arm.elbow.Sub(arm.shoulder).Scale(.55)), .063},
		{.80, arm.shoulder.Add(arm.elbow.Sub(arm.shoulder).Scale(.16)), .067},
		{.89, in(arm.shoulder, -.008, .000), .062},
		{.96, in(arm.shoulder, -.030, .030), .043},
		{1, in(arm.shoulder, -.060, .046), .010},
	}
}

// along is the middle and radius of a sleeve at a share of its length.
func along(run []station, at float64) (maths.Vec, float64) {
	k := 0
	for k < len(run)-2 && at > run[k+1].at {
		k++
	}
	a, b := run[k], run[k+1]
	share := (at - a.at) / (b.at - a.at)
	return a.centre.Add(b.centre.Sub(a.centre).Scale(share)),
		a.radius + (b.radius-a.radius)*share
}

// frameAt is two ways across a sleeve: out to the wearer's left, and ahead.
func frameAt(run []station, at float64) (across, ahead maths.Vec) {
	before, _ := along(run, max(at-.05, 0))
	after, _ := along(run, min(at+.05, 1))
	up := after.Sub(before).Unit()
	across = maths.XAxis.Sub(up.Scale(up.X)).Unit()
	return across, across.Cross(up).Unit()
}

// sleeveCreases is how far a sleeve stands out in the folds at its elbow
// and under the arm. Never inward.
func sleeveCreases(seed uint64, angle, at float64) float64 {
	wander := noise.Fractal(seed+31, 1.6*math.Cos(angle), 1.6*math.Sin(angle), 6*at, 3)
	elbow := ease(.30, .44, at) * ease(.62, .48, at)
	inner := .55 - .45*math.Cos(angle)
	bunch := .5 + .5*math.Sin(2*math.Pi*at*11+2.2*math.Sin(angle)+6*wander)
	return .0075*elbow*inner*bunch*bunch*bunch + .003*max(0, wander+.25)
}

// sleeve lays one arm's sleeve, let out wherever the arm needs it.
func (made *tailor) sleeve(arm limb, sign float64) sheet {
	run := stations(arm, sign)
	var need [sleeveRows][sleeveCols]float64
	for row := range sleeveRows {
		at := float64(row) / (sleeveRows - 1)
		centre, _ := along(run, at)
		across, ahead := frameAt(run, at)
		up := ahead.Cross(across)
		for _, skin := range arm.skin {
			from := skin.Sub(centre)
			if math.Abs(from.Dot(up)) > .014 {
				continue
			}
			x, z := from.Dot(across), from.Dot(ahead)
			angle := math.Atan2(x, z)
			way := int(math.Round(math.Mod(angle/(2*math.Pi)+1, 1) * sleeveCols))
			for turn := way - 4; turn <= way+4; turn++ {
				k := (turn + sleeveCols) % sleeveCols
				need[row][k] = max(need[row][k], math.Hypot(x, z)+made.room())
			}
		}
	}
	return tube(sleeveRows, sleeveCols, false, func(u, v float64) maths.Vec {
		centre, radius := along(run, v)
		across, ahead := frameAt(run, v)
		row := int(math.Round(v * (sleeveRows - 1)))
		k := int(math.Round(u*sleeveCols)) % sleeveCols
		angle := 2 * math.Pi * u
		if v < .9 {
			radius = max(radius, need[row][k]) + sleeveCreases(made.coat.Seed, angle, v)
		}
		sine, cosine := math.Sincos(angle)
		return centre.Add(across.Scale(radius * sine)).Add(ahead.Scale(radius * cosine))
	})
}
