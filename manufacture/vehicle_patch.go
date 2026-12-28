package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// patchSink is how far the hidden side of a patch goes into the skin, as a
// share of how proud it stands.
const patchSink = 1.5 // picked: past any chord of the skin under it

// patchPoint is a place on a patch laid flat, across it and aft along it
// from the middle, and which way its edge faces there.
type patchPoint struct{ across, along, faceAcross, faceAlong float64 }

// patchOutline goes once round a patch laid flat, with its corners round.
// A corner that is not round is said twice, once facing each way. The two
// counts are the pieces in a side that runs along, and in one that runs
// across.
func patchOutline(wide, long, round float64, sides [2]int) []patchPoint {
	const corner = 16 // picked: 64 sides to a round lid, shaded smooth
	var line []patchPoint
	for turn := range 4 {
		face := math.Pi / 2 * float64(turn)
		half, run, side := wide/2, long/2, sides[turn%2]
		if turn%2 == 1 {
			half, run = run, half
		}
		// in this side's own frame: half out from the middle, and along it
		put := func(out, by, lean float64) {
			sine, cosine := math.Sincos(face)
			tilt, straight := math.Sincos(face + lean)
			line = append(line, patchPoint{across: out*cosine - by*sine,
				along: out*sine + by*cosine, faceAcross: straight,
				faceAlong: tilt})
		}
		for i := range side + 1 {
			put(half, (run-round)*(2*float64(i)/float64(side)-1), 0)
		}
		for i := 1; i < corner && round > 0; i++ {
			lean := math.Pi / 2 * float64(i) / corner
			sine, cosine := math.Sincos(lean)
			put(half-round*(1-cosine), run-round*(1-sine), lean)
		}
	}
	return line
}

// turned is the spot looking another way, so many degrees round, as a
// part's middle turn is.
func (one skinSpot) turned(degrees float64) skinSpot {
	sine, cosine := math.Sincos(degrees * math.Pi / 180)
	one.along = one.along.Scale(cosine).
		Add(one.out.Cross(one.along).Scale(sine)).Unit()
	return one
}

// belt goes so far round a ring without leaving it, after going so far aft.
func (made skinSheet) belt(middle skinPlace, across, along float64) (
	skinPlace, bool) {
	at, _ := made.skin(middle.station, middle.around)
	station, inside := made.station(at.Z + along)
	if !inside {
		return middle, false
	}
	here := skinPlace{station, middle.around}
	const step = .01 // of a side less than this is not worth a step
	for left := math.Abs(across); left > 0; {
		_, round := made.runs(here)
		if round.Len() == 0 {
			return here, false
		}
		by := min(left/round.Len(), 1)
		if by < step*1e-6 {
			break
		}
		here.around += math.Copysign(by, across)
		left -= by * round.Len()
	}
	return here, true
}

// bends is how many degrees the skin turns in all, going so far each way
// from a place.
func (made skinSheet) bends(middle skinPlace, way maths.Vec,
	far float64) float64 {
	const steps = 12 // picked: enough to feel a shoulder
	turned := 0.0
	for _, toward := range []float64{1, -1} {
		here, going := middle, way.Scale(toward)
		_, was := made.skin(here.station, here.around)
		for range steps {
			var whole bool
			here, going, whole = made.walk(here, going, far/steps, 1)
			if !whole {
				break // the patch itself will say that it goes past the end
			}
			_, out := made.skin(here.station, here.around)
			turned += math.Atan2(was.Cross(out).Len(), was.Dot(out)) *
				180 / math.Pi
			was = out
		}
	}
	return turned
}

