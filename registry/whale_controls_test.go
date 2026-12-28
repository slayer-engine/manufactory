// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package registry

import "testing"

// TestWhaleControlDiscovery
//
//	tests: Default, Registry.Named, Entry.WhaleControls
//	behaviour: the orca entry offers whale poses and says other controls are not known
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
//	tests: Default, Registry.Named, Entry.WhaleControls
//	behaviour: the j58 engine offers no whale controls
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
//	tests: newEntry, Entry.WhaleControls
//	behaviour: an entry under the whales path with no constructor offers no whale controls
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
