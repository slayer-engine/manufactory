package registry

import "testing"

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

func TestWhalePathAloneDoesNotDeclareCapability(t *testing.T) {
	entry := newEntry(nameRow{Kind: "animals/vertebrates/mammals/whales/fake"}, Attributes{}, nil)
	if _, ok := entry.WhaleControls(); ok {
		t.Fatal("path is not a constructor")
	}
}