// patch is a piece of the skin itself, standing a little proud: size is
// how wide it is round the body, how proud, and how long, and radius
// rounds its corners. It is laid from the middle out, each point straight
// over the skin from there, so it is not skewed where the body changes
// size and has no thin faces to catch the light.
func (made skinSheet) patch(spec vehiclePartSpec, middle skinPlace,
	spot skinSpot) (*shell, error) {
	const steps = 2 // picked: finer moves an edge under a millimetre
	proud := spec.Size[1]
	spot = spot.turned(spec.TurnDeg[1])
	over := spot.along.Cross(spot.out)
	pieces := func(way maths.Vec, size float64) int {
		// picked: a turn no eye finds, in degrees, and the share of how
		// proud it is that a piece may sag between its ends
		const least, turn, sag = 4, 2.5, .2
		bent := made.bends(middle, way, size/2)
		seen := bent / turn
		// a piece of length l that turns by a sags by l a / 8
		clear := math.Sqrt(size * bent * math.Pi / 180 / 8 / (sag * proud))
		return max(least, int(math.Ceil(max(seen, clear))))
	}
	sides := [2]int{pieces(spot.along, spec.Size[2]), pieces(over, spec.Size[0])}
	rings := max(3, sides[0]/2, sides[1]/2)
	line := patchOutline(spec.Size[0], spec.Size[2],
		min(spec.Radius, spec.Size[0]/2, spec.Size[2]/2), sides)
	// the outside, ring by ring
	top := make([][]maths.Vec, rings+1)
	// beneath it, and which way each faces
	hid := make([][]maths.Vec, rings+1)
	face := make([][]maths.Vec, rings+1)
	under := make([][]maths.Vec, rings+1)
	rim := make([]maths.Vec, len(line))
	for i, p := range line {
		here, far := middle, math.Hypot(p.across, p.along)
		way := over.Scale(p.across / far).Add(spot.along.Scale(p.along / far))
		for ring := range rings + 1 {
			if ring > 0 {
				var whole bool
				if spec.On.Band {
					share := float64(ring) / float64(rings)
					here, whole = made.belt(middle, p.across*share, p.along*share)
				} else {
					here, way, whole = made.walk(here, way,
						far/float64(rings), steps)
				}
				if !whole {
					return nil, fmt.Errorf("the patch at z %g goes past the "+
						"end of the body", spot.at.Z)
				}
			}
			at, out := made.drawn(here)
			top[ring] = append(top[ring], at.Add(out.Scale(proud)))
			hid[ring] = append(hid[ring], at.Sub(out.Scale(patchSink*proud)))
			face[ring] = append(face[ring], out)
			under[ring] = append(under[ring], out.Scale(-1))
		}
		out := face[rings][i]
		if spec.On.Band {
			_, round := made.runs(here)
			round = round.Unit()
			rim[i] = round.Scale(p.faceAcross).
				Add(out.Cross(round).Scale(p.faceAlong)).Unit()
			continue
		}
		rim[i] = way.Scale((p.across*p.faceAcross + p.along*p.faceAlong) / far).
			Add(out.Cross(way).Scale(
				(p.across*p.faceAlong - p.along*p.faceAcross) / far)).Unit()
	}
	var out shell
	for i := range line {
		j := (i + 1) % len(line)
		for a := range rings {
			b := a + 1
			out.quad([4]maths.Vec{top[a][i], top[b][i], top[b][j], top[a][j]},
				[4]maths.Vec{face[a][i], face[b][i], face[b][j], face[a][j]})
			out.quad([4]maths.Vec{hid[a][i], hid[a][j], hid[b][j], hid[b][i]},
				[4]maths.Vec{under[a][i], under[a][j], under[b][j], under[b][i]})
		}
		out.quad([4]maths.Vec{top[rings][i], hid[rings][i], hid[rings][j],
			top[rings][j]}, [4]maths.Vec{rim[i], rim[i], rim[j], rim[j]})
	}
	return &out, nil
}

// placePatch puts a patch in the vehicle's frame, on its own side.
func (item *vehiclePart) placePatch(made shell, frame maths.Subspace,
	hand float64) {
	place := func(p maths.Vec) maths.Vec {
		p = frame.Out(p)
		p.X *= hand
		return p
	}
	var placed shell
	origin := place(maths.Vec{})
	item.patchBounds = maths.NewBox(place(made.skin[0][0]),
		place(made.skin[0][0]))
	for i, one := range made.skin {
		var to face
		var normals [3]maths.Vec
		for c := range one {
			to[c] = place(one[c])
			if made.normals[i][c] != (maths.Vec{}) {
				normals[c] = place(made.normals[i][c]).Sub(origin).Unit()
			}
			item.patchBounds = enclosing(item.patchBounds,
				maths.NewBox(to[c], to[c]))
		}
		placed.skin = append(placed.skin, to)
		placed.normals = append(placed.normals, normals)
	}
	item.patch = placed.form()
	item.frame = maths.Local()
}
