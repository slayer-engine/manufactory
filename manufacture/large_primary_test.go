//ninja:vow dojo private lattice guards have no public recipe inputs
// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	_ "embed"
	"testing"

	"github.com/janearc/puzzlemouth/yamlfile"
)

//go:embed testdata/large-primary.yaml
var largePrimaryRaw []byte

type axialExpectation struct{ Column, Row int }

func (point axialExpectation) cell() axialPanel {
	return axialPanel{column: point.Column, row: point.Row}
}

type primaryInventoryCase struct{ Count, Hole, Want int }
type primarySectorCase struct {
	Count, Hole int
	Centres     []axialExpectation
}
type largePrimaryCases struct {
	Start       axialExpectation
	Rotation    []axialExpectation
	Inventories []primaryInventoryCase
	Sectors     []primarySectorCase
}

func readLargePrimary(test *testing.T) largePrimaryCases {
	test.Helper()
	var data largePrimaryCases
	if err := yamlfile.Read("large-primary.yaml", largePrimaryRaw,
		&data); err != nil {
		test.Fatal(err)
	}
	if len(data.Rotation) != hexagonCorners ||
		len(data.Inventories) == spaceZero || len(data.Sectors) == spaceZero {
		test.Fatal("incomplete lattice expectations")
	}
	return data
}

// TestLargePrimaryRotationVisitsEachSector
//
//	tests: axialPanel.rotate
//	behaviour: rotating a panel cell visits six listed cells and returns to the start
//	ft:id=manufacture.large_primary.large_primary_rotation_visits_each_sector
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestLargePrimaryRotationVisitsEachSector(test *testing.T) {
	data := readLargePrimary(test)
	cell := data.Start.cell()
	for _, expected := range data.Rotation {
		if cell != expected.cell() {
			test.Fatal("wrong lattice rotation", cell, expected)
		}
		cell = cell.rotate()
	}
	if cell != data.Start.cell() {
		test.Fatal("six rotations did not return to the first sector", cell)
	}
}

// TestLargePrimaryRefusesIncompleteOrbits
//
//	tests: annularPanels
//	behaviour: panel counts of -1, 0, 1, 5 or 7, or a hole of -1, give no panels
//	ft:id=manufacture.large_primary.large_primary_refuses_incomplete_orbits
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestLargePrimaryRefusesIncompleteOrbits(test *testing.T) {
	for _, row := range readLargePrimary(test).Inventories {
		points := annularPanels(row.Count, row.Hole)
		if len(points) != row.Want {
			test.Fatal("invalid sixfold inventory accepted", row, points)
		}
	}
}

// TestLargePrimarySectorRefusesInvalidInputs
//
//	tests: annularSector
//	behaviour: a bad count or hole gives no sector cells, and a count of 1 gives one
//	ft:id=manufacture.large_primary.large_primary_sector_refuses_invalid_inputs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestLargePrimarySectorRefusesInvalidInputs(test *testing.T) {
	for _, row := range readLargePrimary(test).Sectors {
		cells := annularSector(row.Count, row.Hole)
		if len(cells) != len(row.Centres) {
			test.Fatal("wrong sector inventory", row, cells)
		}
		for index, expected := range row.Centres {
			if cells[index] != expected.cell() {
				test.Fatal("wrong nearest sector centre", cells, expected)
			}
		}
	}
}
