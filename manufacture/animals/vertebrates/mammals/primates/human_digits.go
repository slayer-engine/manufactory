package primates

import (
	"math"

	"github.com/janearc/slayer/maths"
)

type humanDigit struct {
	name       string
	root, end  maths.Vec
	width, pad float64
	segments   int
}

type digitGroup struct {
	parent  string
	across  maths.Vec
	outward maths.Vec
	dorsal  float64
	site    proportionSite
	cuts    [6]float64
	digits  [5]humanDigit
}

func (side humanSide) handDigits() digitGroup {
	return digitGroup{
		parent: side.name("hand"), across: maths.ZAxis, outward: maths.YAxis.Neg(), dorsal: -side.sign,
		site: proportionSite{part: armPart, attachment: 1, side: side.sign},
		cuts: [6]float64{1, .66, .18, -.25, -.64, -1},
		digits: [5]humanDigit{
			{side.name("thumb"), side.at(.249, .769, .035), side.at(.239, .708, .063), .0092, .0080, 2},
			{side.name("index"), side.at(.260, .746, .0165), side.at(.251, .667, .020), .0082, .0081, 3},
			{side.name("middle"), side.at(.260, .743, -.001), side.at(.251, .655, -.002), .0084, .0082, 3},
			{side.name("ring"), side.at(.260, .744, -.017), side.at(.248, .666, -.019), .0075, .0077, 3},
			{side.name("little"), side.at(.260, .746, -.032), side.at(.247, .683, -.040), .0064, .0068, 3},
		},
	}
}

func (side humanSide) footDigits() digitGroup {
	toes := [5]humanDigit{
		{side.name("great-toe"), side.at(.064, .020, .119), side.at(.059, .016, .177), .013, .012, 2},
		{side.name("second-toe"), side.at(.085, .019, .119), side.at(.082, .014, .172), .0088, .010, 3},
		{side.name("third-toe"), side.at(.103, .018, .119), side.at(.101, .013, .163), .0083, .0092, 3},
		{side.name("fourth-toe"), side.at(.120, .018, .119), side.at(.121, .012, .151), .0078, .0086, 3},
		{side.name("little-toe"), side.at(.136, .016, .119), side.at(.141, .012, .139), .0071, .0076, 3},
	}
	cuts := [6]float64{1, .51, .10, -.28, -.66, -1}
	if side.sign < 0 {
		for i := 0; i < len(toes)/2; i++ {
			last := len(toes) - 1 - i
			toes[i], toes[last] = toes[last], toes[i]
		}
		original := cuts
		for i := range cuts {
			cuts[i] = -original[len(cuts)-1-i]
		}
	}
	return digitGroup{
		parent: side.name("foot"), across: maths.XAxis.Neg(), outward: maths.ZAxis, dorsal: -1,
		site: proportionSite{part: legPart, attachment: 1, side: side.sign},
		cuts: cuts, digits: toes,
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
		head := mixPoint(digit.root, digit.end, digit.segmentAt(i))
		tail := mixPoint(digit.root, digit.end, digit.segmentAt(i+1))
		bones[i] = humanBone{name, parent, head, tail, .55 * digit.width, group.site}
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
			point := middle.Add(group.outward.Scale(.006))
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
	direction, across, up maths.Vec
	length, dorsal        float64
}

func (digit humanDigit) axes(group digitGroup) digitAxes {
	line := digit.end.Sub(digit.root)
	direction := line.Unit()
	across := group.across.Sub(direction.Scale(group.across.Dot(direction))).Unit()
	return digitAxes{direction, across, direction.Cross(across), line.Len(), group.dorsal}
}

func (model *humanMesh) growDigit(rim []int, group digitGroup, digit humanDigit) {
	axes := digit.axes(group)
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
		ring := make([]int, len(rim))
		for i := range ring {
			round := maths.Smooth(0, .68, at)
			hold := 1 - maths.Smooth(0, .48, at)
			point := digit.point(at, angles.angle(i, round), axes).Add(offsets[i].Scale(hold))
			ring[i] = model.limbPoint(point, digit.weight(group.parent, at), group.site)
		}
		model.connect(previous, ring)
		previous = ring
	}
	tip := model.limbPoint(digit.end, fixedWeight(digit.boneName(digit.segments-1)), group.site)
	model.cap(previous, tip)
}

func (digit humanDigit) point(at, angle float64, axes digitAxes) maths.Vec {
	sine, cosine := math.Sincos(angle)
	// The pads remain full between joint creases. The tips round off
	// into their common poles rather than leaving flat distal cuts.
	knuckles := bell((at-.43)/.095) + .63*bell((at-.72)/.073)
	end := maths.Smooth(.81, 1, at)
	width := (1 - .25*at + .09*knuckles) * (1 - .91*end)
	pad := (1 - .21*at + .09*sine*sine) * (1 - .91*end)
	plate := .00046 * nailProfile(at, sine*axes.dorsal)
	return mixPoint(digit.root, digit.end, at).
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
	axes := digit.axes(group)
	delta := point.Sub(digit.root)
	at := delta.Dot(axes.direction) / axes.length
	if at < .64 || at > .955 {
		return 0
	}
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
