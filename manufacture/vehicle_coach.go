package manufacture

import (
	"context"
	"strings"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/assess/coach"
	"github.com/slayer-engine/scrith/maths"
)

// CoachVehicle says to the author of a car's file, or a sailboat's, where they
// are and what to do next. The file may be empty, or hold a name and nothing
// else. A file that cannot be read or built is not an error here: that is what
// they are told.
func CoachVehicle(ctx context.Context, file string, raw []byte) (string,
	error) {
	if boat := coachedSailboat(raw); boat != nil {
		return coachSailboat(ctx, file, raw, boat)
	}
	draft, err := coach.Read(raw)
	if err != nil {
		return "The file cannot be read. Mend this first, and run again:\n\n  " +
			err.Error() + "\n", nil
	}
	if len(draft.Parts) == 0 {
		return coach.Say(draft, coach.Measured{}), nil
	}
	row, err := ReadVehicleProfile(file, raw)
	if err != nil {
		return coach.Say(draft, coach.Measured{Refused: err}), nil
	}
	looks, err := VehicleLooks(row)
	if err != nil {
		return "", err
	}
	made := coach.Measured{Boxes: map[string]maths.Box{},
		Seen: massess.SeenShares(looks)}
	for _, ref := range looks {
		name, _, _ := strings.Cut(ref.Path, "#")
		if part, _ := ref.Value.(massess.LookPart); part.Glossy &&
			len(part.Deck) > 0 {
			made.Skins = append(made.Skins, part.Deck)
		}
		box, seen := made.Boxes[name]
		if !seen {
			box = ref.Bounds
		}
		made.Boxes[name] = enclosing(box, ref.Bounds)
	}
	report, err := AssessVehicle(ctx, row, massess.VehicleOptions{})
	if err != nil {
		return "", err
	}
	made.Findings = report.Findings()
	return coach.Say(draft, made), nil
}
