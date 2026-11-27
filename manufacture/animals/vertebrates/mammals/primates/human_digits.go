package primates

import (
	"math"

	"github.com/janearc/slayer/maths"
)

type humanDigit struct {
	name             string
	joints           [4]maths.Vec
	width, pad, roll float64
	segments         int
}

type digitGroup struct {
	parent  string
	across  maths.Vec
	outward maths.Vec
	dorsal  float64
	site    proportionSite
	cuts    [6]float64
	webs    [4]float64
	digits  [5]humanDigit
}

func (side humanSide) handDigits() digitGroup {
	at := side.at
	return digitGroup{
		parent: side.name("hand"), across: maths.ZAxis, outward: maths.YAxis.Neg(), dorsal: -side.sign,
		site: proportionSite{part: armPart, attachment: 1, side: side.sign},
		cuts: [6]float64{1, .64, .18, -.24, -.64, -1},
		webs: [4]float64{.002, .006, .006, .005},
		digits: [5]humanDigit{
			{side.name("thumb"), [4]maths.Vec{
				at(.249, .772, .033), at(.239, .745, .052), at(.227, .722, .055),
			}, .0100, .0090, side.sign * .53, 2},
			{side.name("index"), [4]maths.Vec{
				at(.259, .744, .015), at(.255, .709, .017), at(.247, .687, .017), at(.236, .670, .017),
			}, .0079, .0083, 0, 3},
			{side.name("middle"), [4]maths.Vec{
				at(.259, .740, -.004), at(.252, .702, -.003), at(.242, .677, -.003), at(.227, .661, -.003),
			}, .0081, .0084, 0, 3},
			{side.name("ring"), [4]maths.Vec{
				at(.256, .744, -.020), at(.248, .711, -.022), at(.237, .690, -.021), at(.221, .676, -.019),
			}, .0073, .0078, side.sign * -.06, 3},
			{side.name("little"), [4]maths.Vec{
				at(.252, .754, -.035), at(.242, .729, -.039), at(.229, .715, -.038), at(.214, .708, -.034),
			}, .0061, .0068, side.sign * -.12, 3},
		},
	}
}

func (side humanSide) footDigits() digitGroup {
	at := side.at
	toes := [5]humanDigit{
		{side.name("great-toe"), [4]maths.Vec{
			at(.064, .018, .133), at(.063, .016, .166), at(.062, .013, .192),
		}, .0120, .0118, 0, 2},
		{side.name("second-toe"), [4]maths.Vec{
			at(.086, .019, .136), at(.086, .018, .160), at(.085, .014, .174), at(.084, .011, .185),
		}, .0087, .0090, 0, 3},
		{side.name("third-toe"), [4]maths.Vec{
			at(.104, .018, .135), at(.104, .017, .154), at(.103, .013, .165), at(.102, .010, .174),
		}, .0081, .0088, 0, 3},
		{side.name("fourth-toe"), [4]maths.Vec{
			at(.121, .017, .129), at(.122, .016, .144), at(.121, .012, .153), at(.120, .010, .160),
		}, .0074, .0081, side.sign * -.08, 3},
		{side.name("little-toe"), [4]maths.Vec{
			at(.138, .016, .121), at(.140, .015, .133), at(.140, .011, .140), at(.138, .009, .146),
		}, .0066, .0077, side.sign * -.16, 3},
	}
	cuts := [6]float64{1, .49, .10, -.28, -.66, -1}
	webs := [4]float64{.003, .005, .005, .004}
	if side.sign < 0 {
		for i := 0; i < len(toes)/2; i++ {
			last := len(toes) - 1 - i
			toes[i], toes[last] = toes[last], toes[i]
		}
		webs = [4]float64{webs[3], webs[2], webs[1], webs[0]}
		original := cuts
		for i := range cuts {
			cuts[i] = -original[len(cuts)-1-i]
		}
	}
	return digitGroup{
		parent: side.name("foot"), across: maths.XAxis.Neg(), outward: maths.ZAxis, dorsal: -1,
		site: proportionSite{part: legPart, attachment: 1, side: side.sign},
		cuts: cuts, webs: webs, digits: toes,
	}
}

