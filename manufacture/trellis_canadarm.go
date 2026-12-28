package manufacture

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// The Shuttle's arm, bolted to a submarine. recalled, not read: about fifteen
// metres long and 38 cm through, six joints (two at the shoulder, one at the
// elbow, three at the wrist), its booms in white quilted blanket, a camera at
// the elbow, and at the end an open can with three snare wires across it.
const (
	armRadius  = .19
	armJoint   = .26 // a joint's housing, across its axle
	armQuilt   = .46 // from one seam of the blanket to the next
	armSides   = 48
	armCan     = 1.1 // the end effector's length
	armCanWide = .24
	armBig     = 1.5 // this ship's, over the Shuttle's
)

// armLooks is the batches an arm is drawn into.
type armLooks struct{ blanket, housing, dark, lens *meshBatch }

// canadarm is an arm armBig times the size of the Shuttle's: it is built at
// the true size and grown about its shoulder.
func (looks armLooks) canadarm(shoulder, elbow, wrist, way maths.Vec, seed uint64) {
	batches := []*meshBatch{looks.blanket, looks.housing, looks.dark, looks.lens}
	var first [4]int
	for i, batch := range batches {
		first[i] = len(batch.verts)
	}
	near := func(at maths.Vec) maths.Vec { return shoulder.Add(at.Sub(shoulder).Scale(1 / armBig)) }
	looks.trueArm(shoulder, near(elbow), near(wrist), way, seed)
	for i, batch := range batches {
		for k := first[i]; k < len(batch.verts); k++ {
			batch.verts[k] = shoulder.Add(batch.verts[k].Sub(shoulder).Scale(armBig))
		}
	}
}

// trueArm is an arm from a shoulder through an elbow to a wrist, its end
// effector pointing the way given.
func (looks armLooks) trueArm(shoulder, elbow, wrist, way maths.Vec, seed uint64) {
	upper, fore := elbow.Sub(shoulder).Unit(), wrist.Sub(elbow).Unit()
	axle := upper.Cross(fore).Unit() // the elbow and both pitches turn on this
	way = way.Unit()

	// shoulder: a yaw drum standing on the hull, then a pitch drum across it
	stand := shoulder.Sub(upper.Scale(.2))
	looks.housing.addTurned(stand.Sub(maths.YAxis.Scale(.95)), maths.YAxis, [][2]float64{
		{0, .46}, {.12, .46}, {.14, .33}, {.70, .33}, {.74, .30}})
	looks.pitch(stand, axle)

	looks.boom(shoulder, elbow, seed)
	looks.pitch(elbow, axle)
	looks.boom(elbow, wrist, seed+1)

	// the elbow's camera, looking down the forearm
	eye := elbow.Add(upper.Cross(axle).Unit().Scale(-.44))
	looks.housing.addTurned(eye.Sub(fore.Scale(.20)), fore, [][2]float64{
		{0, .02}, {.01, .13}, {.34, .13}, {.36, .15}, {.46, .15}, {.46, .11}, {.40, .10}})
	looks.lens.addTurned(eye.Add(fore.Scale(.20)), fore, [][2]float64{{0, .10}, {.03, .07}, {.04, .01}})
	looks.housing.addTurned(elbow, eye.Sub(elbow).Unit(), [][2]float64{{.2, .06}, {.36, .06}})

	// wrist: pitch, yaw, then roll, one after another along the way
	looks.pitch(wrist, axle)
	yaw := wrist.Add(way.Scale(.50))
	looks.pitch(yaw, way.Cross(axle).Unit())
	roll := yaw.Add(way.Scale(.24))
	looks.housing.addTurned(roll, way, [][2]float64{{0, .20}, {.05, .235}, {.38, .235}, {.42, .21}, {.50, .21}})

	// the end effector: a can, open at the far end, with its snares
	can := roll.Add(way.Scale(.48))
	looks.blanket.addTurned(can, way, [][2]float64{{0, .19}, {.03, armCanWide}, {armCan - .12, armCanWide}})
	looks.housing.addTurned(can.Add(way.Scale(armCan-.12)), way, [][2]float64{
		{0, armCanWide}, {.01, armCanWide + .02}, {.12, armCanWide + .02}, {.12, armCanWide - .03}, {-.55, armCanWide - .04}})
	looks.dark.addTurned(can.Add(way.Scale(armCan-.66)), way, [][2]float64{{0, armCanWide - .04}, {.001, .01}})
	across := way.Cross(axle).Unit()
	rim := can.Add(way.Scale(armCan - .08))
	for i := range 3 {
		s, c := math.Sincos(fullTurn * float64(i) / 3)
		s2, c2 := math.Sincos(fullTurn * (float64(i) + 1.25) / 3)
		from := rim.Add(axle.Scale(c * .20)).Add(across.Scale(s * .20))
		to := rim.Add(axle.Scale(c2 * .20)).Add(across.Scale(s2 * .20))
		looks.dark.addTube(from, to, .007, 8)
	}
	// its own camera and lamp, on the side of the can
	side := can.Add(axle.Scale(.32)).Add(way.Scale(.35))
	looks.housing.addTurned(side, way, [][2]float64{{0, .02}, {.01, .09}, {.42, .09}, {.42, .06}, {.38, .05}})
	looks.lens.addTurned(side.Add(way.Scale(.38)), way, [][2]float64{{0, .055}, {.01, .005}})
	looks.housing.addTube(side.Add(way.Scale(.2)), can.Add(way.Scale(.55)), .04, 12)
}

