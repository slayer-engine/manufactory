package bovids

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// curve is a point a share of the way along a line of four points, each
// passed through.
func curve(line []maths.Vec, share float64) maths.Vec {
	scaled := math.Min(share, 1-1e-9) * float64(len(line)-1)
	at := int(scaled)
	t := scaled - float64(at)
	point := func(i int) maths.Vec {
		switch {
		case i < 0:
			return line[0].Scale(2).Sub(line[1])
		case i >= len(line):
			return line[i-1].Scale(2).Sub(line[i-2])
		}
		return line[i]
	}
	a, b, c, d := point(at-1), point(at), point(at+1), point(at+2)
	mix := geometry.CatmullRom
	return maths.V(mix(a.X, b.X, c.X, d.X, t), mix(a.Y, b.Y, c.Y, d.Y, t),
		mix(a.Z, b.Z, c.Z, d.Z, t))
}

// carried is a row's line in its posed place, on the side given.
func carried(row []place, moved motion, right bool) []maths.Vec {
	line := make([]maths.Vec, len(row))
	for i, at := range row {
		line[i] = vec(at)
		if !right {
			line[i] = across(line[i])
		}
		line[i] = moved.frame.Apply(line[i])
	}
	return line
}

// sheet is corners and faces being gathered into one mesh.
type sheet struct {
	corners []maths.Vec
	faces   [][3]int
}

// closed is the sheet as a mesh, turned right side out.
func (gathered *sheet) closed(smooth bool) (*mesh.Mesh, error) {
	if geometry.SignedVolume6(gathered.corners, gathered.faces) < 0 {
		geometry.ReverseFaces(gathered.faces)
	}
	return mesh.New(gathered.corners, gathered.faces,
		geometry.AreaNormals(gathered.corners, gathered.faces), smooth)
}

// tube adds a closed tube through rings of the same count of corners.
func (gathered *sheet) tube(rings [][]maths.Vec) {
	first, around := len(gathered.corners), len(rings[0])
	for _, ring := range rings {
		gathered.corners = append(gathered.corners, ring...)
	}
	for row := 0; row+1 < len(rings); row++ {
		for i := range around {
			a, b := first+row*around+i, first+row*around+(i+1)%around
			gathered.faces = append(gathered.faces, [3]int{a, b, a + around},
				[3]int{b, b + around, a + around})
		}
	}
	last := first + (len(rings)-1)*around
	for i := 1; i+1 < around; i++ {
		gathered.faces = append(gathered.faces, [3]int{first, first + i + 1, first + i},
			[3]int{last, last + i, last + i + 1})
	}
}

// horn is one horn: near round, ringed at its foot, drawn to a point.
func horn(line []maths.Vec, length, radius float64) (*mesh.Mesh, error) {
	const rows, around = 60, 28
	whole := 0.
	for i := range 100 {
		whole += curve(line, float64(i+1)/100).Sub(curve(line, float64(i)/100)).Len()
	}
	scale := length / whole
	rings := make([][]maths.Vec, rows+1)
	for row := range rings {
		share := float64(row) / rows
		at := line[0].Add(curve(line, share).Sub(line[0]).Scale(scale))
		way := curve(line, math.Min(1, share+.01)).Sub(curve(line, math.Max(0, share-.01))).Unit()
		side := way.Cross(maths.V(1, 0, 0)).Unit()
		ahead := side.Cross(way)
		wide := radius*math.Pow(1-share, .8) + .0008
		wide *= 1 + .035*math.Exp(-share*5)*math.Sin(share*95)
		ring := make([]maths.Vec, around)
		for i := range ring {
			angle := 2 * math.Pi * float64(i) / around
			keel := 1 + .13*math.Max(0, math.Cos(angle))*(1-share)
			ring[i] = at.Add(ahead.Scale(wide * keel * math.Cos(angle))).
				Add(side.Scale(wide * .9 * math.Sin(angle)))
		}
		rings[row] = ring
	}
	made := &sheet{}
	made.tube(rings)
	return made.closed(true)
}

// earCoat colours an ear: dark at the tip, pale within, and the pale
// crossed by two dark bars, as the animal's are.
type earCoat struct {
	line                 []maths.Vec
	facing               maths.Vec
	outside, inside, tip maths.Light
	inner                bool
}

// At is the ear's colour, by how far along the ear p is.
func (worn earCoat) At(p maths.Vec) maths.Light {
	line := worn.line[len(worn.line)-1].Sub(worn.line[0])
	share := p.Sub(worn.line[0]).Dot(line) / line.Dot(line)
	out := worn.outside
	if worn.inner {
		out = worn.inside
		for _, bar := range []float64{.44, .70} {
			dark := math.Exp(-math.Pow((share-bar)/.055, 2))
			out = out.Scale(1 - .85*dark).Add(worn.tip.Scale(.85 * dark))
		}
	}
	end := ease((share - .84) / .10)
	out = out.Scale(1 - end).Add(worn.tip.Scale(end))
	return out.Scale(1 + .25*noise.Fractal(7, p.X*260, p.Y*260, p.Z*260, 2))
}

