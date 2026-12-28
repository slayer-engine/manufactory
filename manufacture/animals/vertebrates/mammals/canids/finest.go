package canids

import (
	"fmt"
	"math"
)

// finest is how thin a hair of a dog is ever drawn: rows of a time, in seconds,
// and a width in metres. It is no matter of the dog's but of the picture's, and
// is best about the width of a pixel where the dog is. With no rows every hair
// is as thin as it is.
type finest [][2]float64

// widest is the most metres a hair may be asked to be drawn wide; chosen. A
// pixel that wide has a whole dog in ten of them, and wants no hairs.
const widest = .03

// checked is why hairs cannot be drawn so, or nil.
func (rows finest) checked() error {
	last := math.Inf(-1)
	for _, row := range rows {
		if !(row[0] > last) || math.IsInf(row[0], 1) {
			return fmt.Errorf("finest: %g s is not after the row before it", row[0])
		}
		if !(row[1] > 0 && row[1] <= widest) {
			return fmt.Errorf("finest: a hair %g m wide, and the most is %g",
				row[1], widest)
		}
		last = row[0]
	}
	return nil
}

// at is the width at a time: even between two rows, and before the first and
// after the last as they have it.
func (rows finest) at(seconds float64) float64 {
	if len(rows) == 0 {
		return 0
	}
	before := rows[0]
	for _, row := range rows {
		if seconds < row[0] {
			if row == before {
				return row[1]
			}
			along := (seconds - before[0]) / (row[0] - before[0])
			return before[1] + (row[1]-before[1])*along
		}
		before = row
	}
	return before[1]
}

// nearest is the least of the widths, as when the dog is nearest. Which hairs she
// has is settled by it, once, and those of her ears and lids are that wide always.
func (rows finest) nearest() float64 {
	if len(rows) == 0 {
		return 0
	}
	least := rows[0][1]
	for _, row := range rows {
		least = min(least, row[1])
	}
	return least
}
