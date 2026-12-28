// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package lightrig_test

import (
	"math"
	"math/rand/v2"
	"sync"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/manufacture/lightrig"
	"github.com/slayer-engine/scrith/maths"
)

// The full-size array and its sample. Picked 2026-12-22.
const (
	// fullRows and fullColumns make 400,000 lamps at two a cell.
	fullRows, fullColumns = 400, 500
	// sampled is how many seeded lamps are read besides the ends.
	sampled = 1000
	// seed picks those lamps.
	seed = 20261222
)

// expectLamp fails unless the point on a lamp, a little off its middle,
// has the light of that lamp's level.
func expectLamp(test *testing.T, board *lightrig.Board, number int) {
	test.Helper()
	rig := board.Rig()
	point := rig.Lamp(number).At.Add(maths.V(size/2, size/2, 0))
	want := board.Levels(0)[number]
	for _, shine := range []lightrig.Shine{board.Shine(0), board.Paint(0)} {
		if got := shine.At(point); math.Abs(got.R-want) > goldenNear {
			test.Fatalf("lamp %d gives %v, not %v", number, got.R, want)
		}
	}
}

// TestAPointOnALampGivesThatLampsLight
//
//	tests: Shine.At, Array.Find, List.Find
//	behaviour: the first, last and a thousand seeded lamps give their own
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.a_point_on_a_lamp_gives_that_lamps_light
//	ft:role=correctness
//	ft:inputs=seeded-rng:20261222
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPointOnALampGivesThatLampsLight(test *testing.T) {
	array := anArray(test, fullRows, fullColumns)
	loose, err := lightrig.Mirror(array, outboard)
	if err != nil {
		test.Fatal(err)
	}
	for _, rig := range []lightrig.Rig{array, loose} {
		board := boardOf(test, rig, ramp{})
		expectLamp(test, board, 0)
		expectLamp(test, board, rig.Len()-1)
		random := rand.New(rand.NewPCG(seed, seed))
		for range sampled {
			expectLamp(test, board, random.IntN(rig.Len()))
		}
	}
}

// TestAPointBetweenLampsIsDark
//
//	tests: Shine.At, Shine.Within
//	behaviour: a point out of every lamp's reach gives no light
//	anti-test of: TestAPointOnALampGivesThatLampsLight
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.a_point_between_lamps_is_dark
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPointBetweenLampsIsDark(test *testing.T) {
	array := anArray(test, 3, 3)
	loose, err := lightrig.Mirror(array,
		func(_ int, lamp lightrig.Lamp) (maths.Vec, maths.Vec) {
			return lamp.At, lamp.Facing
		})
	if err != nil {
		test.Fatal(err)
	}
	for _, rig := range []lightrig.Rig{array, loose} {
		shine := boardOf(test, rig, ramp{}).Shine(0)
		for _, point := range []maths.Vec{maths.V(aside/2, 0, 0),
			maths.V(0, pitch/2, 0), maths.V(0, 0, 2*size),
			maths.V(-pitch, 0, 0), maths.V(9*pitch, 9*pitch, 0)} {
			for _, wide := range []float64{0, pitch} {
				if got := shine.Within(point, wide); got != (maths.Light{}) {
					test.Errorf("%v, %v wide, gives %v", point, wide, got)
				}
			}
		}
		if got := boardOf(test, rig, ramp{}).Shine(1).At(maths.Vec{}); got !=
			(maths.Light{}) {
			test.Errorf("a kind the rig lacks gives %v", got)
		}
	}
}

// TestAWidePixelAveragesTheLampsAround
//
//	tests: Shine.Within
//	behaviour: a pixel wider than the rig gives the mean of its lamps
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.a_wide_pixel_averages_the_lamps_around
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWidePixelAveragesTheLampsAround(test *testing.T) {
	// Worked: eight lamps at levels 1/9 to 8/9 have the mean 0.5.
	array := anArray(test, 2, 2)
	shine := boardOf(test, array, ramp{}).Shine(0)
	for _, number := range []int{0, 7} {
		got := shine.Within(array.Lamp(number).At, 100*pitch)
		if math.Abs(got.R-0.5) > goldenNear {
			test.Errorf("wide on lamp %d is %v, not 0.5", number, got.R)
		}
	}
	for _, wide := range []float64{math.Inf(1), math.MaxFloat64} {
		if got := shine.Within(array.Lamp(0).At, wide); got.R <= 0 {
			test.Errorf("a pixel %v wide gives %v", wide, got)
		}
	}
}

// TestANarrowPixelKeepsTheLampsOwnLight
//
//	tests: Shine.Within
//	behaviour: a pixel narrower than the lamps' spacing is not averaged
//	anti-test of: TestAWidePixelAveragesTheLampsAround
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.a_narrow_pixel_keeps_the_lamps_own_light
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANarrowPixelKeepsTheLampsOwnLight(test *testing.T) {
	array := anArray(test, 2, 2)
	shine := boardOf(test, array, ramp{}).Shine(0)
	at := array.Lamp(7).At
	for _, wide := range []float64{0, size, math.NaN()} {
		if got := shine.Within(at, wide); math.Abs(got.R-8.0/9) > goldenNear {
			test.Errorf("%v wide gives %v, not the lamp's own", wide, got.R)
		}
	}
}

// TestATickedShineReadsItsOwnTimeFromManyAtOnce
//
//	tests: Shine.Tick, Shine.Within
//	behaviour: each ticked texture keeps its time under concurrent reads
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.a_ticked_shine_reads_its_own_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;race-safe
//	ft:objective=none
//	ft:no-antitest=covered-in-table
func TestATickedShineReadsItsOwnTimeFromManyAtOnce(test *testing.T) {
	array := anArray(test, 8, 8)
	board := boardOf(test, array, ramp{})
	at := array.Lamp(0).At
	var working sync.WaitGroup
	for worker := range 16 {
		working.Add(1)
		go func() {
			defer working.Done()
			seconds := worker % 4
			shine := board.Shine(0).Tick(time.Duration(seconds) * time.Second)
			want := 1.0 / float64(array.Len()+1) / float64(1+seconds)
			for range 100 {
				shine.(lightrig.Shine).Within(at, 100*pitch)
				if got := shine.At(at); math.Abs(got.R-want) > goldenNear {
					test.Errorf("at %ds got %v, not %v", seconds, got.R, want)
					return
				}
			}
		}()
	}
	working.Wait()
}
