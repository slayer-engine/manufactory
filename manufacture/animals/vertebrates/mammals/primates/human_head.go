package primates

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// Head stations give cross-sectional breadth and fore/aft depths. Their
// landmarks run from the mid-neck through the jaw, brow and cranial vault.
var humanHead = [...]section{
	{1.455, .053, .049, .053},
	{1.467, .052, .047, .060},
	{1.478, .049, .052, .065},
	{1.489, .054, .080, .069},
	{1.500, .060, .087, .073},
	{1.517, .065, .087, .081},
	{1.540, .072, .084, .089},
	{1.563, .074, .079, .095},
	{1.584, .075, .080, .096},
	{1.610, .074, .073, .093},
	{1.641, .066, .068, .083},
	{1.668, .049, .053, .064},
	{1.687, .030, .030, .044},
	{1.697, .012, .006, .023},
	{1.700, 0, -.008, .008},
}

const headRows = 145

func (anatomy humanAnatomy) head(model *humanMesh, neck []int) {
	sockets := faceEyeSockets()
	grid := make([][]int, headRows)
	grid[0] = neck
	for row := 1; row < headRows; row++ {
		y := mix(humanHead[0].y, humanHeight, float64(row)/headRows)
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
	point := maths.V(ring.w*sine, y, .5*((ring.front+ring.back)*cosine+ring.front-ring.back))
	if y < 1.483 {
		fromNeck := maths.Smooth(1.455, 1.483, y)
		neck, _ := anatomy.torso.wall(angle, y)
		point = mixPoint(neck, point, fromNeck)
	}
	x := math.Abs(point.X)
	front := maths.Smooth(.16, .86, cosine)
	point.Z += front * (orbitalRelief(x, y) + mouthRelief(x, y) + noseRelief(x, y))
	point.Z += .0065 * front * bell((x-.047)/.021) * bell((y-1.540)/.018)
	point.X += sine * pinnaRelief(math.Abs(math.Remainder(angle, 2*math.Pi)), y)
	return point
}

func orbitalRelief(x, y float64) float64 {
	width := (x - .032) / .025
	orbital := -.0075 * bell(width) * bell((y-1.562)/.019)
	brow := .0055 * bell(width/1.05) * bell((y-1.582-.002*x/.05)/.010)
	lower := .0022 * bell(width/.84) * bell((y-1.548)/.0051)
	return orbital + brow + lower
}

func noseRelief(x, y float64) float64 {
	bridge := .017 * bell(x/.012) * bell((y-1.551)/.026)
	tip := .023 * bell(x/.0105) * bell((y-1.534)/.0078)
	wing := .0095 * bell((x-.012)/.0062) * bell((y-1.530)/.0045)
	nostril := -.0058 * bell((x-.010)/.0037) * bell((y-1.526)/.0020)
	alarCrease := -.0020 * bell((x-.019)/.0028) * bell((y-1.531)/.0055)
	columella := .0038 * bell(x/.0049) * bell((y-1.525)/.0041)
	philtrum := -.0015 * bell(x/.0038) * bell((y-1.520)/.0046)
	return bridge + tip + wing + nostril + alarCrease + columella + philtrum
}

func mouthRelief(x, y float64) float64 {
	span := (1 - maths.Smooth(.015, .028, x))
	line := lipLine(x)
	upper := .0049 * bell((y-line-.0036)/.0037)
	lower := .0064 * bell((y-line+.0045)/.0048)
	closed := .0023 * bell((y-line)/.0011)
	labiomental := .0030 * bell((y-1.500)/.0034)
	corner := .0016 * bell((x-.024)/.0042) * bell((y-line)/.0038)
	return span*(upper+lower-closed) - labiomental*bell(x/.020) - corner
}

func lipLine(x float64) float64 {
	return 1.513 + .0018*bell((x-.008)/.0038) - .0015*bell(x/.0048)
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
