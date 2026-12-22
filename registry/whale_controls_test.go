// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package registry

import "testing"

// TestWhaleControlDiscovery
//
//	tests: whale_controls
//	behaviour: whale control discovery
//	ft:id=registry.whale_controls.whale_control_discovery
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestWhaleControlDiscovery(t *testing.T) {
	book, err := Default(nil)
	if err != nil {
		t.Fatal(err)
	}
	orca, ok := book.Named("orca")
	if !ok {
		t.Fatal("orca missing")
	}
	controls, ok := orca.WhaleControls()
	if !ok || len(controls.Poses) == 0 || controls.OtherControlsKnown {
		t.Fatal(controls, ok)
	}
}

// TestOtherKindsHaveNoWhaleControls
//
//	tests: whale_controls
//	behaviour: other kinds have no whale controls
//	ft:id=registry.whale_controls.other_kinds_have_no_whale_controls
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestOtherKindsHaveNoWhaleControls(t *testing.T) {
	book, err := Default(nil)
	if err != nil {
		t.Fatal(err)
	}
	engine, ok := book.Named("j58")
	if !ok {
		t.Fatal("j58 missing")
	}
	if _, ok := engine.WhaleControls(); ok {
		t.Fatal("engine is not a whale")
	}
}

// TestWhalePathAloneDoesNotDeclareCapability
//
//	tests: whale_controls
//	behaviour: whale path alone does not declare capability
//	ft:id=registry.whale_controls.whale_path_alone_does_not_declare_capability
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestWhalePathAloneDoesNotDeclareCapability(t *testing.T) {
	entry := newEntry(nameRow{Kind: "animals/vertebrates/mammals/whales/fake"}, Attributes{}, nil)
	if _, ok := entry.WhaleControls(); ok {
		t.Fatal("path is not a constructor")
	}
}
