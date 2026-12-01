package manufacture

import (
	"github.com/janearc/slayer/maths"
)

type americanElm struct{ autumn, bare bool }

func (elm americanElm) made(from seed) (good, error) {
	return elm.madeAt(from, "quick")
}

// Open-grown American elms carry several arching limbs above a short bole.
func (elm americanElm) madeAt(from seed, detail string) (good, error) {
	object := good{dressed: looks{
		0: plain("ridged gray elm bark", .174, .154, .124),
		1: plain("spring elm leaves", .131, .301, .051),
		2: plain("new elm leaves", .177, .356, .083),
		3: plain("dark elm leaves", .083, .213, .038),
	}}
	if elm.autumn {
		object.dressed[1] = plain("golden elm leaves", .64, .423, .065)
		object.dressed[2] = plain("copper red elm leaves", .52, .119, .038)
		object.dressed[3] = plain("russet elm leaves", .30, .138, .045)
	}
	var wood cherryWoodSkin
	add := func(sides int, path woodPath) {
		wood = append(wood, curvedCherryBough(sides, .35, path))
	}
	height := 12.4 + 3.5*from.draw(0, 0, 0)
	reach := height * (.62 + .083*from.draw(0, 0, 1))
	lean := maths.V(.6*from.swing(0, 0, 2), 0, .6*from.swing(0, 0, 3))
	bole := woodPath{
		{maths.V(0, -.17, 0), .72},
		{maths.V(0, .54, 0).Add(lean.Scale(.05)), .55},
		{maths.V(0, 2.75, 0).Add(lean.Scale(.58)), .435},
		{maths.V(0, 4.46, 0).Add(lean), .265},
		{maths.V(0, 6.15, 0).Add(lean.Scale(1.38)), .091},
	}
	add(15, bole)
	var leaves [3]surface
	branches, leafCount := 10, 43
	if detail == "hull" {
		branches, leafCount = 6, 26
	}
	for limb := range branches {
		pick := from.sprout(1, limb)
		root := bole.at(1+limb%3, .54+.40*pick.draw(0, 0, 0))
		angle := float64(limb)*2.39996 + .32*pick.swing(0, 0, 1)
		out := gardenDirection(angle)
		side := out.Cross(maths.YAxis).Scale(pick.swing(0, 0, 2))
		length := reach * (1.08 - .14*float64(limb%3) - .24*pick.draw(0, 0, 3))
		rise := (height - root.centre.Y) * (.62 + .28*pick.draw(0, 0, 4))
		at := func(x, y, z float64) maths.Vec {
			return root.centre.Add(out.Scale(x * length)).Add(side.Scale(z)).Add(maths.YAxis.Scale(y * rise))
		}
		radius := root.radius * .57
		scaffold := woodPath{
			{root.centre, radius}, {at(.19, .37, .12), radius * .77},
			{at(.46, .68, .67), radius * .49}, {at(.74, .87, .48), radius * .26},
			{at(1, .85, -.23), radius * .077},
		}
		add(11, scaffold)
		for lateral := range 9 {
			branch := pick.sprout(2, lateral)
			root := scaffold.at(lateral/3, .54+.17*float64(lateral%3))
			sign := float64(2*(lateral%2) - 1)
			swing := gardenDirection(angle + sign*(.48+.79*branch.draw(0, 0, 0)))
			run := swing.Scale(1.1 + .95*branch.draw(0, 0, 1))
			penultimate := root.centre.Add(run.Scale(.54)).Add(maths.YAxis.Scale(.54 + .73*branch.draw(0, 0, 2)))
			tip := root.centre.Add(run).Add(maths.YAxis.Scale(.75 + 1.18*branch.draw(0, 0, 3)))
			twig := woodPath{{root.centre, root.radius * .56}, {penultimate, .013}, {tip, .0031}}
			add(7, twig)
			for spray := range 10 {
				leafSeed := branch.sprout(3, spray)
				base := twig.at(spray/5, .13+.18*float64(spray%5)).centre
				aim := gardenDirection(angle + float64(spray)*2.39996).Scale(.42 + .56*leafSeed.draw(0, 0, 0))
				end := base.Add(aim).Add(maths.YAxis.Scale(.42 * leafSeed.swing(0, 0, 1)))
				add(4, woodPath{{base, .0030}, {end, .0008}})
				if elm.bare {
					continue
				}
				for leaf := range leafCount {
					spin := angle + float64(leaf)*2.39996 + .36*leafSeed.swing(1, leaf, 0)
					dir := gardenDirection(spin)
					share := (float64(leaf) + .36*leafSeed.draw(1, leaf, 1)) / float64(leafCount)
					root := base.Add(end.Sub(base).Scale(share)).Add(dir.Scale(.16 + .39*leafSeed.draw(1, leaf, 2))).
						Add(maths.YAxis.Scale(.48 * leafSeed.swing(1, leaf, 3)))
					length := .136 + .016*leafSeed.draw(1, leaf, 4)
					forward := dir.Add(maths.YAxis.Scale(.67 * leafSeed.swing(1, leaf, 5))).Unit()
					tone := leafSeed.draw(1, leaf, 6)
					role := int(tone * 3)
					if elm.autumn {
						role = int(tone * 1.55)
						if tone >= .86 {
							role = 2
						}
					}
					leaves[role] = elmLeaf(leaves[role], root, forward, length)
				}
			}
		}
	}
	object.parts = append(object.parts, part{shape: wood, space: maths.Local(), of: 0})
	for i, skin := range leaves {
		if len(skin) > 0 {
			object.parts = append(object.parts, part{shape: gardenSkin(skin), space: maths.Local(), of: slot(i + 1)})
		}
	}
	return object, nil
}

// Elm leaves are pointed, subtly cupped, and wider on one side at the base.
func elmLeaf(skin surface, root, forward maths.Vec, length float64) surface {
	edge := forward.Cross(maths.YAxis).Unit()
	up := edge.Cross(forward)
	point := func(t, breadth, lift float64) maths.Vec {
		return root.Add(forward.Scale(t * length)).Add(edge.Scale(breadth * length)).Add(up.Scale(lift * length))
	}
	tip := point(1, .024, -.11)
	ridge := point(.42, 0, .043)
	rim := [...]maths.Vec{root, point(.20, -.21, 0), point(.34, -.29, -.022),
		point(.55, -.245, -.03), point(.72, -.17, -.06), tip, point(.75, .13, -.06),
		point(.57, .23, -.03), point(.38, .27, -.014), point(.27, .19, 0)}
	for i, vertex := range rim {
		skin = append(skin, face{ridge, vertex, rim[(i+1)%len(rim)]})
	}
	return skin
}
