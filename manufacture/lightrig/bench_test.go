// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package lightrig_test

import (
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/manufacture/lightrig"
)

// benchCells is 400,000 lamps at four a cell. Picked 2026-12-22.
const benchCells = 100_000

// BenchmarkContactsFillFourHundredThousand
//
//	tests: Contacts.Fill
//	behaviour: the time to fill a table of 400,000 lamps
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.contacts_fill_400k
//	ft:role=hot-path
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=latency
//	ft:no-antitest=benchmark
func BenchmarkContactsFillFourHundredThousand(benchmark *testing.B) {
	contacts := lightrig.Contacts{Cells: benchCells, Period: loop,
		Place: func(cell int) (float64, float64) {
			return float64(cell%400) / 400, float64(cell/400) / 250
		}}
	levels := make([]float64, benchCells*lightrig.ContactChannels)
	benchmark.ReportAllocs()
	for benchmark.Loop() {
		contacts.Fill(levels, time.Second)
	}
}

// BenchmarkShineAt
//
//	tests: Shine.At
//	behaviour: the time to find one lamp in 400,000 and read its light
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.shine_at
//	ft:role=hot-path
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=latency
//	ft:no-antitest=benchmark
func BenchmarkShineAt(benchmark *testing.B) {
	array := anArray(benchmark, fullRows, fullColumns)
	shine := boardOf(benchmark, array, ramp{}).Shine(0).Tick(0)
	at := array.Lamp(array.Len() / 2).At
	benchmark.ReportAllocs()
	for benchmark.Loop() {
		shine.At(at)
	}
}

// BenchmarkListShineAt
//
//	tests: Shine.At
//	behaviour: the same read on a loose rig's grid of cells
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.list_shine_at
//	ft:role=hot-path
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=latency
//	ft:no-antitest=benchmark
func BenchmarkListShineAt(benchmark *testing.B) {
	list, err := lightrig.Mirror(
		anArray(benchmark, fullRows, fullColumns), outboard)
	if err != nil {
		benchmark.Fatal(err)
	}
	shine := boardOf(benchmark, list, ramp{}).Shine(0).Tick(0)
	at := list.Lamp(list.Len() / 2).At
	benchmark.ReportAllocs()
	for benchmark.Loop() {
		shine.At(at)
	}
}

// BenchmarkShineFirstWidePixel
//
//	tests: Shine.Within
//	behaviour: the once-a-time cost of averaging 400,000 lamps at one width
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.shine_first_wide_pixel
//	ft:role=hot-path
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=latency
//	ft:no-antitest=benchmark
func BenchmarkShineFirstWidePixel(benchmark *testing.B) {
	array := anArray(benchmark, fullRows, fullColumns)
	at := array.Lamp(0).At
	board := boardOf(benchmark, array, ramp{})
	benchmark.ReportAllocs()
	when := time.Duration(0)
	for benchmark.Loop() {
		when++
		shine := board.Shine(0).Tick(when).(lightrig.Shine)
		shine.Within(at, pitch)
	}
}
