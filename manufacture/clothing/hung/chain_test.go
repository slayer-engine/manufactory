package hung_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/drape"
	"github.com/slayer-engine/manufactory/manufacture/clothing/hung"
	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
)

// chained is the wardrobe's chain of hearts, its file changed, hung from about
// where the ends of glasses are over a form's shoulders.
func chained(test *testing.T, change func(*hung.Chain)) (map[string]hung.Part, *drape.Over, maths.Vec) {
	test.Helper()
	body, over := bare(test)
	row, err := hung.Named("heart-chain")
	if err != nil {
		test.Fatal(err)
	}
	chain := *row.Chain
	hearts := *chain.Hearts
	chain.Hearts = &hearts
	change(&chain)
	root := body.Bones[measure.Trunk].To
	end := func(sign float64) hung.End {
		return hung.End{At: root.Add(maths.V(sign*.072, .150, -.012)), Way: maths.V(0, -.8, -.6), Thick: .0018}
	}
	made := map[string]hung.Part{}
	for _, part := range hung.ChainParts(&chain, body, over, [2]hung.End{end(1), end(-1)}) {
		made[part.Name] = part
	}
	return made, over, root
}

// facing is the way each heart's face is turned about the up axis, in radians.
func facing(hearts hung.Part) []float64 {
	var all []float64
	for _, one := range hearts.Each {
		all = append(all, math.Atan2(one.Orientation.Z.X, one.Orientation.Z.Z))
	}
	return all
}

// TestAChainHangsInTwoSwags
//
//	tests: ChainParts, Chained
//	behaviour: it comes down to the collarbone each side alike, goes behind the neck, and nothing is in the wearer
//	added: 2026-12-24
func TestAChainHangsInTwoSwags(test *testing.T) {
	const hair, alike = .0025, .012
	made, over, root := chained(test, func(*hung.Chain) {})
	low, behind := [2]float64{math.Inf(1), math.Inf(1)}, math.Inf(1)
	if deep := into(made["pearl"]); deep > .0006 {
		test.Errorf("a pearl is %.1f mm in another where the string turns", 1000*deep)
	}
	for _, one := range made["pearl"].Each {
		if far, _ := over.At(one.Origin); far < one.Scale-hair {
			test.Errorf("a pearl is %.1f mm in the wearer", 1000*(one.Scale-far))
		}
		side := 0
		if one.Origin.X < root.X {
			side = 1
		}
		low[side] = min(low[side], one.Origin.Y-root.Y)
		behind = min(behind, one.Origin.Z-root.Z)
	}
	if math.Abs(low[0]-low[1]) > alike || low[0] > 0 || low[0] < -.12 || behind > -.02 {
		test.Errorf("the swags come to %.3f and %.3f of the neck's root, and it goes %.3f behind", low[0], low[1], behind)
	}
	if hearts := len(made["heart"].Each); hearts != 8 {
		test.Errorf("there are %d hearts, not 8", hearts)
	}
}

// TestTheHeartsDoNotAllFaceFront
//
//	tests: ChainParts
//	behaviour: the hearts are turned on the string by different amounts, and each is the right way up
//	added: 2026-12-24
func TestTheHeartsDoNotAllFaceFront(test *testing.T) {
	made, _, _ := chained(test, func(*hung.Chain) {})
	least, most := math.Inf(1), math.Inf(-1)
	for k, turn := range facing(made["heart"]) {
		least, most = min(least, turn), max(most, turn)
		if up := made["heart"].Each[k].Orientation.Y.Y; up < 0 {
			test.Errorf("heart %d is upside down: %.2f", k, up)
		}
	}
	if most-least < .8 {
		test.Errorf("the hearts face within %.2f radians of each other", most-least)
	}
}

// TestAChainTooShortIsNotAtTheCollarbone
//
//	tests: ChainParts
//	behaviour: a string a third shorter hangs well over where the usual one comes to
//	anti-test of: TestAChainHangsInTwoSwags
//	added: 2026-12-24
func TestAChainTooShortIsNotAtTheCollarbone(test *testing.T) {
	lowest := func(part hung.Part) float64 {
		low := math.Inf(1)
		for _, one := range part.Each {
			low = min(low, one.Origin.Y)
		}
		return low
	}
	usual, _, _ := chained(test, func(*hung.Chain) {})
	short, _, _ := chained(test, func(row *hung.Chain) { row.Long *= .67 })
	if lowest(short["pearl"]) < lowest(usual["pearl"])+.02 {
		test.Errorf("a short chain comes to %.3f and the usual one to %.3f", lowest(short["pearl"]), lowest(usual["pearl"]))
	}
}

// TestAPearlIsOneOpaqueBallWithLustre
//
//	tests: Things, Chained
//	behaviour: chain parts are opaque and pearls reflect more red than green, both above the paint
//	added: 2026-12-24
func TestAPearlIsOneOpaqueBallWithLustre(test *testing.T) {
	const paint = .044 // what a plain gloss of its index throws back face on
	body, over := bare(test)
	root := body.Bones[measure.Trunk].To
	end := func(sign float64) hung.End {
		return hung.End{At: root.Add(maths.V(sign*.072, .150, -.012)), Way: maths.V(0, -.8, -.6), Thick: .0018}
	}
	things, err := hung.Chained("heart-chain", body, over, [2]hung.End{end(1), end(-1)})
	if err != nil {
		test.Fatal(err)
	}
	pearls := 0
	for _, one := range things {
		stuff := one.Material
		if stuff.Through > 0 {
			test.Fatalf("%s lets light through", stuff.Name)
		}
		if stuff.Name != "heart-chain pearl" {
			continue
		}
		pearls++
		if back := stuff.Reflects(1); back.G <= paint || back.R <= back.G {
			test.Fatalf("a pearl throws back %.3v face on", back)
		}
	}
	if pearls < 80 {
		test.Errorf("there are %d pearls", pearls)
	}
}

// TestAHeartIsClosedAndPlump
//
//	tests: ChainParts
//	behaviour: a heart is a closed solid about as wide as its file says, and thick for its width
//	added: 2026-12-24
func TestAHeartIsClosedAndPlump(test *testing.T) {
	const wide = .0105
	made, _, _ := chained(test, func(*hung.Chain) {})
	var low, high maths.Vec
	for _, at := range made["heart"].Shape.Points {
		low = maths.V(min(low.X, at.X), min(low.Y, at.Y), min(low.Z, at.Z))
		high = maths.V(max(high.X, at.X), max(high.Y, at.Y), max(high.Z, at.Z))
	}
	if across := high.X - low.X; math.Abs(across-wide) > .1*wide {
		test.Errorf("a heart is %.1f mm wide", 1000*across)
	}
	if deep := high.Z - low.Z; deep < .5*wide || deep > .9*wide {
		test.Errorf("a heart is %.1f mm thick", 1000*deep)
	}
}
