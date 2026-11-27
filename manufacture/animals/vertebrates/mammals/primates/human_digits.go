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
	cuts    [6]float64
	digits  [5]humanDigit
}

func (side humanSide) handDigits() digitGroup {
	return digitGroup{
		parent: side.name("hand"), across: maths.ZAxis, outward: maths.YAxis.Neg(),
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
		for i, cut := range cuts {
			cuts[i] = -[6]float64{1, .51, .10, -.28, -.66, -1}[len(cuts)-1-i]
			_ = cut
		}
	}
	return digitGroup{side.name("foot"), maths.XAxis.Neg(), maths.ZAxis, cuts, toes}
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

func (digit humanDigit) bones(parent string) []humanBone {
	bones := make([]humanBone, digit.segments)
	for i := range bones {
		name := digit.boneName(i)
		head := mixPoint(digit.root, digit.end, digit.segmentAt(i))
		tail := mixPoint(digit.root, digit.end, digit.segmentAt(i+1))
		bones[i] = humanBone{name, parent, head, tail, .55 * digit.width}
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
			webs[i] = model.point(middle.Add(group.outward.Scale(.006)), fixedWeight(group.parent))
		}
	}
	for i, digit := range group.digits {
		first, last := columns[i], columns[i+1]
		part := append([]int(nil), rim[first:last+1]...)
		if last < count/2 {
			part = append(part, webs[i+1], rim[count-last])
		}
		for column := last + 1; column < count-first; column++ {
			part = append(part, rim[column])
		}
		if first > 0 {
			part = append(part, rim[count-first], webs[i])
		}
		model.growDigit(part, group, digit)
	}
}

func (model *humanMesh) growDigit(rim []int, group digitGroup, digit humanDigit) {
	direction := digit.end.Sub(digit.root).Unit()
	across := group.across.Sub(direction.Scale(group.across.Dot(direction))).Unit()
	up := direction.Cross(across)
	centre := model.centre(rim)
	angles := model.angles(rim, centre, up, across, digit.pad, digit.width)
	offsets := make([]maths.Vec, len(rim))
	for i, index := range rim {
		offsets[i] = model.vertices[index].point.Sub(digit.point(0, angles.near[i], up, across))
	}
	const rows = 18
	previous := rim
	for row := 1; row < rows; row++ {
		at := float64(row) / rows
		ring := make([]int, len(rim))
		for i := range ring {
			round := maths.Smooth(0, .68, at)
			hold := 1 - maths.Smooth(0, .48, at)
			point := digit.point(at, angles.angle(i, round), up, across).Add(offsets[i].Scale(hold))
			ring[i] = model.point(point, digit.weight(group.parent, at))
		}
		model.connect(previous, ring)
		previous = ring
	}
	model.cap(previous, model.point(digit.end, fixedWeight(digit.boneName(digit.segments-1))))
}

func (digit humanDigit) point(at, angle float64, up, across maths.Vec) maths.Vec {
	sine, cosine := math.Sincos(angle)
	// The pads remain full between joint creases. The tips round off
	// into their common poles rather than leaving flat distal cuts.
	knuckles := bell((at-.43)/.095) + .63*bell((at-.72)/.073)
	end := maths.Smooth(.81, 1, at)
	width := (1 - .25*at + .09*knuckles) * (1 - .91*end)
	pad := (1 - .21*at + .09*sine*sine) * (1 - .91*end)
	return mixPoint(digit.root, digit.end, at).
		Add(up.Scale(digit.pad * sine * pad)).
		Add(across.Scale(digit.width * cosine * width))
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
