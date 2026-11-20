package cities

import (
	"fmt"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
	"github.com/janearc/slayer/typography"
)

// The two looks a sign's letters take. Tube neon is thin and pillowed and
// glows all through. A channel letter is a deep dark body with a face
// that glows.
const (
	lookTube    = "tube"
	lookChannel = "channel"
)

// glyphForm is one letter made solid by package typography, as a form
// that package cities can mesh: the letter's faces as triangles.
type glyphForm struct{ solid *mesh.Mesh }

// Mesh is the glyph's faces as triangles, in the order and the winding
// the typography package made them.
func (form glyphForm) Mesh(Detail) (*Mesh, error) {
	count := form.solid.FaceCount()
	triangles := make([]Triangle, count)
	for index := range count {
		one, two, three := form.solid.Corners(index)
		triangles[index] = Triangle{one, two, three}
	}
	return &Mesh{Triangles: triangles}, nil
}

// inkLayer is one solid layer of a letter: how deep it is, how far its
// faces are stepped in, how far behind the front of the letter's depth it
// starts, and what it is made of.
type inkLayer struct {
	depth, bevel, from float64
	material           *thing.Material
}

// layers are the solid layers a letter of an em is made of, in the look
// the job gives it and the colour given: for tube neon one layer that
// glows, for a channel letter its dark body and the face that glows on
// it.
func (job signJob) layers(em float64, neon option) []inkLayer {
	drawing := job.drawing
	if job.look == lookTube {
		depth := em * drawing.fixed("sign-tube-depth")
		return []inkLayer{{depth: depth,
			bevel:    depth * drawing.fixed("sign-tube-bevel"),
			material: job.glow(neon)}}
	}
	body := em * drawing.fixed("sign-channel-depth")
	return []inkLayer{{depth: body, material: job.steel},
		{depth: em * drawing.fixed("sign-channel-face"), from: body,
			material: job.glow(neon)}}
}

// width is how wide a line of words runs, in ems, as the font sets it.
func (job signJob) width(words string) (float64, error) {
	line, err := typography.Layout(job.face, words)
	if err != nil {
		return 0, fmt.Errorf("cities: sign words %q: %w", words, err)
	}
	return line.Width / job.face.Units(), nil
}

// letters are the letters of a text, each a mesh. A bevel typography cannot
// take on a letter, as it cannot at any width on the letter K, whose arms
// meet the stem at a point sharp enough that the corners of the step in
// cross, is taken off that letter alone, and the letter set without one.
func (job signJob) letters(text typography.Text) ([]typography.Letter,
	error) {
	made, err := typography.Make(job.face, text)
	if err == nil || text.Bevel == 0 {
		return made, err
	}
	bevel := text.Bevel
	text.Bevel = 0
	flat, err := typography.Make(job.face, text)
	if err != nil {
		return nil, err
	}
	text.Bevel = bevel
	for index, letter := range flat {
		text.Words = string(letter.Letter)
		if one, err := typography.Make(job.face, text); err == nil &&
			letter.Mesh != nil {
			flat[index].Mesh = one[0].Mesh
		}
	}
	return flat, nil
}

// stand is how far the letters of an em stand out of what they are on:
// the depth of all their layers.
func (job signJob) stand(em float64) float64 {
	layers := job.layers(em, job.neon)
	last := layers[len(layers)-1]
	return last.from + last.depth
}

// ink is a line of words set in letters of an em, with the middle of its
// baseline at a point of the sign's frame, standing on the plane through
// that point. A letter stands out of the plane toward +z; a line set for
// the back of a board is turned half about the vertical through the
// point, and stands out toward -z, to be read from behind the board.
func (job signJob) ink(words string, em float64, middle maths.Vec,
	back bool, neon option) ([]Placed, error) {
	var parts []Placed
	for _, layer := range job.layers(em, neon) {
		made, err := job.solids(words, em, middle, back, layer)
		if err != nil {
			return nil, err
		}
		parts = append(parts, made...)
	}
	return parts, nil
}

// solids is one layer of a line of letters, each placed where the font
// sets it, in the layer's material.
func (job signJob) solids(words string, em float64, middle maths.Vec,
	back bool, layer inkLayer) ([]Placed, error) {
	letters, err := job.letters(typography.Text{Words: words, Size: em,
		Depth: layer.depth, Bevel: layer.bevel,
		Tolerance: job.drawing.fixed("sign-curve-tolerance")})
	if err != nil {
		return nil, fmt.Errorf("cities: sign words %q: %w", words, err)
	}
	side, turn := 1.0, maths.Identity
	if back {
		side, turn = -1, maths.Orientation{X: maths.XAxis.Neg(),
			Y: maths.YAxis, Z: maths.ZAxis.Neg()}
	}
	var parts []Placed
	for _, letter := range letters {
		if letter.Mesh == nil {
			continue
		}
		at := maths.V(middle.X+side*letter.At.X, middle.Y+letter.At.Y,
			middle.Z+side*(layer.from+layer.depth/float64(half)))
		parts = append(parts, Placed{Element: Solid{Name: "sign letter",
			Form: glyphForm{letter.Mesh}, Material: layer.material},
			Place: maths.NewSubspace(at, turn, 0)})
	}
	return parts, nil
}
