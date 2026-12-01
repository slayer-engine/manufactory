package manufacture

import (
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

// A gardenSkin batches closed botanical surfaces that share a material.
type gardenSkin surface

func (skin gardenSkin) skin(cut) surface { return surface(skin) }

type yoshinoCherry struct{}

const (
	cherryBark slot = iota
	cherryWhite
	cherryBlush
	cherryPink
)

func (yoshinoCherry) made(from seed) (good, error) {
	return yoshinoCherry{}.madeAt(from, "quick")
}

func (yoshinoCherry) madeAt(from seed, detail string) (good, error) {
	plant := good{dressed: looks{
		cherryBark:  plain("Yoshino silvery brown bark", .100, .065, .049),
		cherryWhite: plain("Yoshino ivory petals", .98, .906, .904),
		cherryBlush: plain("Yoshino blush petals", .934, .69, .748),
		cherryPink:  plain("Yoshino pink buds and calyces", .795, .45, .548),
	}}
	var wood cherryWoodSkin
	addBough := func(sides int, joints ...woodJoint) {
		wood = append(wood, cherryBough(sides, joints...))
	}
	lean := maths.V(.31*from.swing(0, 0, 0), 0, .31*from.swing(0, 0, 1))
	collar := maths.V(0, .68, 0).Add(lean.Scale(-.57))
	trunkBend := maths.V(0, 1.39, 0).Add(lean.Scale(.29))
	fork := maths.V(0, 1.85+from.draw(0, 0, 2)*.38, 0).Add(lean)
	trunkSides := 10
	if detail == "demo" {
		trunkSides = 18
	}
	addBough(trunkSides, woodJoint{maths.V(0, -.10, 0), .31},
		woodJoint{collar, .225}, woodJoint{trunkBend, .189}, woodJoint{fork, .153})
	for i := range 5 {
		a := gardenDirection(fullTurn * float64(i) / 5)
		addBough(8, woodJoint{collar.Scale(.21), .10}, woodJoint{a.Scale(.58).Add(maths.V(0, -.075, 0)), .028})
	}

	var flowers [3]surface
	branches := 8
	blossoms := 11
	far := detail == "hull"
	if detail == "demo" || detail == "clumps" {
		blossoms = 22
	}
	for i := range branches {
		start := trunkBend.Add(fork.Sub(trunkBend).Scale(.13 + .81*from.draw(1, i, 5)))
		heading := (float64(i) + .47*from.swing(1, i, 0)) * fullTurn / float64(branches)
		out := gardenDirection(heading)
		rise := 1.26 + .87*from.draw(1, i, 1)
		spread := 1.10 + .54*from.draw(1, i, 2)
		sway := out.Cross(maths.YAxis).Scale(.43 * from.swing(1, i, 6))
		knee := start.Add(out.Scale(spread * .53)).Add(sway.Scale(.32)).Add(maths.V(0, rise*.32, 0))
		elbow := start.Add(out.Scale(spread)).Add(sway).Add(maths.V(0, rise*.64, 0))
		endPath := gardenDirection(heading + .58*from.swing(1, i, 4)).Scale(1.52 + .78*from.draw(1, i, 3))
		upper := elbow.Add(endPath.Scale(.60)).Sub(sway.Scale(.43)).Add(maths.V(0, rise*.67, 0))
		end := elbow.Add(endPath).Add(maths.V(0, rise*.98, 0))
		addBough(10, woodJoint{start, .135}, woodJoint{knee, .113},
			woodJoint{elbow, .087}, woodJoint{upper, .057}, woodJoint{end, .037})
		for j := range 5 {
			base := elbow.Add(upper.Sub(elbow).Scale(.12 + float64(j)*.29))
			if j >= 3 {
				base = upper.Add(end.Sub(upper).Scale(.22 + float64(j-3)*.57))
			}
			direction := gardenDirection(heading + (float64(j)-2)*.50 + .21*from.swing(i+2, j, 0))
			mid := base.Add(direction.Scale(.42 + .27*from.draw(i+2, j, 1))).Add(maths.V(0, .35+from.draw(i+2, j, 2)*.25, 0))
			tip := mid.Add(direction.Scale(.34 + .49*from.draw(i+2, j, 3))).Add(maths.V(0, .44+from.draw(i+2, j, 4)*.52, 0))
			addBough(8, woodJoint{base, .038}, woodJoint{mid, .020}, woodJoint{tip, .007})
			for k := range 6 {
				sub := from.sprout(i*5+j, k)
				base := mid.Add(tip.Sub(mid).Scale(float64(k) / 5.5))
				splay := gardenDirection(heading + float64(k)*2.40).Scale(.27 + .37*sub.draw(0, 0, 0))
				bud := base.Add(splay).Add(maths.V(0, -.16+.50*sub.draw(0, 0, 1), 0))
				mass := 3
				if !far {
					mass = 2
				}
				for i := range mass {
					spin := fullTurn * sub.draw(3, i, 0)
					spacing := .13 + .20*sub.draw(3, i, 1)
					pos := bud.Add(gardenDirection(spin).Scale(spacing)).Add(maths.V(0, .24*sub.swing(3, i, 2), 0))
					radius := .141 + .162*sub.draw(3, i, 3)
					if !far {
						radius *= .56
					}
					tone := bloomColour(sub.draw(3, i, 4))
					flowers[tone] = cherryCluster(flowers[tone], pos, radius, spin)
				}
				if far {
					continue
				}
				addBough(6, woodJoint{base, .011}, woodJoint{bud, .004})
				for n := range blossoms {
					angle := fullTurn * sub.draw(1, n, 0)
					height := sub.swing(1, n, 1)
					radius := math.Cbrt(sub.draw(1, n, 2)) * (.30 + .25*sub.draw(0, 0, 3))
					offset := gardenDirection(angle).Scale(radius * math.Sqrt(1-height*height)).Add(maths.V(0, height*radius*.8, 0))
					normal := gardenDirection(fullTurn * sub.draw(1, n, 3)).Add(maths.V(0, sub.swing(1, n, 4)*1.65, 0)).Unit()
					tone := bloomColour(sub.draw(1, n, 5))
					size := .078 + .063*sub.draw(1, n, 6)
					// Medium and far blooms represent small clusters of
					// flowers. Near tips also carry individual five-petal
					// geometry between those clusters.
					if detail == "demo" && n%3 == 0 {
						size = .020 + .014*sub.draw(1, n, 6)
					}
					flowers[tone] = gardenFlower(flowers[tone], bud.Add(offset), normal, size, 5, angle)
				}
			}
		}
	}
	plant.parts = append(plant.parts, part{shape: wood, space: maths.Local(), of: cherryBark})
	for i, shapes := range flowers {
		if len(shapes) > 0 {
			var shape form = gardenSkin(shapes)
			if far {
				shape = blossomMass(shapes)
			}
			plant.parts = append(plant.parts, part{shape: shape, space: maths.Local(), of: cherryWhite + slot(i)})
		}
	}
	return plant, nil
}

func bloomColour(draw float64) int {
	switch {
	case draw < .64:
		return 0
	case draw < .94:
		return 1
	default:
		return 2
	}
}

type blossomMass surface

func (mass blossomMass) skin(cut) surface               { return surface(mass) }
func (blossomMass) normals(skin surface) [][3]maths.Vec { return geometry.Creased(skin) }

type woodJoint struct {
	centre maths.Vec
	radius float64
}

// A shared ring through each bend keeps the bark continuous when the
// stem's direction changes. Carry the radial frame along the stem so
// corresponding vertices stay on the same side of the branch.
func cherryBough(sides int, joints ...woodJoint) alfaLoft {
	rings := make([][]maths.Vec, len(joints))
	radial := maths.XAxis
	for i, joint := range joints {
		before := joints[max(0, i-1)].centre
		after := joints[min(len(joints)-1, i+1)].centre
		tangent := after.Sub(before).Unit()
		across := radial.Sub(tangent.Scale(radial.Dot(tangent)))
		if across.Len() < .1 {
			across = tangent.Cross(maths.ZAxis)
		}
		radial = across.Unit()
		side := tangent.Cross(radial)
		ring := make([]maths.Vec, sides)
		for j := range ring {
			angle := fullTurn * float64(j) / float64(sides)
			sine, cosine := math.Sincos(angle)
			radius := joint.radius * (1 + .034*math.Sin(3*angle+.2*float64(i)))
			ring[j] = joint.centre.Add(radial.Scale(radius * cosine)).Add(side.Scale(radius * sine))
		}
		rings[i] = ring
	}
	return alfaLoft{rings}
}

// One mesh per seed holds all bark, so a surveyed grove can share a
// small family of tree meshes and instance each tree cheaply.
type cherryWoodSkin []alfaLoft

func (wood cherryWoodSkin) skin(fine cut) surface {
	var all surface
	for _, bough := range wood {
		all = append(all, bough.skin(fine)...)
	}
	return all
}

func (cherryWoodSkin) normals(skin surface) [][3]maths.Vec {
	return geometry.Creased(skin)
}

// At the width of a projected blossom cluster, a shallow closed shell
// carries the silhouette of the spray. Close trees use the petal meshes.
func cherryCluster(dst surface, at maths.Vec, size, phase float64) surface {
	const sides = 7
	rings := make([][]maths.Vec, 3)
	for i, h := range []float64{-.61, -.06, .61} {
		ring := make([]maths.Vec, sides)
		for j := range ring {
			angle := phase + fullTurn*float64(j)/sides
			radius := size * (.83 + .17*math.Cos(3*angle))
			if i != 1 {
				radius *= .59
			}
			out := gardenDirection(angle).Scale(radius)
			ring[j] = at.Add(out).Add(maths.V(0, size*(h+.11*math.Sin(2*angle)), 0))
		}
		rings[i] = ring
	}
	return append(dst, geometry.Loft[face](rings)...)
}

func gardenDirection(angle float64) maths.Vec {
	sin, cos := math.Sincos(angle)
	return maths.V(cos, 0, sin)
}

// The petal tips form a shallow cup. The narrow waist between each pair
// of tips keeps individual flowers legible in the near tree.
func gardenFlower(dst surface, centre, normal maths.Vec, radius float64, petals int, phase float64) surface {
	u := normal.Cross(maths.YAxis)
	if u.Len() < .1 {
		u = normal.Cross(maths.XAxis)
	}
	u = u.Unit()
	v := normal.Cross(u)
	radii := [4]float64{.57, .885, 1, .885}
	n := petals * len(radii)
	rings := make([][]maths.Vec, 2)
	for i := range n {
		az := phase + fullTurn*float64(i)/float64(n)
		r := radius * radii[i%len(radii)]
		loc := centre.Add(u.Scale(r * math.Cos(az))).Add(v.Scale(r * math.Sin(az)))
		rings[0] = append(rings[0], loc.Add(normal.Scale(r*.12)))
		rings[1] = append(rings[1], loc.Add(normal.Scale(r*.12-radius*.045)))
	}
	return append(dst, geometry.Loft[face](rings)...)
}

type basinMeadow struct{}

const (
	grassBright slot = iota
	grassShade
	grassStraw
	grassLeaves
	dandelionYellow
	dandelionGold
	cloverBloom
)

func (basinMeadow) made(from seed) (good, error) {
	return basinMeadow{}.madeAt(from, "quick")
}

func (basinMeadow) madeAt(from seed, detail string) (good, error) {
	plant := good{dressed: looks{
		grassBright:     plain("cool spring grass", .101, .183, .038),
		grassShade:      plain("young meadow grass", .063, .127, .028),
		grassStraw:      plain("dry spring blades", .21, .225, .072),
		grassLeaves:     plain("dandelion leaves and stems", .077, .168, .035),
		dandelionYellow: plain("golden ray florets", .90, .56, .026),
		dandelionGold:   plain("orange disk florets", .73, .30, .016),
		cloverBloom:     plain("pale clover florets", .63, .60, .51),
	}}
	cells, width := 20, 2.4
	if detail == "demo" {
		cells = 34
	}
	if detail == "hull" {
		cells, width = 13, 5.4
	}
	spacing := width / float64(cells)
	var sides [7]surface
	for x := range cells {
		for z := range cells {
			index := x*cells + z
			centre := maths.V(spacing*(float64(x)+from.draw(0, index, 0))-width/2,
				-.056, spacing*(float64(z)+from.draw(0, index, 1))-width/2)
			angle := fullTurn * from.draw(0, index, 2)
			length := .089 + .106*from.draw(0, index, 3)
			for blade := range 4 {
				dir := gardenDirection(angle + float64(blade)*1.81)
				base := centre.Add(dir.Scale(float64(blade) * min(.019, spacing*.24)))
				edge := dir.Cross(maths.YAxis).Scale(.0041)
				mid := base.Add(dir.Scale(.026)).Add(maths.V(0, length*.64, 0))
				tip := mid.Add(dir.Scale(.044 + .050*from.draw(2, index, blade+4))).Add(maths.V(0, length*.36, 0))
				slot := min(2, int(from.draw(2, index, blade)*2.42))
				sides[slot] = grassBlade(sides[slot], base, mid, tip, edge)
			}
		}
	}
	// A low number of dispersed parent plants produces local flower patches.
	// A quarter of the tiles have no flowering plants at all.
	if detail != "hull" && from.draw(6, 0, 0) > .25 {
		count := 1 + int(6*math.Pow(from.draw(6, 0, 1), 2))
		centre := maths.V(.8*from.swing(6, 0, 2), 0, .8*from.swing(6, 0, 3))
		for i := range count {
			root := centre.Add(gardenDirection(fullTurn * from.draw(7, i, 0)).Scale(.39 * from.draw(7, i, 1)))
			head := root.Add(maths.V(.014, .116+.085*from.draw(7, i, 2), .012))
			for j := range 8 {
				out := gardenDirection(fullTurn * (float64(j) + .26*from.swing(8, i, j)) / 8)
				sides[grassLeaves] = grassBlade(sides[grassLeaves], root,
					root.Add(out.Scale(.047)).Add(maths.V(0, .028, 0)),
					root.Add(out.Scale(.105)).Add(maths.V(0, .055, 0)), out.Cross(maths.YAxis).Scale(.011))
			}
			sides[grassLeaves] = grassBlade(sides[grassLeaves], root, root.Add(head).Scale(.5), head, maths.XAxis.Scale(.0027))
			tilt := gardenDirection(fullTurn * from.draw(7, i, 3)).Scale(.45).Add(maths.YAxis).Unit()
			sides[dandelionYellow] = gardenFlower(sides[dandelionYellow], head, tilt, .023, 13, 0)
			sides[dandelionGold] = gardenFlower(sides[dandelionGold], head.Add(tilt.Scale(.003)), tilt, .010, 9, .25)
		}
	}
	if detail != "hull" && from.draw(10, 0, 0) > .58 {
		centre := maths.V(.83*from.swing(10, 0, 1), 0, .83*from.swing(10, 0, 2))
		for i := range 4 {
			root := centre.Add(gardenDirection(fullTurn * from.draw(10, i, 3)).Scale(.21 * from.draw(10, i, 4)))
			head := root.Add(maths.V(.003, .077+.04*from.draw(10, i, 5), 0))
			sides[grassLeaves] = grassBlade(sides[grassLeaves], root, root.Add(head).Scale(.5), head, maths.XAxis.Scale(.002))
			sides[cloverBloom] = gardenFlower(sides[cloverBloom], head, maths.YAxis, .011, 7, .12*float64(i))
		}
	}
	for i, shapes := range sides {
		if len(shapes) > 0 {
			plant.parts = append(plant.parts, part{shape: gardenSkin(shapes), space: maths.Local(), of: slot(i)})
		}
	}
	return plant, nil
}

func grassBlade(shapes surface, root, bend, tip, width maths.Vec) surface {
	thick := width.Scale(.21)
	up := width.Cross(tip.Sub(root)).Unit().Scale(thick.Len())
	points := func(at, edge maths.Vec) []maths.Vec {
		return []maths.Vec{at.Sub(edge), at.Add(up), at.Add(edge), at.Sub(up)}
	}
	rings := [][]maths.Vec{points(root, width), points(bend, width.Scale(.69)), points(tip, width.Scale(.07))}
	return append(shapes, geometry.Loft[face](rings)...)
}