func (digit humanDigit) boneName(index int) string {
	return digit.name + [...]string{"-proximal", "-middle", "-distal"}[index]
}

func (digit humanDigit) segmentAt(index int) float64 {
	if digit.segments == 2 {
		return [...]float64{0, .56, 1}[index]
	}
	return [...]float64{0, .46, .75, 1}[index]
}

func (digit humanDigit) bones(group digitGroup) []humanBone {
	bones := make([]humanBone, digit.segments)
	parent := group.parent
	for i := range bones {
		name := digit.boneName(i)
		bones[i] = humanBone{name, parent, digit.joints[i], digit.joints[i+1], .55 * digit.width, group.site}
		parent = name
	}
	return bones
}

func (model *humanMesh) fan(rim []int, group digitGroup) {
	var columns [6]int
	var webs [6]int
	count := len(rim)
	for i, cut := range group.cuts {
		columns[i] = int(math.Round(math.Acos(cut) * float64(count) / (2 * math.Pi)))
		if i > 0 && i < len(group.cuts)-1 {
			first, opposite := rim[columns[i]], rim[count-columns[i]]
			middle := mixPoint(model.vertices[first].point, model.vertices[opposite].point, .5)
			point := middle.Add(group.outward.Scale(group.webs[i-1]))
			webs[i] = model.limbPoint(point, fixedWeight(group.parent), group.site)
		}
	}
	for i, digit := range group.digits {
		first, last := columns[i], columns[i+1]
		part := append([]int(nil), rim[first:last+1]...)
		if last < count/2 {
			part = append(part, webs[i+1], rim[count-last])
		}
		for column := count - last + 1; column < count-first; column++ {
			part = append(part, rim[column])
		}
		if first > 0 {
			part = append(part, rim[count-first], webs[i])
		}
		model.growDigit(part, group, digit)
	}
}

type digitAxes struct {
	centre, across, up maths.Vec
	dorsal             float64
}

func (digit humanDigit) axes(at float64, group digitGroup) digitAxes {
	segment := 0
	for segment+1 < digit.segments && at > digit.segmentAt(segment+1) {
		segment++
	}
	start, end := digit.segmentAt(segment), digit.segmentAt(segment+1)
	before, after := max(0, segment-1), min(digit.segments, segment+2)
	first, last := digit.joints[segment], digit.joints[segment+1]
	span := end - start
	from := digit.joints[segment+1].Sub(digit.joints[before]).Scale(span / (end - digit.segmentAt(before)))
	to := digit.joints[after].Sub(digit.joints[segment]).Scale(span / (digit.segmentAt(after) - start))
	// The cubic follows the phalanx landmarks and carries a continuous
	// cross-section direction through the interphalangeal joints.
	firstControl := first.Add(from.Scale(1.0 / 3))
	lastControl := last.Sub(to.Scale(1.0 / 3))
	share := (at - start) / span
	left := mixPoint(mixPoint(first, firstControl, share), mixPoint(firstControl, lastControl, share), share)
	right := mixPoint(mixPoint(firstControl, lastControl, share), mixPoint(lastControl, last, share), share)
	direction := right.Sub(left).Unit()
	across := group.across.Sub(direction.Scale(group.across.Dot(direction))).Unit()
	up := direction.Cross(across)
	sine, cosine := math.Sincos(digit.roll)
	return digitAxes{mixPoint(left, right, share), across.Scale(cosine).Add(up.Scale(sine)),
		up.Scale(cosine).Sub(across.Scale(sine)), group.dorsal}
}

