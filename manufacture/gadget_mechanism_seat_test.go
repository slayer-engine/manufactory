package manufacture

import (
	"math"
	"testing"
)

// seatedProfile is a case, a stator ring hung inside it and a flange
// hidden in its bore, with the seats that mend both.
const seatedProfile = `version: gadget-assembly/v1
name: seated
title: Seated
sources: ["https://nowhere.invalid/x"]
geometry-notes: test
seats:
  - {ring: stator, in: shell, closed: true}
  - {ring: flange, on: shell}
  - {ring: join, around: shell}
parts:
  - {id: shell, solid: {kind: ring, finish: casting, radius: 1.0, bore: 0.9, length: 2}}
  - {id: stator, solid: {kind: ring, finish: fin, radius: 0.8, bore: 0.7, length: 0.1, sweep-deg: 260}}
  - {id: flange, at: [0, 0, 0.5], solid: {kind: ring, finish: steel, radius: 0.85, bore: 0.8, length: 0.1}}
  - {id: join, at: [0, 0, 1], solid: {kind: ring, finish: steel, radius: 1.3, bore: 1.2, length: 0.1}}
`

// seatedSolids are the profile's solids by path.
func seatedSolids(t *testing.T, raw string) map[string]mechanismSolid {
	t.Helper()
	spec, err := readMechanism([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	view, err := mechanismSelection(spec, "assembled")
	if err != nil {
		t.Fatal(err)
	}
	solids := map[string]mechanismSolid{}
	for _, part := range view.parts {
		solids[part.path] = part.solid
	}
	return solids
}

// TestSeatsReachTheirCase checks each way of seating a ring.
//
//	tests: mechanismSelection, seatRings
//	behaviour: a ring seated in, on or around a case is sized to reach it
//	added: 2026-12-22
func TestSeatsReachTheirCase(t *testing.T) {
	solids := seatedSolids(t, seatedProfile)
	near := func(got, want float64) bool {
		return math.Abs(got-want) < 1e-9
	}
	stator, flange := solids["stator"], solids["flange"]
	if !near(stator.Radius, .95) || !near(stator.Bore, .7) ||
		stator.SweepDeg != 0 {
		t.Errorf("stator is %+v", stator)
	}
	if !near(flange.Radius, 1.1) || !near(flange.Bore, .95) {
		t.Errorf("flange is %+v", flange)
	}
	if join := solids["join"]; !near(join.Bore, .95) ||
		!near(join.Radius, 1.3) {
		t.Errorf("join is %+v", join)
	}
}

// TestSeatsRefuseWhatTheyCannotFit checks that a mistyped seat is told.
//
//	tests: seatRings
//	behaviour: a seat with no case, two cases, a bad pattern or no such ring is refused
//	added: 2026-12-22
func TestSeatsRefuseWhatTheyCannotFit(t *testing.T) {
	for _, seats := range [][]mechanismSeat{
		{{Ring: "stator"}},
		{{Ring: "stator", In: "shell", On: "shell"}},
		{{Ring: "[", In: "shell"}},
		{{Ring: "absent", In: "shell"}},
	} {
		if seatRings(seats, nil, true) == nil {
			t.Errorf("%+v was accepted", seats)
		}
	}
}

// TestFoilIsClosedAndBlunt checks a blade's section: closed at both ends,
// its whole thickness at its widest, and no wider.
//
//	tests: foilRing, foilSection
//	behaviour: a blade section closes at nose and tail and is as wide as its full thickness
//	added: 2026-12-22
func TestFoilIsClosedAndBlunt(t *testing.T) {
	widest := 0.0
	for _, point := range foilRing(0, 1, 1) {
		widest = max(widest, math.Abs(point.X))
	}
	if foilSection(0) != 0 || foilSection(1) > 1e-9 ||
		math.Abs(widest-.5) > .002 {
		t.Errorf("nose %v tail %v half-width %v", foilSection(0),
			foilSection(1), widest)
	}
}

// TestEveryTurbineSeatsItsRings checks that every packaged profile reads
// with its libraries' seats met.
//
//	tests: mechanismProfile.load
//	behaviour: every packaged engine profile loads with the seats its libraries ask for
//	added: 2026-12-22
func TestEveryTurbineSeatsItsRings(t *testing.T) {
	for name, row := range propulsionBook() {
		if _, err := row.load(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
