// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import "testing"

// bareSeed is the seed the bare bridge tests draw from. picked.
const bareSeed = 5

// A bare bridge has the deck of a road and nothing built on it: its design
// has fewer parts than a bridge of the same seed that is built on, and
// reaches less far across the deck.
//
//	tests: NewBareBridge, Bridge.Design, Design.extent
//	behaviour: a bare bridge has fewer parts than a built one and is narrower across
//	ft:id=manufacture.bridge_bare.a_bare_bridge_has_nothing_built_on_its_deck
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestABareBridgeHasNothingBuiltOnItsDeck(t *testing.T) {
	bare, err := NewBareBridge(bareSeed, Irregularity{Value: 0.05}, shortSpan)
	if err != nil {
		t.Fatal(err)
	}
	built := bridgeOf(t, bareSeed, 0.05, shortSpan, 0)
	bareDesign, err := bare.Design(hullLevel, 0)
	if err != nil {
		t.Fatal(err)
	}
	builtDesign, err := built.Design(hullLevel, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(bareDesign.Elements) >= len(builtDesign.Elements) {
		t.Errorf("bare has %d parts, built %d", len(bareDesign.Elements),
			len(builtDesign.Elements))
	}
	low, high, err := bareDesign.extent(hullLevel)
	if err != nil {
		t.Fatal(err)
	}
	builtLow, builtHigh, err := builtDesign.extent(hullLevel)
	if err != nil {
		t.Fatal(err)
	}
	if high.Z-low.Z >= builtHigh.Z-builtLow.Z {
		t.Errorf("bare is %v m across, built %v m", high.Z-low.Z,
			builtHigh.Z-builtLow.Z)
	}
}

// Anti: a bridge made by NewBridge is not bare, and keeps its deck's width.
//
//	tests: Bridge.deckWidth, drawer.fixed
//	behaviour: a built-on bridge is not marked bare and has the fixed deck width
//	ft:id=manufacture.bridge_bare.a_bridge_built_on_is_not_bare
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestABridgeBuiltOnIsNotBare(t *testing.T) {
	built := bridgeOf(t, bareSeed, 0.05, shortSpan, 0)
	if built.Bare ||
		built.deckWidth() != built.drawing.fixed("deck-width") {
		t.Errorf("bare %v, deck %v m", built.Bare, built.deckWidth())
	}
}

// A bare bridge has the culture's road width, and the same pylons as a
// built one of its seed: they stand a half deck out, so they are nearer.
//
//	tests: NewBareBridge, Bridge.deckWidth, drawer.fixed
//	behaviour: a bare bridge has the bare deck width and as many pylons as a built one
//	ft:id=manufacture.bridge_bare.a_bare_bridge_has_the_road_width
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestABareBridgeHasTheRoadWidth(t *testing.T) {
	bare, err := NewBareBridge(bareSeed, Irregularity{Value: 0.05}, shortSpan)
	if err != nil {
		t.Fatal(err)
	}
	if bare.deckWidth() != bare.drawing.fixed("bare-deck-width") ||
		len(bare.pylons) != len(bridgeOf(t, bareSeed, 0.05, shortSpan,
			0).pylons) {
		t.Errorf("deck %v m, %d pylons", bare.deckWidth(), len(bare.pylons))
	}
}
