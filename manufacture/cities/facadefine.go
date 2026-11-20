package cities

import "github.com/janearc/slayer/maths"

// demoLevel is the detail at which a facade is drawn part by part: the
// window's lights and bars, its sill and head, the shutters' slats, the
// door's panels and step, and a cornice. The hull draws only the wall,
// and the quick level the cut wall with each opening's frame, pane and
// shutters whole.
const demoLevel Detail = "demo"

// Finish is the measures of the small parts a facade is drawn with at the
// demo level, all drawn from the culture's data.
type Finish struct {
	// MuntinWidth is the width of the bars between a window's lights, and
	// LightsAcross and LightsUp how many lights a window has each way.
	MuntinWidth            float64
	LightsAcross, LightsUp int
	// SillDepth is how far a sill and a head stand out of the wall, and
	// SillThickness and HeadHeight how thick each is.
	SillDepth, SillThickness, HeadHeight float64
	// SlatCount is how many slats a shutter has, SlatThickness how far one
	// stands out of its shutter, and StileWidth the width of the bars at a
	// shutter's edges.
	SlatCount                 int
	SlatThickness, StileWidth float64
	// PanelInset is how far a door's raised panels are in from its edges,
	// HandleSize the size of its handle, and StepDepth and StepHeight the
	// size of the step before it.
	PanelInset, HandleSize, StepDepth, StepHeight float64
	// CorniceHeight and CorniceProud are the height of the cornice at the
	// top of the face and how far it stands out of the wall.
	CorniceHeight, CorniceProud float64
	// RoomDepth is how deep a room behind a window is, RoomSlab the
	// thickness of its floor, ceiling and walls, and BackWall the wall of
	// the house that must be left behind the rooms.
	RoomDepth, RoomSlab, BackWall float64
	// LampSize is the side of a lamp, LampDrop how far it hangs below the
	// ceiling, and CurtainThickness how thick a curtain is.
	LampSize, LampDrop, CurtainThickness float64
	// LampWatts is the power of the light in a lamp.
	LampWatts float64
}

// finish draws the measures of a facade's small parts from the culture.
func (drawing *drawer) finish() Finish {
	return Finish{MuntinWidth: drawing.fixed("muntin-width"),
		LightsAcross:  int(drawing.fixed("lights-across")),
		LightsUp:      int(drawing.fixed("lights-up")),
		SillDepth:     drawing.fixed("sill-depth"),
		SillThickness: drawing.fixed("sill-thickness"),
		HeadHeight:    drawing.fixed("head-height"),
		SlatCount:     int(drawing.fixed("slat-count")),
		SlatThickness: drawing.fixed("slat-thickness"),
		StileWidth:    drawing.fixed("stile-width"),
		PanelInset:    drawing.fixed("panel-inset"),
		HandleSize:    drawing.fixed("handle-size"),
		StepDepth:     drawing.fixed("step-depth"),
		StepHeight:    drawing.fixed("step-height"),
		CorniceHeight: drawing.fixed("cornice-height"),
		CorniceProud:  drawing.fixed("cornice-proud")}.rooms(drawing)
}

// rooms is the finish with the measures of the rooms behind the windows
// drawn from the culture.
func (fine Finish) rooms(drawing *drawer) Finish {
	fine.RoomDepth = drawing.fixed("room-depth")
	fine.RoomSlab = drawing.fixed("room-slab")
	fine.BackWall = drawing.fixed("back-wall")
	fine.LampSize = drawing.fixed("lamp-size")
	fine.LampDrop = drawing.fixed("lamp-drop")
	fine.LampWatts = drawing.fixed("lamp-watts")
	fine.CurtainThickness = drawing.fixed("curtain-thickness")
	return fine
}

// slab is the face at the hull: the wall in one box, with nothing cut.
func (facade Facade) slab() []Placed {
	return []Placed{put("wall", Box{facade.Width, facade.Height,
		facade.Recess}, facade.Wall, maths.V(0, 0, -facade.Recess))}
}

