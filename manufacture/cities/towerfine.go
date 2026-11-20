package cities

import (
	"github.com/janearc/slayer/scene/thing"
)

// fineLooks are the materials the demo level of a tower draws its small
// parts in, drawn once for a tower. At the hull and quick levels they are
// not made: the zero value is never read there.
type fineLooks struct {
	// metal is the aluminium of caps, sills and vents, backpan the tray
	// behind a spandrel, slab the concrete edge of a floor, head the
	// precast stone of lintels, frame the metal of a window's frame.
	metal, backpan, slab, head, frame *thing.Material
	// spandrel is the glass of a spandrel panel, which lets the backpan
	// behind it show, and glazing the clear glass of a window.
	spandrel, glazing *thing.Material
}

// fined draws the materials of the demo level from the culture.
func (tower *Tower) fined() fineLooks {
	drawing := tower.drawing
	pick := func(name string) *thing.Material {
		return paint(name, drawing.pick(name, drawing.options(name),
			Place{}))
	}
	glass := *pick("mirror-spandrel-colour")
	glass.Name += " spandrel glass"
	glass.Through = drawing.fixed("cw-spandrel-through")
	return fineLooks{metal: pick("fine-metal-colour"),
		backpan: pick("backpan-colour"), slab: pick("slab-edge-colour"),
		head: pick("precast-colour"), frame: pick("window-frame-colour"),
		spandrel: &glass, glazing: drawing.glazing()}
}

// fineSpan is a span drawn part by part at the demo level, and whether
// the skin has a demo drawing. A skin that has none is drawn as at the
// quick level.
func (job faceJob) fineSpan(low, high, pitch float64,
	columns int) ([]Placed, bool) {
	switch job.skin {
	case SkinCurtain, SkinMirror:
		return job.wallSpan(low, high, pitch, columns), true
	case SkinGranite:
		if job.style != StyleRibbon {
			return job.punchedFine(low, high, pitch, columns), true
		}
	case SkinConcrete:
		return job.concreteFine(low, high, pitch, columns), true
	case SkinGothic:
		return job.gothicFine(low, high, pitch, columns), true
	case SkinCantilever:
		return job.cantileverFine(low, high, pitch, columns), true
	}
	return nil, false
}

// vision is the glass of a window at the demo level: its light, if it is
// alight, and else the clear glass, or on a mirror wall the panel, leaned
// as the quick level leans it.
func (job faceJob) vision(index, column int, start, end, up,
	tall float64) []Placed {
	if lit := job.lit(index, column, start, end-start, up, tall,
		-job.recess); lit != nil {
		return lit
	}
	if job.skin == SkinMirror {
		return []Placed{job.panel(index, column, start, end, up, tall)}
	}
	return []Placed{job.frame.onFace("window", Box{end - start, tall,
		job.pane}, job.looks.fine.glazing, start, up, -job.recess)}
}

// sash is the frame of a window of a wall of stone or concrete: four bars
// round it, one up its middle and a transom across it, standing in the
// window's recess from the glass out by the frame's depth.
func (job faceJob) sash(at, width, up, tall float64) []Placed {
	drawing, look := job.drawing, job.looks.fine.frame
	bar, deep := drawing.fixed("ps-frame-bar"), drawing.fixed("ps-frame-deep")
	across := up + tall*drawing.fixed("ps-transom-share")
	inner := tall - 2*bar
	onFace := func(name string, wide, high, along, rise float64) Placed {
		return job.frame.onFace(name, Box{wide, high, deep}, look, along,
			rise, -job.recess)
	}
	return []Placed{
		onFace("frame", width, bar, at, up),
		onFace("frame", width, bar, at, up+tall-bar),
		onFace("frame", bar, inner, at, up+bar),
		onFace("frame", bar, inner, at+width-bar, up+bar),
		onFace("frame", bar, inner, at+(width-bar)/2, up+bar),
		onFace("frame", width-2*bar, bar, at+bar, across)}
}