func (model *humanMesh) growDigit(rim []int, group digitGroup, digit humanDigit) {
	axes := digit.axes(0, group)
	centre := model.centre(rim)
	angles := model.angles(rim, centre, axes.up, axes.across, digit.pad, digit.width)
	offsets := make([]maths.Vec, len(rim))
	for i, index := range rim {
		offsets[i] = model.vertices[index].point.Sub(digit.point(0, angles.near[i], axes))
	}
	const rows = 30
	previous := rim
	for row := 1; row < rows; row++ {
		at := float64(row) / rows
		axes := digit.axes(at, group)
		round := maths.Smooth(0, .68, at)
		hold := 1 - maths.Smooth(0, .48, at)
		weights := digit.weight(group.parent, at)
		ring := make([]int, len(rim))
		for i := range ring {
			point := digit.point(at, angles.angle(i, round), axes).Add(offsets[i].Scale(hold))
			ring[i] = model.limbPoint(point, weights, group.site)
		}
		model.connect(previous, ring)
		previous = ring
	}
	tip := model.limbPoint(digit.joints[digit.segments], fixedWeight(digit.boneName(digit.segments-1)), group.site)
	model.cap(previous, tip)
}

func (digit humanDigit) point(at, angle float64, axes digitAxes) maths.Vec {
	sine, cosine := math.Sincos(angle)
	dorsal := sine * axes.dorsal
	knuckles := .42 * bell(at/.11)
	crease := 0.0
	for joint := 1; joint < digit.segments; joint++ {
		distance := at - digit.segmentAt(joint)
		knuckles += bell(distance/.072) / float64(joint)
		crease += bell(distance / .029)
	}
	// Volar pads sit between flexion creases. The dorsal joint surfaces
	// remain convex and the distal pad rounds into an ellipsoidal tip.
	volar := maths.Smooth(.12, .96, -dorsal)
	end := math.Max(0, (at-.77)/.23)
	round := math.Sqrt(math.Max(0, 1-end*end))
	width := (1 - .25*at + .08*knuckles) * round
	pad := (1 - .21*at + .15*volar + .14*knuckles*math.Max(0, dorsal) - .11*crease*volar) * round
	plate := .00046 * nailProfile(at, dorsal)
	return axes.centre.
		Add(axes.up.Scale(digit.pad*sine*pad + plate*axes.dorsal)).
		Add(axes.across.Scale(digit.width * cosine * width))
}

// nailProfile places a shallow plate beneath a rounded cuticle and
// tapers it into the existing dorsal surface at the tip.
func nailProfile(at, dorsal float64) float64 {
	cuticle := .665 + .12*(1-dorsal)
	return maths.Smooth(cuticle, cuticle+.043, at) *
		(1 - maths.Smooth(.915, .954, at)) * maths.Smooth(.59, .78, dorsal)
}

func (digit humanDigit) nailAt(point maths.Vec, group digitGroup) float64 {
	last := digit.segments - 1
	base := digit.joints[last]
	line := digit.joints[last+1].Sub(base)
	share := point.Sub(base).Dot(line) / line.Dot(line)
	at := mix(digit.segmentAt(last), 1, share)
	if at < .64 || at > .955 {
		return 0
	}
	axes := digit.axes(at, group)
	delta := point.Sub(axes.centre)
	up := delta.Dot(axes.up) / digit.pad
	across := delta.Dot(axes.across) / digit.width
	radius := math.Hypot(up, across)
	if radius < .25 || radius > 1.30 {
		return 0
	}
	return nailProfile(at, up*axes.dorsal/radius)
}

func (digit humanDigit) weight(parent string, at float64) jointWeights {
	for i := 0; i < digit.segments; i++ {
		joint := digit.segmentAt(i)
		if at < joint+.13 {
			return jointWeights{parent, digit.boneName(i), maths.Smooth(joint-.13, joint+.13, at)}
		}
		parent = digit.boneName(i)
	}
	return fixedWeight(parent)
}