// lights are a recessed window's panes at the demo level: the lights of
// its sash, in a grid, with a muntin bar between each pair, the bars as
// deep as half the cut and the lights on the back of it.
func (facade Facade) lights(opening Opening) []Placed {
	bar, fine := facade.FrameWidth, facade.Finish
	across, up := max(fine.LightsAcross, 1), max(fine.LightsUp, 1)
	width := opening.Width - 2*bar
	height := opening.Height - 2*bar
	cell := (width - float64(across-1)*fine.MuntinWidth) / float64(across)
	row := (height - float64(up-1)*fine.MuntinWidth) / float64(up)
	back := -facade.Recess
	var parts []Placed
	for column := range across {
		left := opening.Left + bar + float64(column)*(cell+fine.MuntinWidth)
		for level := range up {
			foot := opening.Sill + bar + float64(level)*(row+fine.MuntinWidth)
			parts = append(parts, put("light", Box{cell, row,
				facade.GlassThickness}, opening.Pane, maths.V(left, foot,
				back)))
		}
		if column < across-1 {
			parts = append(parts, put("muntin", Box{fine.MuntinWidth, height,
				facade.Recess / half}, opening.Frame, maths.V(left+cell,
				opening.Sill+bar, back)))
		}
	}
	for level := range up - 1 {
		foot := opening.Sill + bar + row +
			float64(level)*(row+fine.MuntinWidth)
		parts = append(parts, put("muntin", Box{width, fine.MuntinWidth,
			facade.Recess / half}, opening.Frame, maths.V(opening.Left+bar,
			foot, back)))
	}
	return parts
}

// surround is the sill under a window and the head over it, each a slab a
// little wider than the frame, standing out of the wall. A head is left
// out where it would pass the top of its storey.
func (facade Facade) surround(opening Opening, storey float64) []Placed {
	bar, fine := facade.FrameWidth, facade.Finish
	left, width := opening.Left-bar, opening.Width+2*bar
	var parts []Placed
	if opening.Sill >= fine.SillThickness {
		parts = append(parts, put("sill", Box{width, fine.SillThickness,
			fine.SillDepth}, opening.Frame, maths.V(left,
			opening.Sill-fine.SillThickness, 0)))
	}
	head := opening.Sill + opening.Height
	if head+fine.HeadHeight <= storey {
		parts = append(parts, put("head", Box{width, fine.HeadHeight,
			fine.SillDepth}, opening.Frame, maths.V(left, head, 0)))
	}
	return parts
}

// leaf is a door at the demo level: the leaf on the back of the cut, a
// raised panel above and one below, a handle, and the step before it.
func (facade Facade) leaf(opening Opening) []Placed {
	bar, fine := facade.FrameWidth, facade.Finish
	back := -facade.Recess
	width, height := opening.Width-2*bar, opening.Height-2*bar
	left, foot := opening.Left+bar, opening.Sill+bar
	panel := Box{width - 2*fine.PanelInset, height * doorPanelShare,
		facade.GlassThickness / half}
	return []Placed{
		put("door leaf", Box{width, height, facade.GlassThickness},
			opening.Pane, maths.V(left, foot, back)),
		put("door panel", panel, opening.Pane, maths.V(left+fine.PanelInset,
			foot+fine.PanelInset, back+facade.GlassThickness)),
		put("door panel", panel, opening.Pane, maths.V(left+fine.PanelInset,
			foot+height-fine.PanelInset-panel.Height,
			back+facade.GlassThickness)),
		put("handle", Box{fine.HandleSize, fine.HandleSize * half,
			fine.HandleSize}, opening.Frame, maths.V(left+width-
			fine.PanelInset-fine.HandleSize, foot+height/half,
			back+facade.GlassThickness)),
		put("step", Box{opening.Width, fine.StepHeight, fine.StepDepth},
			opening.Frame, maths.V(opening.Left, 0, 0)),
	}
}

// doorPanelShare is the share of a door's height a raised panel takes.
const doorPanelShare = 0.38

// slatted is one shutter panel at the demo level: a stile down each edge
// and slats between them, evenly down its height.
func (facade Facade) slatted(left, foot, height float64,
	opening Opening) []Placed {
	fine := facade.Finish
	thick := facade.ShutterThickness
	width := opening.ShutterWidth
	parts := []Placed{
		put("stile", Box{fine.StileWidth, height, thick}, opening.Shutter,
			maths.V(left, foot, 0)),
		put("stile", Box{fine.StileWidth, height, thick}, opening.Shutter,
			maths.V(left+width-fine.StileWidth, foot, 0)),
	}
	pitch := height / float64(max(fine.SlatCount, 1))
	for slat := range fine.SlatCount {
		parts = append(parts, put("slat", Box{width - 2*fine.StileWidth,
			pitch / half, fine.SlatThickness}, opening.Shutter,
			maths.V(left+fine.StileWidth, foot+float64(slat)*pitch+pitch/4,
				thick)))
	}
	return parts
}

// cornice is the band at the top of a face, standing out of the wall.
func (facade Facade) cornice() []Placed {
	fine := facade.Finish
	return []Placed{put("cornice", Box{facade.Width + 2*fine.CorniceProud,
		fine.CorniceHeight, fine.CorniceProud}, facade.Wall,
		maths.V(-fine.CorniceProud, facade.Height-fine.CorniceHeight, 0))}
}
