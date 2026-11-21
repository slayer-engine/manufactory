package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

// testWalrusElbow is an axis that runs forward and then turns straight up
// round a corner at the origin, with sections deeper than any bend there.
func testWalrusElbow() []walrusStation {
	const deep = .5
	var stations []walrusStation
	for x := -1.; x <= 0; x += .1 {
		stations = append(stations, walrusStation{at: maths.V(x, 0, 0),
			wide: deep, above: deep, below: deep})
	}
	for y := .1; y <= 1; y += .1 {
		stations = append(stations, walrusStation{at: maths.V(0, y, 0),
			wide: deep, above: deep, below: deep})
	}
	return stations
}

func TestWalrusSectionIsCutInsideABend(t *testing.T) {
	stations := testWalrusElbow()
	s := walrusAxisLength(stations) / 2
	station, tangent := walrusStationAt(stations, s)
	up := maths.V(0, 1, 0)
	normal := up.Sub(tangent.Scale(up.Dot(tangent))).Unit()
	cut := walrusInsideBend(stations, s, station, normal, tangent.Cross(normal))
	if cut.above >= station.above {
		t.Fatalf("inside of the bend kept %.3f", cut.above)
	}
	if cut.below != station.below {
		t.Fatalf("outside of the bend cut from %.3f to %.3f",
			station.below, cut.below)
	}
}

func TestWalrusStraightAxisKeepsItsSection(t *testing.T) {
	stations := testWalrusElbow()[:8]
	s := walrusAxisLength(stations) / 2
	station, tangent := walrusStationAt(stations, s)
	up := maths.V(0, 1, 0)
	normal := up.Sub(tangent.Scale(up.Dot(tangent))).Unit()
	cut := walrusInsideBend(stations, s, station, normal, tangent.Cross(normal))
	if cut != station {
		t.Fatalf("a straight axis cut its section: %+v to %+v", station, cut)
	}
}

func TestWalrusBodyHasNoFinAtTheNeck(t *testing.T) {
	body := walrusSkeleton()
	stations := walrusStations(body)
	total := walrusAxisLength(stations)
	for s := 0.; s <= total; s += walrusAxialStep {
		station, tangent := walrusStationAt(stations, s)
		up := maths.V(0, 1, 0)
		normal := up.Sub(tangent.Scale(up.Dot(tangent))).Unit()
		_, before := walrusStationAt(stations, s-walrusBendSpan)
		_, after := walrusStationAt(stations, s+walrusBendSpan)
		bend := after.Sub(before).Scale(1 / (2 * walrusBendSpan)).Dot(normal)
		cut := walrusInsideBend(stations, s, station, normal,
			tangent.Cross(normal))
		if bend > 0 && cut.above*bend > walrusBendShare+1e-9 {
			t.Fatalf("at %.2f the section reaches %.3f past a bend of radius %.3f",
				s, cut.above, 1/bend)
		}
	}
}

func TestWalrusForeDigitsShortenAfterTheFirst(t *testing.T) {
	previous := math.Inf(1)
	for ray, bones := range walrusForeDigits {
		length := walrusForePalm[ray]
		for _, bone := range bones {
			length += bone
		}
		if length >= previous {
			t.Fatalf("fore digit %d is %.3f, not shorter than the one before",
				ray+1, length)
		}
		previous = length
	}
}
