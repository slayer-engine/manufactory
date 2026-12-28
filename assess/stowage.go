package assess

import (
	"fmt"

	sassess "github.com/slayer-engine/scrith/assess"
)

// CodeStowedInto is a thing put aboard that goes into what is round it: a car
// with its wing through a column.
const CodeStowedInto = "stowed-into"

// The limits of the check, picked 2026-12-24.
const (
	// stowSkin is how far under a skin a place must be to be in the part. A
	// tyre touches the deck it stands on, and is not in it.
	stowSkin = .004
	// stowPlaces is about how many places on a part are asked about.
	stowPlaces = 1500
	// stowEach is the most of them on any one face.
	stowEach = 60
	// stowMost is how many of them may be in something.
	stowMost = 2
)

// StowedInto asks whether a whole model, set down in another, goes through any
// part of it. It is one finding for each of the guest's parts that does, for
// the part of the host's that it is most in.
func StowedInto(guest, host Placed) ([]sassess.Finding, error) {
	guests, err := guest.solids()
	if err != nil {
		return nil, err
	}
	hosts, err := host.solids()
	if err != nil {
		return nil, err
	}
	var found []sassess.Finding
	for _, one := range guests {
		var worst *solid
		most := stowMost
		for _, other := range hosts {
			if apart(one.box, other.box) > 0 {
				continue
			}
			if met := one.into(other) + other.into(one); met > most {
				most, worst = met, other
			}
		}
		if worst == nil {
			continue
		}
		found = append(found, sassess.Finding{Code: CodeStowedInto,
			Severity: sassess.SeverityViolation, PartPath: one.ref.Path,
			Region: regionOf(one.box),
			Measurement: sassess.Measurement{Quantity: "places-inside",
				Unit: "count", Measured: float64(most), Limit: stowMost},
			Message: fmt.Sprintf("%s's %s goes into %s of %s", guest.Name,
				one.ref.Path, worst.ref.Path, host.Name),
			Hint: "move the one or the other until there is air between them; " +
				"a thing stands on its deck and touches nothing else."})
	}
	return found, nil
}

// into is how many places just under a part's skin are in another part.
func (one *solid) into(other *solid) int {
	met := 0
	count := len(one.part.Faces)
	every := count/stowPlaces + 1
	each := max(1, min(stowEach, stowPlaces/max(count, 1)))
	for i := 0; i < count; i += every {
		face := one.part.Faces[i]
		out := face[1].Sub(face[0]).Cross(face[2].Sub(face[0]))
		if out.Len() == 0 {
			continue
		}
		sunk := out.Unit().Scale(stowSkin)
		for k := range each {
			if other.walled(within(face, i+k).Sub(sunk)) {
				met++
			}
		}
	}
	return met
}
