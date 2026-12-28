package visage

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// eyeSculpt is the usual eye: the globe, the line where the lids' inner edges
// rest on it, and how the skin goes from there out to the bone's rim.
type eyeSculpt struct {
	Globe globe `yaml:"globe"`
	// Margin is the lids' inner edge as seen from ahead, across and up from
	// the globe's middle, round from the outer corner over the top.
	Margin [][2]float64 `yaml:"margin"`
	// Corners are how far ahead of the globe's middle the outer and the
	// inner corner stand.
	Corners [2]float64 `yaml:"corners"`
	// Lid is how thick the lid is at its edge.
	Lid float64 `yaml:"lid"`
	// Shares are how far along the way from the lid's outer edge to the
	// opening each ring lies, from the inside out, at the outer corner, the
	// top, the inner corner and the bottom; Lifts how far ahead of the
	// straight way it stands there.
	Shares [][4]float64 `yaml:"shares"`
	Lifts  [][4]float64 `yaml:"lifts"`
	// Firms are how hard each ring is held there.
	Firms [][4]float64 `yaml:"firms"`
	// Pad is the flesh over the inner corner.
	Pad struct {
		At    float64   `yaml:"at"`
		Wide  float64   `yaml:"wide"`
		Lifts []float64 `yaml:"lifts"`
	} `yaml:"pad"`

	// shut is how near the lids are to closed, from nought to one.
	shut float64
}

// padded is how near a place round the opening is to the middle of the pad
// over the inner corner, from one there to nought away from it.
func (eye eyeSculpt) padded(index int) float64 {
	off := (float64(index) - eye.Pad.At) / eye.Pad.Wide
	return math.Exp(-off * off)
}

// globe is an eyeball: a round one, a little flat from above, with the
// cornea's dome on its front.
type globe struct {
	At     place   `yaml:"at"`
	Radius float64 `yaml:"radius"`
	Bulge  float64 `yaml:"bulge"`
	Flat   float64 `yaml:"flat"`

	// gaze is the way it looks; none is straight ahead.
	gaze maths.Vec
}

// domeStart is the cosine of the angle from ahead where the dome begins.
const domeStart = .77

// radius is how far the globe's surface is from its middle toward a way whose
// cosine to straight ahead is given.
func (ball globe) radius(ahead float64) float64 {
	dome := math.Max(0, (ahead-domeStart)/(1-domeStart))
	return ball.Radius + ball.Bulge*dome*dome
}

// turned is how much further ahead the surface is at a place because the eye
// has turned and taken its dome along.
func (ball globe) turned(at maths.Vec) float64 {
	if ball.gaze == (maths.Vec{}) {
		return 0
	}
	const least = .5 // of the radius: nearer the edge than this it slopes
	way := maths.V(at.X, at.Y/ball.Flat, at.Z)
	far := way.Len()
	more := ball.radius(way.Dot(ball.gaze)/far) - ball.radius(way.Z/far)
	return more * far / math.Max(way.Z, least*ball.Radius)
}

// ahead is how far ahead of the middle the globe's surface is, seen from
// straight ahead at a place across and up; past its edge it falls away along
// a slope, so that a lid can go on past it.
func (ball globe) ahead(across, up, room float64) float64 {
	const steep = .955 // the share of the radius where the slope takes over
	far := math.Hypot(across, up/ball.Flat)
	within := math.Min(far, steep*(ball.Radius+room))
	low, high := 0.0, 1.0
	for range 24 {
		cosine := (low + high) / 2
		if (ball.radius(cosine)+room)*math.Sqrt(1-cosine*cosine) > within {
			low = cosine
		} else {
			high = cosine
		}
	}
	front := (ball.radius(low) + room) * low
	front -= (far - within) * within / front
	return front + ball.turned(maths.V(across, up, front))
}

// roundMax is the greater of two numbers, with the corner between them
// rounded over a width.
func roundMax(first, second, width float64) float64 {
	join := math.Max(0, width-math.Abs(first-second)) / width
	return math.Max(first, second) + width*join*join/4
}

// lidRoom is how far the inner edge rides over the eye.
const lidRoom = .12

// inner is where the lid's inner edge rests at a place round the opening, in
// the globe's own space.
func (eye eyeSculpt) inner(index int) maths.Vec {
	at := eye.Margin[index]
	half := math.Pi * 2 * float64(index) / float64(len(eye.Margin))
	corner := mix(eye.Corners[1], eye.Corners[0], (1+math.Cos(half))/2)
	const joined = 1.2 // how widely the eye's curve is joined to the corner
	return maths.V(at[0], at[1],
		roundMax(eye.Globe.ahead(at[0], at[1], lidRoom), corner, joined))
}

