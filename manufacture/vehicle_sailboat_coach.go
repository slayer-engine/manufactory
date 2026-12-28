package manufacture

import (
	"context"
	"errors"
	"fmt"
	"strings"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/sailing"
	"gopkg.in/yaml.v3"
)

// What the author of a sailboat is told, as the author of a car is: what she
// came to, what is wrong, and what they might say next.

// coachNext is how many numbers not yet said are offered at a time, and
// coachWrong how many faults.
const coachNext, coachWrong = 3, 3

// coachedSailboat is what a file says of a sailboat, or nil where it makes none.
// A key that is not known is left for the reader of whole vehicles to refuse.
func coachedSailboat(raw []byte) *sailing.Boat {
	var file struct {
		Sailboat *sailing.Boat `yaml:"sailboat"`
	}
	if err := yaml.Unmarshal(raw, &file); err != nil {
		return nil
	}
	return file.Sailboat
}

// coachSailboat says to the author of a sailboat where they are.
func coachSailboat(ctx context.Context, file string, raw []byte,
	boat *sailing.Boat) (string, error) {
	row, err := ReadVehicleProfile(file, raw)
	if err != nil {
		return "She cannot be built as she is written. Mend this, and run " +
			"again:\n\n  " + err.Error() + "\n", nil
	}
	report, err := AssessVehicle(ctx, row, massess.VehicleOptions{})
	if err != nil {
		return "", err
	}
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return "", err
	}
	var said strings.Builder
	said.WriteString("She is a whole boat. " +
		strings.Join(profile.notes, "\n") + ".\n")
	findings := report.Findings()
	for i, one := range findings {
		if i == coachWrong {
			fmt.Fprintf(&said, "\n%d more wait until these are done.\n",
				len(findings)-coachWrong)
			break
		}
		fmt.Fprintf(&said, "\n- %s\n", one.Message)
	}
	next, err := sailboatNext(boat)
	return said.String() + next, err
}

// sailboatNext is the first few numbers that are still the class's, each with
// what it is, what it means and how far it goes.
func sailboatNext(boat *sailing.Boat) (string, error) {
	class, err := sailing.ClassNamed(boat.Class)
	hull, drawn := sailing.Draw(*boat)
	if err := errors.Join(err, drawn); err != nil {
		return "", err
	}
	var next strings.Builder
	offered := 0
	for _, name := range sailing.Order() {
		if boat.Says(name) || offered == coachNext {
			continue
		}
		if offered == 0 {
			next.WriteString("\nTo make her your own, say one of these " +
				"under sailboat, and look again:\n\n")
		}
		number := class.Numbers[name]
		fmt.Fprintf(&next, "  %s: %.4g   # %s; %g to %g %s\n", name,
			hull.Of(name), number.Says, number.Least, number.Most, number.Unit)
		offered++
	}
	return next.String(), nil
}
