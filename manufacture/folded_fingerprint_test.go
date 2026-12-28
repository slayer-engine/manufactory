package manufacture

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// foldedPrint is one kind as the fold must leave it: at every detail its
// made surfaces, lamps and bounds, and for a vehicle file its placed
// parts, paint, power units, bays and the installed assembly. The one
// renamed part is read by the name it keeps.
func foldedPrint(t *testing.T, row Kind) string {
	t.Helper()
	var said strings.Builder
	for _, detail := range Complexities() {
		made, err := MakeWithComplexity(row, sow(5), detail)
		if err != nil {
			fmt.Fprintf(&said, "%s refused %v\n", detail, err)
			continue
		}
		fmt.Fprintf(&said, "%s %s %v\n", detail, referenceDigest(t, made),
			lampNames(made))
	}
	profile, err := vehicleProfileOf(row)
	if err != nil {
		t.Fatal(err)
	}
	printProfile(t, &said, profile)
	if len(profile.bays) > 0 {
		printInstalled(t, &said, row)
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(said.String())))
}

// printProfile writes what a vehicle file placed, in order.
func printProfile(t *testing.T, said *strings.Builder,
	profile vehicleProfile) {
	t.Helper()
	fmt.Fprintln(said, profile.bounds, profile.paint, profile.trim,
		profile.powerUnits)
	for _, part := range profile.parts {
		spec, err := yaml.Marshal(part.spec)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintln(said, strings.ReplaceAll(string(spec),
			"surfaces/swing-wing-swept", "surfaces/swing-wing"),
			part.hand, part.finish, part.frame)
	}
	for _, bay := range profile.bays {
		report, err := json.Marshal(bay.report)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintln(said, string(report), bay.frame, bay.guest, bay.wall)
	}
}

// printInstalled writes the vehicle with its power units installed.
func printInstalled(t *testing.T, said *strings.Builder, row Kind) {
	t.Helper()
	installed, err := VehicleAssembly(row)
	if err != nil {
		t.Fatal(err)
	}
	made, err := Make(installed, Sow(5))
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(said, referenceDigest(t, made))
}
