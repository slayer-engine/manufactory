package assess

import (
	"context"
	"fmt"
	"slices"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
)

// CodePlateGrey is bright metal given the finish chrome, which is a grey
// gloss and mirrors no more than paint does.
const CodePlateGrey = "plate-grey"

// plateNot are words in the name of a part of a lamp, which chrome suits
// better: a bowl or a lens in plate mirrors the dark and goes black.
var plateNot = []string{"lamp", "light", "lens", "bowl", "reflector", "clear"}

// plateRims are parts of a lamp that are plated all the same.
var plateRims = []string{"rim", "bezel", "bar", "post", "shell", "back"}

// PlateCriterion asks a vehicle whether any part that ought to be plated is
// finish: chrome, and says so once, with the name of every one.
func PlateCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.plate",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			var first sassess.PartRef
			var names []string
			for _, ref := range subject.Parts() {
				part, known := ref.Value.(LookPart)
				name := plain(ref.Path)
				if !known || part.Finish != "chrome" || !plated(name) ||
					slices.Contains(names, name) {
					continue
				}
				if len(names) == 0 {
					first = ref
				}
				names = append(names, name)
			}
			if len(names) == 0 {
				return nil, nil
			}
			return []sassess.Finding{plateGrey(first, names)}, nil
		})
}

// plated is whether a part of this name is bright metal, and not the inside
// or the glass of a lamp.
func plated(name string) bool {
	has := func(words []string) bool {
		return slices.ContainsFunc(words, func(word string) bool {
			return strings.Contains(name, word)
		})
	}
	return !has(plateNot) || has(plateRims) && !has([]string{"lens", "bowl", "clear"})
}

// plateGrey is the finding for all of a vehicle's parts in chrome.
func plateGrey(ref sassess.PartRef, names []string) sassess.Finding {
	return sassess.Finding{Code: CodePlateGrey,
		Severity: sassess.SeverityAdvisory, PartPath: ref.Path,
		Region: regionOf(ref.Bounds),
		Measurement: sassess.Measurement{Quantity: "chrome-parts",
			Unit: "count", Measured: float64(len(names)), Limit: 0},
		Message: fmt.Sprintf("Bright parts were given the finish chrome, and "+
			"read as grey paint: that finish is a gloss and mirrors nothing. "+
			"The finish plate, which is metal, mended it. Here it is %s",
			strings.Join(names, ", ")),
		Hint: "On each of those write finish: plate, or finish: nickel on a " +
			"car older than about 1930. Leave the bowls and the glass of the " +
			"lamps as they are: in plate they mirror the dark and go black."}
}