// ear is one ear, a cupped leaf with an outside and an inside.
func ear(row earRow, line []maths.Vec, facing maths.Vec) ([]thing.Thing, error) {
	const rows, around = 44, 18
	leaf := func(lift float64) [][]maths.Vec {
		sheet := make([][]maths.Vec, rows+1)
		for i := range sheet {
			share := float64(i) / rows
			at := curve(line, share)
			way := curve(line, math.Min(1, share+.01)).Sub(curve(line, math.Max(0, share-.01))).Unit()
			side := way.Cross(facing).Unit()
			front := side.Cross(way).Unit()
			// narrow at the root, widest near the middle, a blunt point
			wide := row.Width * math.Sqrt(math.Max(.0016, 1-math.Pow(share, 2.6))) *
				(.42 + .58*ease(share/.42))
			curl := row.Cup * (1.25 - .7*share)
			line := make([]maths.Vec, around+1)
			for j := range line {
				over := 2*float64(j)/around - 1
				line[j] = at.Add(side.Scale(wide * over)).
					Add(front.Scale(curl*over*over + lift*(1-over*over*.9)))
			}
			sheet[i] = line
		}
		return sheet
	}
	outer, inner := leaf(0), leaf(.0035)
	skin := func(front, back [][]maths.Vec) (*mesh.Mesh, error) {
		rings := make([][]maths.Vec, len(front))
		for i := range front {
			ring := append([]maths.Vec{}, front[i]...)
			for j := len(back[i]) - 1; j >= 0; j-- {
				ring = append(ring, back[i][j].Sub(facing.Scale(.0004)))
			}
			rings[i] = ring
		}
		made := &sheet{}
		made.tube(rings)
		return made.closed(true)
	}
	middle := leaf(.0017)
	parts := []thing.Thing{}
	for _, one := range []struct {
		name        string
		front, back [][]maths.Vec
		inner       bool
	}{{"ear outside", middle, outer, false}, {"ear inside", inner, middle, true}} {
		made, err := skin(one.front, one.back)
		if err != nil {
			return nil, err
		}
		parts = append(parts, thing.Thing{Shape: made, Material: &thing.Material{
			Name: one.name, Colour: light(row.Outside),
			Texture: earCoat{line: line, facing: facing, outside: light(row.Outside),
				inside: light(row.Inside), tip: light(row.Tip), inner: one.inner}}})
	}
	return parts, nil
}

// hair is one row of hair: strands rooted on the skin, each a thin
// three-sided tube that bends as it falls.
func (flesh *body) hair(row hairRow, moved motion, seed uint64) (*mesh.Mesh, error) {
	const bends = 5
	from, to := vec(row.From), vec(row.To)
	made := &sheet{}
	for strand := range row.Count {
		draw := func(which int64) float64 {
			return noise.Hash2(seed, int64(strand), which)
		}
		along := draw(1)
		rest := from.Add(to.Sub(from).Scale(along))
		rest.Z += row.Wide * (draw(2) + draw(3) - 1)
		toward := vec(row.Toward).Add(maths.V(.34*(draw(4)-.5), .34*(draw(5)-.5),
			.42*(draw(6)-.5)+rest.Z*9)).Unit()
		way := moved.frame.Direction(toward)
		root, ok := flesh.surface(moved.frame.Apply(rest), way)
		if !ok {
			continue
		}
		ends := math.Min(1, .45+5*math.Min(along, 1-along))
		long := row.Long * (.62 + .5*draw(7)) * ends
		thick := .00075 * (.7 + .6*draw(8))
		side := way.Cross(maths.V(.31, .2, .93)).Unit()
		front := side.Cross(way)
		rings := make([][]maths.Vec, bends+1)
		for i := range rings {
			share := float64(i) / bends
			at := root.Add(way.Scale(long*share - .004))
			at.Y -= long * row.Droop * share * share
			wide := thick*(1-share) + .00012
			ring := make([]maths.Vec, 3)
			for corner := range ring {
				angle := 2 * math.Pi * float64(corner) / 3
				ring[corner] = at.Add(side.Scale(wide * math.Cos(angle))).
					Add(front.Scale(wide * math.Sin(angle)))
			}
			rings[i] = ring
		}
		made.tube(rings)
	}
	return made.closed(true)
}

// surface is where a line through p along way leaves the flesh: ahead of
// p where p is in it, and behind where it is not. It is false where the
// line has no skin within reach.
func (flesh *body) surface(p, way maths.Vec) (maths.Vec, bool) {
	const reach, steps = .11, 44
	last, back := p, 0
	for flesh.field(last) > 0 {
		if back++; back > steps {
			return maths.Vec{}, false
		}
		last = p.Sub(way.Scale(reach * float64(back) / steps))
	}
	start := last
	for i := 1; i <= steps; i++ {
		next := start.Add(way.Scale(reach * float64(i) / steps))
		if flesh.field(next) > 0 {
			for range 12 {
				middle := last.Add(next).Scale(.5)
				if flesh.field(middle) > 0 {
					next = middle
				} else {
					last = middle
				}
			}
			return last, true
		}
		last = next
	}
	return maths.Vec{}, false
}

// eye is one eye: a dark ball in its socket.
func eye(row eyeRow, moved motion, right bool) thing.Thing {
	at := vec(row.At)
	if !right {
		at = across(at)
	}
	return thing.Thing{Shape: shape.Sphere{Radius: row.Radius},
		Material: &thing.Material{Name: "eye", Colour: light(row.Colour), Gloss: .6},
		Motion:   thing.Still(maths.NewSubspace(moved.frame.Apply(at), maths.Identity, 1))}
}