// pitch is a joint's housing: a drum about its axle with a flange each end.
func (looks armLooks) pitch(at, axle maths.Vec) {
	looks.housing.addTurned(at.Sub(axle.Scale(.36)), axle, [][2]float64{
		{0, .02}, {0, .17}, {.03, .20}, {.06, .20}, {.08, armJoint}, {.30, armJoint}, {.31, armJoint + .02},
		{.41, armJoint + .02}, {.42, armJoint}, {.64, armJoint}, {.66, .20}, {.69, .20}, {.72, .17}, {.72, .02}})
	for i := range 12 {
		s, c := math.Sincos(fullTurn * float64(i) / 12)
		u, v := acrossWays(axle)
		bolt := at.Add(axle.Scale(.31)).Add(u.Scale(.225 * c)).Add(v.Scale(.225 * s))
		looks.dark.addTube(bolt, bolt.Add(axle.Scale(.025)), .014, 8)
	}
}

// boom is a tube in quilted blanket: puffed between its seams, a little
// slack, and bound with a metal ring at each end.
func (looks armLooks) boom(from, to maths.Vec, seed uint64) {
	way, long := to.Sub(from).Unit(), to.Sub(from).Len()
	first, last := .30, long-.30
	quilts := math.Max(1, math.Round((last-first)/armQuilt))
	steps := int(quilts) * 14
	looks.blanket.addLathe(from.Add(way.Scale(first)), way, steps, func(step int, angle float64) (float64, float64) {
		t := float64(step) / float64(steps)
		puff := math.Pow(math.Abs(math.Sin(math.Pi*t*quilts)), .45)
		slack := noise.Gradient(seed, 3*math.Cos(angle), 3*math.Sin(angle), t*long*2.3)
		seam := math.Pow(math.Abs(math.Cos(2*angle)), 24) // four seams run its length
		return t * (last - first), armRadius * (.93 + .085*puff + .030*slack*puff - .025*seam)
	})
	for _, at := range []float64{first - .10, last} {
		looks.housing.addTurned(from.Add(way.Scale(at)), way, [][2]float64{
			{0, .10}, {0, armRadius + .02}, {.10, armRadius + .02}, {.10, .10}})
	}
	// a handrail along it, for whoever has to go out there
	u, _ := acrossWays(way)
	rail := func(at float64, off float64) maths.Vec { return from.Add(way.Scale(at)).Add(u.Scale(off)) }
	for at := first + .5; at+1.1 < last; at += 1.9 {
		looks.dark.addTube(rail(at, armRadius+.09), rail(at+1.1, armRadius+.09), .016, 10)
		looks.dark.addTube(rail(at, .15), rail(at, armRadius+.09), .016, 10)
		looks.dark.addTube(rail(at+1.1, .15), rail(at+1.1, armRadius+.09), .016, 10)
	}
}

// acrossWays is two ways at right angles to a way and to each other, which
// turn right-handed about it.
func acrossWays(way maths.Vec) (maths.Vec, maths.Vec) {
	up := maths.YAxis
	if math.Abs(way.Dot(up)) > .9 {
		up = maths.XAxis
	}
	u := way.Cross(up).Unit()
	return u, way.Cross(u)
}

// addTurned appends a turned skin: how far along the way and how far out, row
// by row, with a hard edge between rows.
func (m *meshBatch) addTurned(from, way maths.Vec, rows [][2]float64) {
	for i := 1; i < len(rows); i++ {
		a, b := rows[i-1], rows[i]
		m.addLathe(from, way, 1, func(step int, _ float64) (float64, float64) {
			if step == 0 {
				return a[0], a[1]
			}
			return b[0], b[1]
		})
	}
}

// addLathe appends a round skin along a way, its place along and out given
// for each step and angle, shaded smooth.
func (m *meshBatch) addLathe(from, way maths.Vec, steps int, where func(step int, angle float64) (along, out float64)) {
	u, v := acrossWays(way)
	at := func(step, k int) maths.Vec {
		angle := fullTurn * float64((k+armSides)%armSides) / armSides
		along, out := where(step, angle)
		s, c := math.Sincos(angle)
		return from.Add(way.Scale(along)).Add(u.Scale(out * c)).Add(v.Scale(out * s))
	}
	first := len(m.verts)
	for step := range steps + 1 {
		for k := range armSides {
			run := at(min(step+1, steps), k).Sub(at(max(step-1, 0), k))
			m.verts = append(m.verts, at(step, k))
			m.norms = append(m.norms, at(step, k+1).Sub(at(step, k-1)).Cross(run).Unit())
		}
	}
	for step := range steps {
		for k := range armSides {
			a, b := first+step*armSides+k, first+step*armSides+(k+1)%armSides
			m.faces = append(m.faces, [3]int{a, b, b + armSides}, [3]int{a, b + armSides, a + armSides})
		}
	}
}
