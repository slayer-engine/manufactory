package assess

import (
	"slices"

	sassess "github.com/slayer-engine/scrith/assess"
)

// SeenShares is how much of a model's outline each of its parts is, looked at
// from the side, the front, the rear and the top: by the side, and then by the
// part's name. What is hidden behind another part is not counted.
//
// Clear glass hides nothing, so it is looked at on its own: a pane has the
// share it would have if nobody could see through it.
func SeenShares(refs []sassess.PartRef) map[string]map[string]float64 {
	var parts []LookPart
	var names []string
	var clear []bool
	for _, ref := range refs {
		if part, known := ref.Value.(LookPart); known {
			parts = append(parts, part)
			names = append(names, plain(ref.Path))
			clear = append(clear, part.Clear)
		}
	}
	made := map[string]map[string]float64{}
	subject, err := SubjectFromParts("model", refs)
	if err != nil || len(parts) == 0 {
		return made // there is nothing to look at
	}
	box := subject.Bounds()
	count := func(one look, glass bool) {
		held, all := map[int]int{}, 0
		for _, cell := range one.cells {
			if cell.part >= 0 {
				held[cell.part]++
				all++
			}
		}
		if made[one.name] == nil {
			made[one.name] = map[string]float64{}
		}
		for part, cells := range held {
			if clear[part] == glass {
				made[one.name][names[part]] += float64(cells) / float64(all)
			}
		}
	}
	for _, one := range looks(parts, box) {
		count(one, false)
	}
	if !slices.Contains(clear, true) {
		return made
	}
	for i := range parts {
		parts[i].Clear = false
	}
	for _, one := range looks(parts, box) {
		count(one, true)
	}
	return made
}
