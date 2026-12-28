// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package branching

import (
	"errors"
	"math"
	"testing"

	"github.com/janearc/celestial/measure"
)

// TestHabitRejectsInvalidBranchChoices
//
//	tests: Habit.Sound
//	behaviour: a habit with a bad turn, top, fewest, reach or own share is refused
//	ft:id=manufacture.habit.habit_rejects_invalid_branch_choices
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestHabitRejectsInvalidBranchChoices(t *testing.T) {
	good := Habit{Turn: measure.Radians(1), Start: .1, Top: .9, Fewest: 1,
		Reach: .5, Girth: .2, Low: measure.Degrees(90)}
	if err := good.Sound(); err != nil {
		t.Fatal(err)
	}
	for name, spoil := range map[string]func(*Habit){
		"turn":   func(h *Habit) { h.Turn = measure.Radians(math.NaN()) },
		"top":    func(h *Habit) { h.Top = h.Start },
		"fewest": func(h *Habit) { h.Fewest = 0 },
		"reach":  func(h *Habit) { h.Reach = 0 },
		"own":    func(h *Habit) { h.Own = math.Inf(1) },
	} {
		t.Run(name, func(t *testing.T) {
			broken := good
			spoil(&broken)
			if err := broken.Sound(); !errors.Is(err, ErrHabit) {
				t.Fatalf("accepted invalid habit: %v", err)
			}
		})
	}
}
