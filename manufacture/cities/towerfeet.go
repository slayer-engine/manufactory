package cities

import "github.com/janearc/slayer/maths"

// FootFace is a wall of a tower's lowest segment that stands on the ground
// and stands up straight: a place for a row of shops. Mid is the middle of
// its foot, Out the horizontal unit vector away from the tower there, Along
// the horizontal unit vector along it to the right of a viewer looking at
// it from outside, and Length how long it is. Clear is the stretches of it,
// as distances from its middle along it, that no other part of the plan
// covers; none given means all of it. All of it is in the tower's frame, in
// metres.
type FootFace struct {
	Mid, Out, Along maths.Vec
	Length          float64
	Clear           [][2]float64
}

// FootFaces are the walls of a tower that front open ground, for shops. A
// shaft that stands on a base has none: the base is the ground storey of
// the tower there, and its foot is not the ground. The tower is not drawn
// to say them, and nothing of it changes.
func (tower *Tower) FootFaces() ([]FootFace, error) {
	drawing, err := newDrawer(signCulture, 0)
	if err != nil {
		return nil, err
	}
	var faces []FootFace
	for _, shaft := range tower.Shafts {
		if tower.baseHeight() > 0 {
			break
		}
		bottom, top, err := shaft.layer(0)
		if err != nil {
			return nil, err
		}
		height := float64(shaft.Segments[0].Storeys) * tower.storeyHeight()
		for _, frame := range frames(bottom, top, 0, height) {
			if !drawing.upright(frame) {
				continue
			}
			out := level(frame.out)
			faces = append(faces, FootFace{Mid: frame.origin, Out: out,
				Along: wallEdge{out: out}.along(), Length: frame.length,
				Clear: frame.spans})
		}
	}
	return faces, drawing.trouble
}
