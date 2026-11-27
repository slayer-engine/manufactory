package primates

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// Head stations give cross-sectional breadth and fore/aft depths. Their
// landmarks run from the mid-neck through the jaw, brow and cranial vault.
const headBase = 1.455

var humanHead = [...]section{
	{headBase, .051, .044, .057},
	{1.467, .049, .046, .060},
	{1.477, .048, .054, .063},
	{1.487, .052, .071, .069},
	{1.497, .057, .082, .075},
	{1.509, .061, .083, .081},
	{1.523, .066, .082, .087},
	{1.541, .071, .079, .092},
	{1.559, .073, .077, .094},
	{1.578, .074, .077, .095},
	{1.598, .075, .077, .095},
	{1.620, .073, .074, .092},
	{1.646, .066, .062, .081},
	{1.669, .053, .049, .064},
	{1.686, .040, .033, .047},
	{1.694, .028, .020, .034},
	{1.697, .020, .012, .027},
	{humanHeight, 0, -.008, .008},
}

const headRows = 145

func (anatomy humanAnatomy) head(model *humanMesh, neck []int) {
	sockets := faceEyeSockets()
	grid := make([][]int, headRows)
	grid[0] = neck
	for row := 1; row < headRows; row++ {
		y := mix(headBase, humanHeight, float64(row)/headRows)
		rim := make([]int, humanAround)
		for i := range rim {
			angle := 2 * math.Pi * float64(i) / humanAround
			point := anatomy.headPoint(angle, y)
			weights := jointWeights{"neck", "head", maths.Smooth(1.463, 1.515, y)}
			rim[i] = model.point(point, weights)
		}
		grid[row] = rim
		lower := grid[row-1]
		for i, first := range lower {
			if !sockets[0].covers(i, row-1) && !sockets[1].covers(i, row-1) {
				next := (i + 1) % len(lower)
				model.quad(first, lower[next], rim[next], rim[i])
			}
		}
	}
	model.cap(grid[headRows-1], model.point(maths.V(0, humanHeight, -.008), fixedWeight("head")))
	for i, side := range humanSides {
		rim := sockets[i].rim()
		for j, index := range rim {
			rim[j] = grid[index/humanAround][index%humanAround]
		}
		side.orbit().lids(model, rim)
	}
}

func headSection(y float64) section {
	index := 0
	for index < len(humanHead)-2 && y > humanHead[index+1].y {
		index++
	}
	start, end := humanHead[index], humanHead[index+1]
	// At the crown the radius goes to zero like the square root of the
	// height, so the last ring approaches a dome instead of a point.
	if index == len(humanHead)-2 {
		share := math.Sqrt((humanHeight - y) / (humanHeight - start.y))
		return section{y, share * start.w,
			mix(end.front, start.front, share), mix(end.back, start.back, share)}
	}
	before := humanHead[max(0, index-1)]
	after := humanHead[min(len(humanHead)-1, index+2)]
	length := end.y - start.y
	share := (y - start.y) / length
	value := func(first, left, right, last float64) float64 {
		from := length * (right - first) / (end.y - before.y)
		to := length * (last - left) / (after.y - start.y)
		return hermite(left, right, from, to, share)
	}
	return section{y, value(before.w, start.w, end.w, after.w),
		value(before.front, start.front, end.front, after.front),
		value(before.back, start.back, end.back, after.back)}
}

func (anatomy humanAnatomy) headPoint(angle, y float64) maths.Vec {
	ring := headSection(y)
	sine, cosine := math.Sincos(angle)
	point := maths.V(ring.w*sine, y, faceDepth(ring, ring.w*math.Abs(sine), cosine))
	if y < 1.492 {
		neck, _ := anatomy.torso.wall(angle, y)
		point = mixPoint(neck, point, maths.Smooth(headBase, 1.492, y))
	}
	// The mandibular angle sits higher than the chin, so the change in
	// contour rises laterally instead of crossing the neck at one height.
	jaw := maths.Smooth(.12, .75, math.Abs(sine)) * maths.Smooth(-.80, -.22, cosine)
	jaw *= maths.Smooth(headBase, 1.484, y) * (1 - maths.Smooth(1.492, 1.526, y))
	point.Y += .010 * jaw
	point = nasalRecess(point)
	point.X += sine * pinnaRelief(math.Abs(math.Remainder(angle, 2*math.Pi)), y)
	return point
}

// The lids sample this same facial wall around the orbit so its curvature
// continues across the shared rim.
func faceDepth(ring section, x, cosine float64) float64 {
	depth := .5 * ((ring.front+ring.back)*cosine + ring.front - ring.back)
	y := ring.y
	front := maths.Smooth(.16, .86, cosine)
	front *= maths.Smooth(1.470, 1.492, y) * (1 - maths.Smooth(1.607, 1.636, y))
	if front == 0 {
		return depth
	}
	malar := .008 * bell((x-.044)/.024) * bell((y-1.544+.18*(x-.044))/.021)
	buccal := .0032 * bell((x-.032)/.025) * bell((y-1.523)/.023)
	temple := -.0035 * bell((x-.057)/.016) * bell((y-1.578)/.020)
	return depth + front*(malar+buccal+temple+orbitalRelief(x, y)+mouthRelief(x, y)+noseRelief(x, y))
}

func pinnaRelief(angle, y float64) float64 {
	tilt := 1.644 - 2.8*(y-1.550)
	arc := (angle - tilt) / .177
	height := (y - 1.551) / .033
	distance := math.Hypot(arc, height)
	helix := .0078 * bell((distance-.82)/.18) * maths.Smooth(-.80, -.49, height)
	concha := -.0054 * bell((arc+.14)/.39) * bell((height+.14)/.39)
	antihelix := .0038 * bell((arc-(.36-.39*height*height))/.16) * bell((height-.08)/.62)
	crura := .0026 * bell((arc+.02+.39*height)/.14) * bell((height-.30)/.28)
	tragus := .0035 * bell((arc+.52)/.17) * bell((height+.16)/.21)
	antitragus := .0025 * bell((arc-.04)/.19) * bell((height+.46)/.16)
	lobe := .0072 * bell((arc-.12)/.53) * bell((height+.78)/.25)
	return .011*bell(distance/.93) + helix + concha + antihelix + crura + tragus + antitragus + lobe
}
