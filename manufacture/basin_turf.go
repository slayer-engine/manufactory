package manufacture

import "github.com/janearc/slayer/maths"

// FineTurfKind is the stock patch aligned to the local ground surface.
const FineTurfKind = "basin-fine-turf"

type basinFineTurf struct{}

func (basinFineTurf) made(from seed) (good, error) {
	return fineBasinTurf(good{dressed: basinGrassColours()}, from), nil
}

func basinGrassColours() looks {
	return looks{
		grassBright: plain("cool spring grass", .101, .183, .038),
		grassShade:  plain("young meadow grass", .063, .127, .028),
		grassStraw:  plain("dry spring blades", .21, .225, .072),
	}
}

// Fine turf is a 1.2 m patch with short blades distributed across the
// whole surface. Each cell has two independent roots and orientations.
func fineBasinTurf(plant good, from seed) good {
	const (
		cells = 48
		width = 1.2
		step  = width / cells
	)
	var grass [3]surface
	for x := range cells {
		for z := range cells {
			index := x*cells + z
			for blade := range 2 {
				n := 2*index + blade
				root := maths.V((float64(x)+from.draw(1, n, 0))*step-width/2,
					-.015, (float64(z)+from.draw(1, n, 1))*step-width/2)
				dir := gardenDirection(fullTurn * from.draw(1, n, 2))
				height := .030 + .040*from.draw(1, n, 3)
				reach := .014 + .034*from.draw(1, n, 4)
				across := dir.Cross(maths.YAxis).Scale(.0008 + .0013*from.draw(1, n, 5))
				bend := root.Add(dir.Scale(reach * .34)).Add(maths.YAxis.Scale(height * .72))
				tip := root.Add(dir.Scale(reach)).Add(maths.YAxis.Scale(height))
				role := min(2, int(from.draw(1, n, 6)*2.17))
				left, right := bend.Sub(across.Scale(.63)), bend.Add(across.Scale(.63))
				grass[role] = append(grass[role],
					face{root.Sub(across), root.Add(across), right},
					face{root.Sub(across), right, left},
					face{left, right, tip},
				)
			}
		}
	}
	for role, skin := range grass {
		plant.parts = append(plant.parts, part{shape: gardenSkin(skin), space: maths.Local(), of: slot(role)})
	}
	return plant
}