// outer is the lid's outer edge, where the lashes grow: a lid's thickness out
// and a little back from the opening, thinner toward the corners.
func (eye eyeSculpt) outer(index int) maths.Vec {
	sine, cosine := math.Sincos(2 * math.Pi * float64(index) /
		float64(len(eye.Margin)))
	thick := eye.Lid * (.42 + .58*math.Abs(sine))
	// two lids that meet turn their edges to each other
	apart := .56 * (1 - .8*eye.shut)
	return eye.inner(index).Add(maths.V(.30*cosine*cosine*cosine, apart*sine,
		.84).Scale(thick))
}

// mix goes from one number to another by a share.
func mix(from, to, share float64) float64 { return from + (to-from)*share }

// mixed goes from one place to another by a share.
func mixed(from, to maths.Vec, share float64) maths.Vec {
	return from.Add(to.Sub(from).Scale(share))
}

// quarter reads four numbers given at the quarters of a ring, smoothly round.
func quarter(numbers [4]float64, index, count int) float64 {
	at := 4 * float64(index) / float64(count)
	first := int(at)
	share := at - float64(first)
	return catmullRom(numbers[(first+3)%4], numbers[first%4],
		numbers[(first+1)%4], numbers[(first+2)%4], share)
}

// The eye's rings from the opening in: the skin's, then the lid's outer edge,
// its inner edge, and the bag behind it that the globe sits in.
const (
	skinRings  = 5
	outerRing  = skinRings + 1
	innerRing  = skinRings + 2
	behindRing = skinRings + 3
)

// pinEyes pins both eyes' rings.
func (made *mould) pinEyes() {
	eye := made.file.Eye
	middle := eye.Globe.At.vec()
	rings := made.frame.rings["eye"]
	count := len(rings[left][0])
	rim := made.places(rings[left][0])
	for index := range count {
		pin := func(ring int, at maths.Vec, firm float64) {
			if firm > 0 {
				made.pinBoth(rings[left][ring][index], rings[right][ring][index],
					at, firm)
			}
		}
		edge := middle.Add(eye.outer(index))
		for step, shares := range eye.Shares {
			share := quarter(shares, index, count)
			at := mixed(edge, rim[index], share)
			pad := eye.padded(index)
			at.Z += quarter(eye.Lifts[step], index, count) +
				pad*eye.Pad.Lifts[step]
			pin(skinRings-step, at,
				max(pad, quarter(eye.Firms[step], index, count)))
		}
		pin(outerRing, edge, ringFirm)
		pin(innerRing, middle.Add(eye.inner(index)), ringFirm)
		pin(behindRing, middle.Add(eye.behind(index)), ringFirm)
		pin(behindRing+1, middle.Add(eye.bag(0, index)), ringFirm)
		pin(behindRing+2, middle.Add(eye.bag(1, index)), ringFirm)
	}
}

// behind is where the skin goes once it has turned in under the lid: away
// from the opening along the globe, and at the inner corner onto the white of
// the eye instead, as the small pink lump there does.
func (eye eyeSculpt) behind(index int) maths.Vec {
	const (
		tucked = 3   // how far it goes under the lid
		laps   = 2.8 // how far the lump goes over the white
		round  = 2.7 // how much further it goes in its middle
		proud  = .16 // how far ahead of the white it lies
	)
	sine, cosine, inner := eye.toward(index)
	rest := eye.inner(index)
	under := rest.Add(maths.V(cosine, sine, 0).Scale(tucked))
	under.Z = eye.Globe.ahead(under.X, under.Y, .4)
	lump := maths.V(rest.X+laps+round*maths.Smooth(.9, 1, -cosine),
		.9*rest.Y, 0)
	lump.Z = eye.Globe.ahead(lump.X, lump.Y, proud)
	return mixed(under, lump, inner)
}

// toward is which way a place round the opening is from its middle, and how
// near it is to the inner corner, from nought to one.
func (eye eyeSculpt) toward(index int) (sine, cosine, inner float64) {
	turn := 2 * math.Pi * float64(index) / float64(len(eye.Margin))
	sine, cosine = math.Sincos(turn)
	return sine, cosine, maths.Smooth(.5, .95, -cosine)
}

// bag is where the skin goes behind the globe, step rings after it has gone
// under the lid. At the inner corner it goes down into the white, so that no
// gap shows there.
func (eye eyeSculpt) bag(step, index int) maths.Vec {
	sine, cosine, inner := eye.toward(index)
	round := [...]float64{14, 9}[step]
	back := [...]float64{-1, -12}[step]
	lump := eye.behind(index)
	lump.X += [...]float64{1.6, 2.4}[step]
	lump.Z = eye.Globe.ahead(lump.X, lump.Y, 0) - [...]float64{1.4, 5}[step]
	return mixed(maths.V(round*cosine, round*sine, back), lump, inner)
}

// places are where the file puts some net points of the grid.
func (made *mould) places(points []int) []maths.Vec {
	where := map[int]maths.Vec{}
	for _, pin := range made.pins {
		where[pin.point] = pin.at
	}
	found := make([]maths.Vec, len(points))
	for i, point := range points {
		found[i] = where[point]
	}
	return found
}
