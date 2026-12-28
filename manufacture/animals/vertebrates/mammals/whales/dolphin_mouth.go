package whales

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// How a dolphin's mouth is not a straight line, in hundredths of its length:
// it dips before the corner and turns up into it, which people have always
// taken for a smile. Chosen by eye.
const (
	smileRise = .78 // how far it turns up at the corner
	smileFrom = 4.6 // how far ahead of the corner it begins to
	smileDip  = .26
)

// smile is how far the mouth's line lies above a straight one at x.
func (made *dolphinShape) smile(x float64) float64 {
	ahead := (x - made.corner.X) / made.unit
	return made.unit * (smileRise*orcaStep(smileFrom, 0, ahead)*
		orcaStep(-smileFrom, 0, ahead) - smileDip*orcaSlit(ahead-smileFrom, smileFrom))
}

// What is cut in and about the mouth, in hundredths of its length. Chosen by
// eye.
const (
	jawJuts    = .26 // how far the lower jaw goes on past the upper
	jawFalls   = .24 // how far its lip comes down round its tip
	jawTip     = .9  // over this much of it
	lipInset   = .05 // how far the lower lip lies inside the upper
	lipDeep    = .75 // how far down the lower lip that is so
	lipRaised  = .08 // how far the lower lip goes up behind the upper
	cornerWeb  = .8  // from the corner, that the lips are joined by skin
	creaseLong = 1.5 // behind the corner of the mouth
	creaseFore = .55 // of that, that it begins ahead of the corner
	creaseDrop = .40 // and how far it turns down there
	creaseWide = .12
	creaseDeep = .11
	seamDeep   = .08 // the crease where the beak meets the forehead
	seamWide   = .36
)

// raised is how far the lower lip stands over the line of the mouth, so far
// from its corner: a little, out of sight behind the upper lip, and then down
// round the tip of the jaw.
func (made *dolphinShape) raised(reach float64) float64 {
	unit := made.unit
	tip := (reach - made.mouthLong) / unit
	round := orcaClamp01((tip + jawTip) / (jawTip + jawJuts))
	return unit * (lipRaised - jawFalls*round*round)
}

// lowered is where a point of the shut lower jaw is on a jaw no longer than
// the upper, and how far in from the upper lip it lies.
func (made *dolphinShape) lowered(shut maths.Vec, inside float64) (maths.Vec, float64) {
	unit := made.unit
	share := orcaClamp01((shut.X - made.corner.X) / made.mouthLong)
	shut.X -= jawJuts * unit * share * share
	down := -inside / unit
	return shut, lipInset * unit * orcaStep(0, .08, down) *
		orcaStep(lipDeep, .25, down)
}

// crease is how far a point is in the fold that the corner of the mouth tucks
// into, so wide each side: one in it at the corner, less to its end.
func (made *dolphinShape) crease(p maths.Vec, wide float64) float64 {
	from := made.fromCorner(p)
	behind := -from.X / (creaseLong * made.unit)
	if behind < -creaseFore || behind > 1 {
		return 0
	}
	line := -creaseDrop * made.unit * math.Max(behind, 0) * math.Max(behind, 0)
	return orcaSlit(from.Y-line, wide) * orcaStep(1, .2, behind) *
		orcaStep(-creaseFore, -.3*creaseFore, behind)
}

// seam is how far a point of the head is in the crease between the beak and
// the forehead, which runs round over the beak from one side of the mouth to
// the other.
func (made *dolphinShape) seam(p maths.Vec) float64 {
	above := p.Y - made.corner.Y
	apart := made.body.away(p) - made.beak.away(p)
	return orcaSlit(apart, seamWide*made.unit) *
		orcaStep(-.1*made.unit, .3*made.unit, above)
}

// The tongue, in hundredths of the length but where it says otherwise: a broad
// low one that fills the floor of the mouth. Chosen by eye.
const (
	tongueTip   = 3.6 // from the beak's tip
	tongueRoot  = 3.0 // ahead of the mouth's corner
	tongueWide  = .64 // of the beak's half width
	tongueHigh  = .36 // half its thickness
	tongueLies  = .10 // its middle above the floor of the mouth
	tongueHollo = .12 // how far its middle line lies below its sides
	tongueRows  = 18
	tongueSides = 16
)

// tongue is the tongue on the lower jaw, with the mouth open as it is made.
func (made *dolphinShape) tongue() ([]maths.Vec, [][3]int) {
	form, unit := made.form, made.unit
	from, to := form.Mouth.Tip[0]+tongueTip, form.Mouth.Corner[0]-tongueRoot
	var points []maths.Vec
	for row := range tongueRows {
		share := float64(row) / (tongueRows - 1)
		x := made.along(from + (to-from)*share)
		full := math.Sqrt(math.Max(1-math.Pow(1-share, 6), .0004))
		if row == tongueRows-1 {
			full *= .5
		}
		wide, high := tongueWide*made.beak.at(x).wide*full, tongueHigh*unit*full
		y := made.corner.Y + (x-made.corner.X)*math.Tan(made.mouthRise) +
			made.smile(x) + tongueLies*unit
		for side := range tongueSides {
			angle := 2 * math.Pi * float64(side) / tongueSides
			across, up := math.Cos(angle), math.Sin(angle)
			if up > 0 {
				up -= tongueHollo / tongueHigh * orcaSlit(across, .5) * full
			}
			points = append(points, made.opened(maths.V(x, y+up*high, across*wide)))
		}
	}
	return tubed(points, tongueRows, tongueSides)
}

// tubed joins rings of points into a closed skin, the rings going toward -x
// and each going round from +z over the top.
func tubed(points []maths.Vec, rows, sides int) ([]maths.Vec, [][3]int) {
	var faces [][3]int
	for row := range rows - 1 {
		for side := range sides {
			next := (side + 1) % sides
			a, b := row*sides+side, row*sides+next
			c, d := a+sides, b+sides
			faces = append(faces, [3]int{a, b, c}, [3]int{b, d, c})
		}
	}
	for end, row := range []int{0, rows - 1} {
		middle := maths.Vec{}
		for side := range sides {
			middle = middle.Add(points[row*sides+side].Scale(1 / float64(sides)))
		}
		points = append(points, middle)
		for side := range sides {
			a, b := row*sides+side, row*sides+(side+1)%sides
			if end == 0 {
				a, b = b, a
			}
			faces = append(faces, [3]int{a, b, len(points) - 1})
		}
	}
	return points, faces
}
