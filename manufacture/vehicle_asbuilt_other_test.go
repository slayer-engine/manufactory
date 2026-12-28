//go:build !arm64

package manufacture

import "testing"

// asItWas has nothing to hold a vehicle to here: the record is of the bits that
// an arm64 processor gives.
func asItWas(*testing.T, string, Kind, good) {}
