package primates

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The skin of a living face is cut finer where it is looked at, by the cuts in
// human_skin_cuts.go. The body's own points stay as they are, so hair and clothes
// hold to them as before.

// How long an edge of the skin may be, in metres: beside the eyes, over the
// face, and on the rest of the head that shows.
const (
	eyeEdge  = .00042
	faceEdge = .00055
	headEdge = .0016
	// skinRounds is the most times an edge is halved.
	skinRounds = 4
)

// edgeWanted is how long an edge may be at a chart point, or infinity where
// the body's own mesh will do.
func edgeWanted(chart maths.Vec) float64 {
	if chart.Y < 1.462 || chart.Y > 1.665 {
		return math.Inf(1)
	}
	x := math.Abs(chart.X)
	if chart.Z > 0 && math.Hypot(x-eyeHalfSpacing, chart.Y-eyeHeight) < .021 {
		return eyeEdge
	}
	if chart.Z > .012 && chart.Y > 1.470 && chart.Y < 1.640 {
		return faceEdge
	}
	return headEdge
}

// upperFace is whether a chart point is on the part of the face whose shape is
// a function of the chart alone: the brow, the cheeks' tops, and round the
// eyes. There the finer skin is drawn anew, and not guessed between corners. A
// visage's own corners are close enough to guess between everywhere.
func upperFace(chart maths.Vec) bool {
	return chart.Y > 1.540 && chart.Y < 1.640 && chart.Z > .022 &&
		math.Abs(chart.X) < .058
}

// faceAt is where a chart point of the upper face is, in this pose.
func (pose *HumanPose) faceAt() func(chart maths.Vec) maths.Vec {
	human := pose.human
	head, _ := pose.Frame("head")
	turns := human.lidTurnsOf(pose.bones)
	return func(chart maths.Vec) maths.Vec {
		on := eyelidSkin(chart.X, chart.Y)
		rest := human.spec.point(headPosition(on).Add(human.face.moved(on)))
		hold := human.face.holdAt(on)
		if hold.upper != 0 || hold.lower != 0 {
			rest = rest.Add(turns.carry(rest, hold))
		}
		return head.Apply(rest)
	}
}

// livingSurface is the skin of an adult to be seen close, and after it the wet
// film that lies on it, when the adult has one.
func (pose *HumanPose) livingSurface(material *thing.Material) ([]thing.Thing, error) {
	skin, err := pose.fine()
	if err != nil {
		return nil, err
	}
	normals := skin.shaded()
	shape, err := mesh.NewWithRestPoints(skin.points, skin.chart, skin.faces, normals, true)
	if err != nil {
		return nil, err
	}
	if material == nil {
		if material, err = pose.human.livingMaterial(); err != nil {
			return nil, err
		}
	}
	made := []thing.Thing{{Shape: shape, Material: material}}
	if pose.human.spec.weather != nil {
		film, err := skin.oilFilm(normals)
		if err != nil {
			return nil, err
		}
		made = append(made, film...)
	}
	return made, nil
}

// livingMaterial is a living face's skin. The light under it and through it,
// and the relief of its pores, are asked for as any adult's are, and
// surfaceSkin alone leaves them out for a tracer without them.
func (human *Human) livingMaterial() (*thing.Material, error) {
	skin := livingSkin{humanSkin: newHumanSkin(human.spec), lids: human.face.lids}
	if weather := human.face.weather; weather != nil {
		paint, err := newWeatherPaint(weather)
		if err != nil {
			return nil, err
		}
		skin.weather = paint
	}
	coloured, err := human.spec.freckled(skin)
	if err != nil {
		return nil, err
	}
	material := &thing.Material{Name: "adult human skin", Gloss: .35, Index: 1.40,
		Satin: .62, Texture: coloured, Finish: skin, Subsurface: human.diffusion,
		ThinTissue: human.spec.skinTransmission}
	if human.spec.surfaceSkin {
		material.Finish = nil
	}
	return material, nil
}

// livingSkin is the adult's skin with the wet edge of the lids painted in, and
// the weather when there is any.
type livingSkin struct {
	humanSkin
	lids    *lidShape
	weather *weatherPaint
}

// The lid's edge, as linear reflectance: wet pink where it rests on the eye,
// and a little raw where the lashes are. Picked by eye.
var (
	lidWet = maths.RGB(.53, .245, .20)
	lidRaw = maths.RGB(.93, .70, .65)
)

// At evaluates the skin at a point without filtering.
func (skin livingSkin) At(rest maths.Vec) maths.Light { return skin.Within(rest, 0) }

// Within is the skin under a pixel footprint.
func (skin livingSkin) Within(rest maths.Vec, footprint float64) maths.Light {
	colour := skin.humanSkin.Within(rest, footprint)
	if skin.weather != nil {
		colour = skin.weather.over(colour, rest, footprint)
	}
	x := math.Abs(rest.X)
	if rest.Z < 0 || math.Abs(x-eyeHalfSpacing) > lidHalfWidth+.004 ||
		math.Abs(rest.Y-eyeHeight) > .010 {
		return colour
	}
	away, _ := skin.lids.near(x, rest.Y)
	raw := .75 * bell(away/.0011)
	colour = colour.Times(mixLight(maths.RGB(1, 1, 1), lidRaw, raw))
	contour := lidContour(max(-1, min(1, (x-eyeHalfSpacing)/lidHalfWidth)))
	if rest.Y < contour.upper && rest.Y > contour.lower {
		wet := maths.Smooth(.8*lidChartStep, 3*lidChartStep, away)
		colour = mixLight(colour, lidWet, wet)
	}
	return colour
}

// mixLight goes a share of the way from one colour to another.
func mixLight(from, to maths.Light, share float64) maths.Light {
	return from.Scale(1 - share).Add(to.Scale(share))
}
