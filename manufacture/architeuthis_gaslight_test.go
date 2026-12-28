// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/submarines/architeuthis"
	"github.com/slayer-engine/scrith/maths"
)

// bowGas is the gaslight of both decks in the bow, and dogLift what goes from
// one to the other, whose lamp is lit too.
const (
	bowGas  = "architeuthis-bow-gas"
	dogLift = "architeuthis-dog-lift"
)

// lapHeight is a book on somebody's knees, over the sole, in metres, and
// readingLight the least that falls on it, in the kit's relative light at an
// exposure of 7.8.
const (
	lapHeight    = .62
	readingLight = .15
)

// litRoom is a room's lamps and where its nought is.
type litRoom struct {
	at    maths.Vec
	lamps []vehicleLamp
}

// bowLamps are the lamps of everything in the bow, but not of the rooms whose
// names have without in them.
func bowLamps(t *testing.T, without string) []litRoom {
	t.Helper()
	rooms, err := architeuthis.Rooms()
	if err != nil {
		t.Fatal(err)
	}
	var lit []litRoom
	for _, room := range rooms {
		bow := room.Kind == forwardDeck || room.Kind == bowGas ||
			room.Kind == dogLift || strings.HasPrefix(room.Kind, lowerDecks)
		if bow && (without == "" || !strings.Contains(room.Kind, without)) {
			lit = append(lit, litRoom{vehicleVec(room.At),
				roomProfile(t, room.Kind).lamps})
		}
	}
	return lit
}

// fallsOn is the light that reaches a level page at a place in the ship, with
// nothing in its way.
func fallsOn(rooms []litRoom, page maths.Vec) float64 {
	light := 0.0
	for _, room := range rooms {
		for _, lamp := range room.lamps {
			if lamp.Mount != "" {
				continue
			}
			ray := page.Sub(room.at.Add(vehicleVec(lamp.At)))
			far := ray.Len()
			share := max(0, -ray.Y/far)
			if aim := vehicleVec(lamp.Aim); lamp.Arc > 0 && aim.Len() > 0 {
				off := math.Acos(ray.Dot(aim)/far/aim.Len()) / maths.Degree
				over := (off - lamp.Arc/2) / max(lamp.Soft, 1)
				share *= min(1, max(0, 1-over))
			}
			light += share * lamp.Strength / (far * far)
		}
	}
	return light
}

// bowSeats are where somebody sits with a book in the bow, in the ship.
func bowSeats(t *testing.T) []maths.Vec {
	t.Helper()
	var seats []maths.Vec
	for _, room := range bowRooms(t) {
		if room.Kind == forwardSettee {
			seats = append(seats, vehicleVec(room.At).Add(
				maths.V(0, lapHeight, 0)))
		}
	}
	if len(seats) != 3 {
		t.Fatalf("the bow has %d settees, want 3", len(seats))
	}
	return seats
}

// TestOneCanReadInTheBow
//
//	tests: architeuthis.Rooms, vehicleProfileOf
//	behaviour: with the gas lit there is light enough for a book on every
//	  settee of the upper deck, and both decks' lamps are no more than the
//	  tracer asks one by one
//	ft:id=manufacture.architeuthis_gaslight.one_can_read
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestOneCanReadInTheBow(t *testing.T) {
	lit := bowLamps(t, "")
	for i, seat := range bowSeats(t) {
		light := fallsOn(lit, seat)
		t.Logf("settee %d: %.3f", i+1, light)
		if light < readingLight {
			t.Errorf("only %.3f falls on a book at settee %d", light, i+1)
		}
	}
	points := 0
	for _, room := range lit {
		points += lampPointsOf(room.lamps)
	}
	t.Logf("%d points of light in the bow", points)
	if points > mostLamps {
		t.Errorf("%d points of light in the bow, over %d", points, mostLamps)
	}
}

// TestWithoutTheGasOneCannot is the anti-test.
//
//	tests: fallsOn
//	behaviour: with the gas out, some settee is too dark to read on, so it is
//	  the gas that lights the deck
//	anti-test of: TestOneCanReadInTheBow
//	ft:id=manufacture.architeuthis_gaslight.without_it_one_cannot
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestWithoutTheGasOneCannot(t *testing.T) {
	lit := bowLamps(t, "bow-gas")
	if !slices.ContainsFunc(bowSeats(t), func(seat maths.Vec) bool {
		return fallsOn(lit, seat) < readingLight
	}) {
		t.Error("with the gas out one can still read at every settee")
	}
}
