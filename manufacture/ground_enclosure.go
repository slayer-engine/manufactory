package manufacture

import "github.com/slayer-engine/scrith/maths"

// enclosure keeps one physical envelope across all surface details.
func (row groundObservatory) enclosure(assembly *instrumentAssembly) {
	if row.keck {
		row.keckEnclosure(assembly)
		return
	}
	if row.survey != nil {
		row.survey.facility(assembly, row)
		return
	}
	if row.cylindrical {
		row.subaruEnclosure(assembly)
		return
	}
	radius := row.diameter * spaceHalf
	wall := radius * groundValue("wall-share")
	gap := radius * groundValue("enclosure-joint-gap")
	opening := groundValue("opening-deg") * maths.Degree
	base := row.height - radius
	// The drum runs into the dome: a seat, and no two caps coincide.
	drum := enclosureDrum(radius, wall, base+gap)
	assembly.add(drum, maths.Local(), body)
	assembly.floor(radius, wall)
	defer assembly.turnSince(len(assembly.object.parts))
	at := maths.NewSubspace(maths.V(spaceZero, base, spaceZero),
		maths.Identity, spaceOne)
	dome := domeShell{radius: radius, thick: wall, opening: opening}
	assembly.add(dome, at, body)
}

// floor lays the observing floor on the ground inside a drum, ending
// halfway into its wall. The mount stands on it, and a slit no longer
// shows through to what is behind the building.
func (assembly *instrumentAssembly) floor(outer, wall float64) {
	assembly.add(groundDrum(outer-wall*spaceHalf, spaceZero,
		groundValue("floor-metres")), maths.Local(), body)
}

// groundDrum is a closed wall with open space through its centre.
func groundDrum(outer, inner, height float64) form {
	return turnedProfile{points: [][coordinatePair]float64{
		{outer, spaceZero}, {outer, height},
		{inner, height}, {inner, spaceZero}}}
}

// enclosureDrum puts a recessed bearing race under the rotating cap
// and a drip course above the plinth. Both reveals are shallow compared
// with the wall. Preserve the clear bore, outside diameter and seat.
func enclosureDrum(radius, wall, height float64) form {
	h := min(height*.04, wall*.5)
	r := radius - wall*.28
	return roundProfile{turnedProfile{points: [][2]float64{
		{radius, 0}, {radius, 2 * h}, {r, 2.3 * h}, {r, 2.6 * h}, {radius, 2.9 * h},
		{radius, height - 3*h}, {r, height - 2.8*h}, {r, height - 1.5*h},
		{radius, height - 1.25*h}, {radius, height}, {radius - wall, height}, {radius - wall, 0},
	}}}
}
