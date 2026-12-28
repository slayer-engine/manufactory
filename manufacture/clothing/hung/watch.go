package hung

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// Where a watch goes, as shares of the forearm. Picked.
const (
	watchAt   = .87
	watchUp   = .72 // a place farther up, to find which way the arm goes
	bandThick = .0022
)

// ring is the skin round a wrist: its middle, which way the arm goes there,
// and the skin's places about it.
type ring struct {
	middle, along maths.Vec
	skin          []maths.Vec
}

// wrist finds a cut of the forearm at rest, and where the same skin is now.
func (made *hanger) wrist(side string) (ring, error) {
	bone := made.body.Bones[measure.Side(side, measure.Forearm)]
	way := bone.To.Sub(bone.From)
	long := way.Len()
	cut := func(share float64) (maths.Vec, []maths.Vec) {
		const near, wide = .004, .07
		middle := bone.From.Add(way.Scale(share))
		var sum maths.Vec
		var found []maths.Vec
		for i, at := range made.body.Rest {
			off := at.Sub(middle)
			if math.Abs(off.Dot(way)/long) < near && off.Len() < wide {
				found = append(found, made.body.Posed[i])
				sum = sum.Add(made.body.Posed[i])
			}
		}
		return sum.Scale(1 / float64(max(len(found), 1))), found
	}
	here, skin := cut(watchAt)
	above, _ := cut(watchUp)
	if len(skin) < 6 {
		return ring{}, fmt.Errorf("%w: a watch finds no %s wrist", ErrHung, side)
	}
	return ring{middle: here, along: here.Sub(above).Unit(), skin: skin}, nil
}

// out is how far the skin is from the wrist's middle one way.
func (one ring) out(way maths.Vec) float64 {
	const alike = .93 // of the way asked for, to count
	most := 0.0
	for _, at := range one.skin {
		off := at.Sub(one.middle)
		off = off.Sub(one.along.Scale(off.Dot(one.along)))
		if off.Dot(way) > alike*off.Len() {
			most = max(most, off.Len())
		}
	}
	return most
}

// watch is a strap round the wrist, a case on the back of it, and its hands
// at ten past ten.
func (made *hanger) watch(row *Watch) ([]Part, error) {
	wrist, err := made.wrist(row.Hand)
	if err != nil {
		return nil, err
	}
	sign := 1.0
	if row.Hand == measure.Right {
		sign = -1
	}
	// the back of a hanging hand is outward
	face := maths.V(sign, 0, .25)
	face = face.Sub(wrist.along.Scale(face.Dot(wrist.along))).Unit()
	aside := wrist.along.Cross(face)
	const steps = 60
	var path, out []maths.Vec
	for k := range steps + 1 {
		sine, cosine := math.Sincos(2 * math.Pi * float64(k) / steps)
		way := face.Scale(cosine).Add(aside.Scale(sine))
		path = append(path, wrist.middle.Add(way.Scale(wrist.out(way)+bandThick*.6)))
		out = append(out, way)
	}
	for range 6 { // evened, as leather is
		for k := 1; k < steps; k++ {
			path[k] = path[k].Scale(.5).Add(path[k-1].Add(path[k+1]).Scale(.25))
		}
	}
	all := []Part{{Name: "strap", Stuff: row.Strap, Shape: solid.Ribbon(path, out, row.Band*millimetre, bandThick)}}
	return append(all, cased(row, path[0], face, aside, wrist.along)...), nil
}

// cased is the case, the dial and the hands. Up on the dial is up the arm's
// side, as its wearer reads it.
func cased(row *Watch, foot, face, aside, along maths.Vec) []Part {
	half, deep := row.Wide*millimetre/2, row.Deep*millimetre
	turned := func(low, high, size float64, bevel float64) *solid.Shape {
		const rings = 8
		var path []maths.Vec
		for k := range rings + 1 {
			path = append(path, foot.Add(face.Scale(low+(high-low)*float64(k)/rings)))
		}
		return solid.Sweep(path, aside, func(share float64) solid.Section {
			edge := size - bevel*math.Pow(2*math.Abs(share-.5), 4)
			return solid.Section{Side: edge, Up: edge}
		}, 0)
	}
	dial := deep + .0002
	hand := func(way maths.Vec, long, wide float64) Part {
		from, to := foot.Add(face.Scale(dial+.0005)).Sub(way.Scale(.1*long)), foot.Add(face.Scale(dial+.0005)).Add(way.Scale(long))
		return Part{Name: "hand", Stuff: row.Marks, Shape: solid.Ribbon([]maths.Vec{from, from.Add(to).Scale(.5), to},
			[]maths.Vec{face, face, face}, wide, .0002)}
	}
	clock := func(hours float64) maths.Vec {
		sine, cosine := math.Sincos(2 * math.Pi * hours / 12)
		return along.Scale(-cosine).Add(aside.Scale(sine))
	}
	all := []Part{{Name: "case", Stuff: row.Case, Shape: turned(-.0006, deep, half, .0012)},
		{Name: "dial", Stuff: row.Dial, Shape: turned(deep-.0006, dial, .84*half, 0)},
		hand(clock(10.17), .46*half, .0011), hand(clock(2), .70*half, .0008)}
	for hour := range 12 {
		way := clock(float64(hour))
		from, to := foot.Add(face.Scale(dial+.0001)).Add(way.Scale(.66*half)), foot.Add(face.Scale(dial+.0001)).Add(way.Scale(.78*half))
		all = append(all, Part{Name: "mark", Stuff: row.Marks, Shape: solid.Ribbon([]maths.Vec{from, from.Add(to).Scale(.5), to},
			[]maths.Vec{face, face, face}, .0007, .0002)})
	}
	return all
}
