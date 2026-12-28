package manufacture_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/manufactory/manufacture"
)

// A name says what to make, and a number says which one. The same two make the same boat
// on every machine, down to the rivets. Another number is another boat.
func ExampleMake() {
	kind, err := manufacture.KindNamed("fishing-boat")
	if err != nil {
		log.Fatal(err)
	}
	for _, number := range []uint64{7, 7, 8} {
		boat, err := manufacture.Make(kind, manufacture.Sow(number))
		if err != nil {
			log.Fatal(err)
		}
		box := boat.Bounds()
		fmt.Printf("boat %d is %.1f metres long, in %d parts\n",
			number, box.Max.Z-box.Min.Z, boat.PartCount())
	}
	// Output:
	// boat 7 is 24.9 metres long, in 354 parts
	// boat 7 is 24.9 metres long, in 354 parts
	// boat 8 is 18.2 metres long, in 335 parts
}
