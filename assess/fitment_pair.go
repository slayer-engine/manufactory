package assess

import (
	"fmt"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
)

// Placed is a whole model set down among others: its name, and its parts
// where they stand.
type Placed struct {
	Name  string
	Parts []sassess.PartRef
}

// FitmentBetween asks whether a model set down on another fits it. It is one
// finding, for the worst face, since the whole model is moved to mend it; the
// other parts that hang are named after it. Both models' parts are in the
// frame of the guest's own recipe, so that the places read as it has them.
func FitmentBetween(guest, host Placed) ([]sassess.Finding, error) {
	guests, err := guest.solids()
	if err != nil {
		return nil, err
	}
	hosts, err := host.solids()
	if err != nil {
		return nil, err
	}
	all := append(append([]*solid{}, guests...), hosts...)
	var worst *hanging
	path := ""
	var hung []string
	for _, one := range guests {
		if one.part.Glass || one.part.Meant || one.part.Works {
			continue
		}
		most := one.worstOver(hosts, all)
		if most == nil {
			continue
		}
		hung = append(hung, one.ref.Path)
		if worst == nil || most.widest*most.share > worst.widest*worst.share {
			worst, path = most, one.ref.Path
		}
	}
	if worst == nil {
		return nil, nil
	}
	found := worst.finding(guest.Name, host.Name)
	found.PartPath = path
	found.Message = fmt.Sprintf("%s is set down on %s and does not fit it: %s",
		guest.Name, host.Name, worst.trouble("its part "+path,
			worst.host.ref.Path+" of "+host.Name))
	if others := namesOnce(hung, path); len(others) > 0 {
		found.Message += ". These hang too: " + strings.Join(others, ", ")
	}
	return []sassess.Finding{found}, nil
}

// solids readies a model's parts.
func (placed Placed) solids() ([]*solid, error) {
	subject, err := SubjectFromParts(placed.Name, placed.Parts)
	if err != nil {
		return nil, err
	}
	return solidsOf(subject), nil
}

// namesOnce is each name but one, its copies counted: rib, 7 of them.
func namesOnce(paths []string, but string) []string {
	var names []string
	count := map[string]int{}
	for _, path := range paths {
		if path == but {
			continue
		}
		name := plain(path)
		if count[name] == 0 {
			names = append(names, name)
		}
		count[name]++
	}
	for i, name := range names {
		if count[name] > 1 {
			names[i] = fmt.Sprintf("%s, %d of them", name, count[name])
		}
	}
	return names
}
