package manufacture

import (
	"fmt"
	"slices"
	"time"

	"github.com/janearc/slayer/gadgets/assembly"
	yaml "gopkg.in/yaml.v3"
)

// TurbineExhibit describes the visible rows on a slow-turning display shaft.
type TurbineExhibit struct {
	RotorBlades  []int  `json:"rotor_blades"`
	StatorVanes  []int  `json:"stator_vanes"`
	Finish       string `json:"finish"`
	RowSpacingMM int    `json:"row_spacing_mm"`
}

// Mechanism builds and checks a new gadget-assembly/v1 exhibit.
func (d TurbineExhibit) Mechanism() ([]byte, error) {
	if len(d.RotorBlades) < 1 || len(d.RotorBlades) > 4 || len(d.StatorVanes) != len(d.RotorBlades) {
		return nil, fmt.Errorf("choose 1 to 4 stages and give each one a rotor blade count and a stator vane count")
	}
	for _, row := range [][]int{d.RotorBlades, d.StatorVanes} {
		for _, count := range row {
			if count < 5 || count > 32 {
				return nil, fmt.Errorf("choose 5 to 32 visible blades or vanes for each row")
			}
		}
	}
	if !slices.Contains([]string{"copper", "steel", "fin"}, d.Finish) || d.RowSpacingMM < 120 || d.RowSpacingMM > 300 {
		return nil, fmt.Errorf("choose copper, steel, or fin and a stage spacing of 120 to 300 millimetres")
	}
	spec := mechanismSpec{
		Version: mechanismVersion, Name: "studio-turbine", Title: "Turbine inspection exhibit",
		Sources:       []string{"https://github.com/janearc/slayer"},
		GeometryNotes: "Original display proportions. Separate stationary vane rows and exposed rotor rows share an axis. The shaft turns slowly for inspection.",
		Drives:        map[string]assembly.Drive{"inspection": {Hertz: 0.25}},
	}
	spacing := float64(d.RowSpacingMM) / 1000
	length := spacing * float64(len(d.RotorBlades))
	ratio := 1.0
	rotor := mechanismNode{ID: "rotor", Joint: &mechanismJoint{Kind: "spin", Drive: "inspection", Ratio: &ratio},
		Parts: []mechanismNode{{ID: "shaft", Solid: &mechanismSolid{Kind: "cylinder", Finish: "steel", Radius: 0.061, Length: length + 0.20}}}}
	stator := mechanismNode{ID: "stator", Spread: [3]float64{0, 0.24, 0}}
	for i, blades := range d.RotorBlades {
		z := -length/2 + (float64(i)+0.25)*spacing
		hub := mechanismNode{ID: "hub", Solid: &mechanismSolid{Kind: "cylinder", Finish: "steel", Radius: 0.125, Length: 0.05}}
		row := mechanismNode{ID: fmt.Sprintf("stage-%d", i+1), At: [3]float64{0, 0, z},
			Parts: []mechanismNode{hub, turbineExhibitRow("blade", blades, d.Finish, 19)}}
		rotor.Parts = append(rotor.Parts, row)
		ring := mechanismNode{ID: "carrier", Solid: &mechanismSolid{Kind: "ring", Finish: "casting",
			Radius: 0.347, Bore: 0.321, Length: 0.040}}
		stator.Parts = append(stator.Parts, mechanismNode{ID: row.ID, At: [3]float64{0, 0, z + spacing/2},
			Parts: []mechanismNode{ring, turbineExhibitRow("vane", d.StatorVanes[i], "dark", -21)}})
	}
	spec.Parts = []mechanismNode{rotor, stator}
	raw, err := yaml.Marshal(spec)
	if err == nil {
		err = d.checkPose(raw)
	}
	return raw, err
}

func turbineExhibitRow(id string, count int, finish string, pitch float64) mechanismNode {
	return mechanismNode{ID: id, At: [3]float64{0, 0.218, 0}, Rotate: [3]float64{0, pitch, 0},
		Repeat: &mechanismRepeat{Count: count, TurnDeg: 360 / float64(count)},
		Solid:  &mechanismSolid{Kind: "blade", Finish: finish, Size: [3]float64{0.032, 0.212, 0.044}, Taper: 0.70}}
}

// Check every requested blade by its solved identity at two inspection poses.
func (d TurbineExhibit) checkPose(raw []byte) error {
	kind, err := ReadGadgetAssembly("engine.mechanism.yaml", raw, "assembled")
	if err != nil {
		return err
	}
	provider, err := GadgetAssemblyProvider(kind)
	if err != nil {
		return err
	}
	start, err := provider.PoseAt(0)
	if err != nil {
		return err
	}
	turn, err := provider.PoseAt(time.Second)
	if err != nil {
		return err
	}
	poses := func(solved assembly.SolvedPose) map[string]assembly.PosedPart {
		result := make(map[string]assembly.PosedPart, len(solved.Parts))
		for _, part := range solved.Parts {
			result[part.MeshID] = part
		}
		return result
	}
	first, next := poses(start), poses(turn)
	for _, row := range []struct {
		parent, leaf string
		counts       []int
		turns        bool
	}{{"rotor", "blade", d.RotorBlades, true}, {"stator", "vane", d.StatorVanes, false}} {
		for i, count := range row.counts {
			for j := range count {
				id := fmt.Sprintf("%s/stage-%d/%s-%d", row.parent, i+1, row.leaf, j+1)
				before, ok := first[id]
				after, found := next[id]
				if !ok || !found || (before.Pose.Origin != after.Pose.Origin) != row.turns {
					return fmt.Errorf("unexpected solved inspection motion for %s", id)
				}
			}
		}
	}
	return nil
}
