package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/gadgets/assembly"
	yaml "gopkg.in/yaml.v3"
)

// MaxRotaryStudyRotors keeps each visible module legible in the studio view.
const MaxRotaryStudyRotors = 36

const (
	rotaryStudyDrive = "display-drive"
	rotaryStudyPitch = .36
	rotaryStudyBank  = .35
)

// BuildRotaryStudy encodes a banked cutaway using native Wankel display
// housings, rotors and eccentric joints. The shared drive is illustrative.
func BuildRotaryStudy(count int) ([]byte, error) {
	if count < 1 || count > MaxRotaryStudyRotors {
		return nil, fmt.Errorf("the rotary study supports 1 to %d rotors", MaxRotaryStudyRotors)
	}
	columns := int(math.Ceil(math.Sqrt(float64(count))))
	rows := (count + columns - 1) / columns
	parts := make([]mechanismNode, 0, count+rows+1)
	parts = append(parts, rotaryStudyBox("backplane", "dark", [3]float64{0, 0, -.115},
		[3]float64{float64(columns)*rotaryStudyPitch + .10, float64(rows)*rotaryStudyBank + .10, .075}))
	for row := range rows {
		y := (float64(rows-1)/2 - float64(row)) * rotaryStudyBank
		size := min(columns, count-row*columns)
		parts = append(parts, rotaryStudyBox(fmt.Sprintf("bank-%d-rail", row+1), "fin",
			[3]float64{0, y, -.075}, [3]float64{float64(size)*rotaryStudyPitch + .035, .074, .044}))
		for column := range size {
			index := row*columns + column
			x := (float64(column) - float64(size-1)/2) * rotaryStudyPitch
			parts = append(parts, rotaryStudyModule(index, count, x, y))
		}
	}
	return yaml.Marshal(mechanismSpec{
		Version: mechanismVersion, Name: "rotary-study",
		Title:   fmt.Sprintf("%d-rotor Wankel cutaway study", count),
		Sources: []string{"https://github.com/janearc/slayer/blob/main/manufacture/gadget_rotary_geometry.go"},
		GeometryNotes: "Banked cutaway exhibit using Slayer's native three-apex rotors and epitrochoid housings. " +
			"Phased eccentric motion is illustrative. The layout carries no clearance, coupling, combustion or operating qualification.",
		Drives: map[string]assembly.Drive{rotaryStudyDrive: {Hertz: .45}},
		Parts:  parts,
	})
}

func rotaryStudyBox(id, finish string, at, size [3]float64) mechanismNode {
	return mechanismNode{ID: id, At: at, Solid: &mechanismSolid{Kind: "box", Finish: finish, Size: size}}
}

func rotaryStudyModule(index, count int, x, y float64) mechanismNode {
	const rotorRadius, eccentric = .105, .015
	phase := 360 * float64(index) / float64(count)
	counter := -2.0 / 3
	housing := mechanismNode{ID: "housing", Solid: &mechanismSolid{
		Kind: "rotary-housing", Finish: "copper", Radius: rotorRadius + .001,
		Eccentric: eccentric, Wall: .021, Length: .078,
	}}
	seat := mechanismNode{ID: "rear-support", At: [3]float64{0, 0, -.044}, Solid: &mechanismSolid{
		Kind: "ring", Finish: "casting", Radius: .120, Bore: .046, Length: .016,
	}}
	rotor := mechanismNode{ID: "rotor", Solid: &mechanismSolid{
		Kind: "rotary-rotor", Finish: "steel", Radius: rotorRadius, Bore: .029, Length: .063,
	}}
	collar := mechanismNode{ID: "bearing-collar", At: [3]float64{0, 0, .028}, Solid: &mechanismSolid{
		Kind: "ring", Finish: "brass", Radius: .039, Bore: .029, Length: .013,
	}}
	turn := mechanismNode{ID: "rotor-turn", At: [3]float64{eccentric, 0, 0},
		Joint: &mechanismJoint{Kind: "spin", Drive: rotaryStudyDrive, Ratio: &counter, PhaseDeg: counter * phase},
		Parts: []mechanismNode{rotor, collar}}
	orbit := mechanismNode{ID: "eccentric-orbit", At: [3]float64{0, 0, .016},
		Joint: &mechanismJoint{Kind: "spin", Drive: rotaryStudyDrive, PhaseDeg: phase}, Parts: []mechanismNode{turn}}
	return mechanismNode{ID: fmt.Sprintf("module-%d", index+1), At: [3]float64{x, y, 0},
		Parts: []mechanismNode{housing, seat, orbit}}
}
