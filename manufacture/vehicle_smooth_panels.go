package manufacture

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// The plates of a smooth part, as shares: the gap round each plate, its
// depth toward the middle of its ring, the depth of the backing seen in
// the gaps, and how far along its end span a hull is closed. They are the
// flat plates' own.
const (
	plateGap     = .007
	plateInner   = .025
	plateBacking = .005
	plateBase    = .038
	plateEnd     = .014
)

// plateStrip is one closed piece of skin: between two places along a
// loft, in stations, and two round it, in sides.
type plateStrip struct {
	from, to     float64
	start, end   float64
	outer, inner float64
	near, far    bool
	walls        bool
}

// span is the pair of rings a place along the sheet falls between.
func (made sheet) span(station float64) int {
	k := 0
	for k+2 < len(made.at) && made.at[k+1] <= station {
		k++
	}
	return k
}

// point is the skin at a place along and round side i, sunk toward the
// middle of its ring by depth, and the skin's normal there.
func (made sheet) point(k, i int, station, around, depth float64) (
	at, normal maths.Vec) {
	along := (station - made.at[k]) / (made.at[k+1] - made.at[k])
	arc := around - float64(i)
	points, normals := made.quad(k, i%len(made.rings[0]))
	low := panelMix(points[0], points[1], arc)
	high := panelMix(points[3], points[2], arc)
	middle := panelMix(made.middles[k], made.middles[k+1], along)
	normal = panelMix(panelMix(normals[0], normals[1], arc),
		panelMix(normals[3], normals[2], arc), along).Unit()
	return panelMix(panelMix(low, high, along), middle, depth), normal
}

// places are a strip's ends along the sheet and every ring between.
func (made sheet) places(from, to float64) []float64 {
	places := []float64{from}
	for _, at := range made.at {
		if at > from && at < to {
			places = append(places, at)
		}
	}
	return append(places, to)
}

// strip adds a strip's faces. Its walls are shaded as the skin above
// them, so that a seam seen edge on does not catch the light in specks.
func (made sheet) strip(out *shell, strip plateStrip) {
	places := made.places(strip.from, strip.to)
	for n := 0; n+1 < len(places); n++ {
		low, high := places[n], places[n+1]
		k := made.span((low + high) / 2)
		for prior := strip.start; prior < strip.end; {
			next := min(strip.end, math.Floor(prior)+1)
			i := int(math.Floor(prior))
			var p, s [8]maths.Vec
			for c, corner := range [4][2]float64{{low, prior}, {low, next},
				{high, next}, {high, prior}} {
				at, round := corner[0], corner[1]
				p[c], s[c] = made.point(k, i, at, round, strip.outer)
				p[c+4], s[c+4] = made.point(k, i, at, round, strip.inner)
			}
			made.faces(out, strip, p, s, prior == strip.start,
				next == strip.end, n == 0, n+2 == len(places))
			prior = next
		}
	}
}

// faces are one cell of a strip: its two sides and whichever walls close
// it there. p is the outer four corners and then the inner four.
func (made sheet) faces(out *shell, strip plateStrip, p, s [8]maths.Vec,
	first, last, near, far bool) {
	add := func(picks [4]int, turn float64) {
		var points, normals [4]maths.Vec
		for c, i := range picks {
			points[c], normals[c] = p[i], s[i].Scale(turn)
		}
		out.quad(points, normals)
	}
	add([4]int{0, 1, 2, 3}, 1)
	add([4]int{5, 4, 7, 6}, -1)
	if strip.near && near {
		add([4]int{1, 0, 4, 5}, 1)
	}
	if strip.far && far {
		add([4]int{3, 2, 6, 7}, 1)
	}
	if strip.walls && first {
		add([4]int{0, 3, 7, 4}, 1)
	}
	if strip.walls && last {
		add([4]int{2, 1, 5, 6}, 1)
	}
}

// backing is the shell seen in the gaps between the plates, open over
// the top where a cutaway opens it.
func (made sheet) backing(panels *vehiclePanels, stations int) bentSkin {
	var out shell
	full := float64(len(made.rings[0]))
	open := func(i int) bool {
		return i >= panels.openStations[0] && i < panels.openStations[1]
	}
	for i := 1; i < stations; i++ {
		piece := plateStrip{from: float64(i - 1), to: float64(i),
			outer: plateBacking, inner: plateBase,
			start: full / 2, end: full,
			near: i == 1, far: i == stations-1, walls: open(i - 1)}
		made.strip(&out, piece)
		if !open(i - 1) {
			piece.start, piece.end, piece.walls = 0, full/2, false
			piece.near = i == 1 || open(i-2)
			piece.far = i == stations-1 || open(i)
			made.strip(&out, piece)
		}
	}
	return out.form()
}

// seam is the ring corner nearest where plate p of around begins, so a
// seam lies along a side of the skin under it.
func (made sheet) seam(p, around int) float64 {
	return math.Round(float64(p*len(made.rings[0])) / float64(around))
}

// plates draws separate closed plates over a backing, following the
// sheet. stations is how many sections the part was authored with.
func (b *showcaseBuild) plates(role slot, made sheet, panels *vehiclePanels,
	stations int) {
	if panels == nil {
		b.add(made.closed(), maths.Local(), role)
		return
	}
	full := float64(len(made.rings[0]))
	gap := plateGap * full / float64(panels.Around)
	for i := 1; i < stations; i++ {
		for band := range panels.Along {
			first := 0
			if i-1 >= panels.openStations[0] && i-1 < panels.openStations[1] {
				first = panels.Around / 2
			}
			for p := first; p < panels.Around; p++ {
				var out shell
				made.strip(&out, plateStrip{
					from:  float64(i-1) + (float64(band)+plateGap)/float64(panels.Along),
					to:    float64(i-1) + (float64(band+1)-plateGap)/float64(panels.Along),
					start: made.seam(p, panels.Around) + gap,
					end:   made.seam(p+1, panels.Around) - gap,
					outer: 0, inner: plateInner, near: true, far: true,
					walls: true})
				b.add(out.form(), maths.Local(), role)
			}
		}
	}
	trim := showcasePanelSeam
	switch role {
	case showcaseAccent:
		trim = showcaseTrimSeam
	case showcaseGlass:
		// The backing is within a pane, and is seen through it: a dark
		// gasket, where paint would show as pale patches in the glass.
		trim = showcaseDark
	}
	b.add(made.backing(panels, stations), maths.Local(), trim)
	b.plateEnds(role, made, float64(stations-1))
}

// plateEnds closes each end of a plated loft, and leaves its middle
// hollow. Each closing band is a sheet of its own, so that it is shaded
// smooth round and its flat caps take no part in that.
func (b *showcaseBuild) plateEnds(role slot, made sheet, last float64) {
	for _, end := range [][2]float64{{0, plateEnd}, {last, last - plateEnd}} {
		var rings [2][]maths.Vec
		for r, station := range end {
			k := made.span(station)
			for i := range made.rings[0] {
				p, _ := made.point(k, i, station, float64(i), 0)
				rings[r] = append(rings[r], p)
			}
		}
		band := newSheet(rings[:], end[:], []bool{false, false})
		b.add(band.closed(), maths.Local(), role)
	}
}

// paneDepth is how thick a pane is, as a share of the way to the middle.
const paneDepth = .03 // picked: 15 mm on a fighter's canopy

// pane is a sheet as a thin shell of glass, hollow, with nothing behind
// it. A solid canopy bends the light like a paperweight, and one with
// plates shows its backing, so that neither can be seen into.
func (made sheet) pane() bentSkin {
	var out shell
	last := len(made.rings) - 1
	in := func(k, i int) maths.Vec {
		p := made.rings[k][i%len(made.rings[k])]
		return p.Add(made.middles[k].Sub(p).Scale(paneDepth))
	}
	for k := range made.quads {
		for i := range len(made.rings[0]) {
			p, n := made.quad(k, i)
			out.quad(p, n)
			out.quad([4]maths.Vec{in(k, i+1), in(k, i), in(k+1, i),
				in(k+1, i+1)}, [4]maths.Vec{n[1].Neg(), n[0].Neg(),
				n[3].Neg(), n[2].Neg()})
		}
	}
	for i := range len(made.rings[0]) {
		next := (i + 1) % len(made.rings[0])
		out.flat(made.rings[0][next], made.rings[0][i], in(0, i), in(0, next))
		out.flat(made.rings[last][i], made.rings[last][next],
			in(last, next), in(last, i))
	}
	return out.form()
}
