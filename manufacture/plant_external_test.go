package manufacture

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestExternalPlantProfilesConstructSpeciesWithoutRegistry(t *testing.T) {
	source := bytes.Replace(plantProfilesRaw, []byte("kind: valley-oak"), []byte("kind: meadow-oak"), 1)
	book, err := ReadPlantProfiles("plants.yaml", source)
	if err != nil {
		t.Fatal(err)
	}
	row, err := book.NewPlant("meadow-oak")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := KindNamed("meadow-oak"); err == nil {
		t.Fatal("test species unexpectedly in registry")
	}
	made, err := MakeWithComplexity(row, Sow(5), "hull")
	if err != nil {
		t.Fatal(err)
	}
	original, err := MakeWithComplexity(mustPlantKind(t, "valley-oak"), Sow(5), "hull")
	if err != nil {
		t.Fatal(err)
	}
	if referenceDigest(t, made) != referenceDigest(t, original) {
		t.Fatal("external profile changed the plant")
	}
	source = bytes.ReplaceAll(source, []byte("meadow-oak"), []byte("vanished"))
	if _, err := Make(row, Sow(5)); err != nil {
		t.Fatalf("profile not retained: %v", err)
	}
}

func mustPlantKind(t *testing.T, name string) Kind {
	t.Helper()
	row, err := KindNamed(name)
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func TestExternalPlantProfilesRefuseInvalidBooksAndSpecies(t *testing.T) {
	cases := [][]byte{nil, []byte("profiles: []"), []byte("profiles: [{kind: nope}]"), []byte("profiles: ["), bytes.Repeat([]byte("x"), (1<<20)+1)}
	for _, raw := range cases {
		if _, err := ReadPlantProfiles("plants.yaml", raw); err == nil {
			t.Fatalf("accepted invalid book %q", string(raw[:min(len(raw), 40)]))
		}
	}
	text := string(plantProfilesRaw)
	first := strings.Index(text, "\n- status:")
	next := strings.Index(text[first+1:], "\n- status:")
	if first < 0 || next < 0 {
		t.Fatal("fixture has fewer than two profiles")
	}
	duplicate := append(bytes.Clone(plantProfilesRaw), []byte(text[first:first+1+next])...)
	if _, err := ReadPlantProfiles("plants.yaml", duplicate); err == nil || !strings.Contains(err.Error(), "invalid authored plant profile \"valley-oak\"") {
		t.Fatalf("duplicate profile refusal: %v", err)
	}
	book, err := ReadPlantProfiles("plants.yaml", plantProfilesRaw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewPlant("absent"); err == nil || !strings.Contains(err.Error(), "absent") {
		t.Fatalf("unknown species: %v", err)
	}
}

func TestPlantCellCacheDistinguishesSameNamedProfiles(t *testing.T) {
	first := plantProfiles["valley-oak"]
	second := first
	second.LeafLength *= 2
	first.Kind = "cache-reuse-example"
	second.Kind = first.Kind
	a, err := first.cell("quick", 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := second.cell("quick", 0)
	if err != nil {
		t.Fatal(err)
	}
	if a == b || a.bounds == b.bounds {
		t.Fatal("different foliage reused the same prototype")
	}
	var done = make(chan *plantCell, 2)
	for _, p := range []plantProfile{first, second} {
		go func(p plantProfile) { cell, _ := p.cell("quick", 0); done <- cell }(p)
	}
	x, y := <-done, <-done
	if x == nil || y == nil || x == y {
		t.Fatal("parallel profiles shared a prototype")
	}
}

func TestNamedPlantConstructorsUseTheirOwnProfiles(t *testing.T) {
	book, err := ReadPlantProfiles("plants.yaml", plantProfilesRaw)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		make func() (Kind, error)
	}{
		{"valley-oak", book.NewValleyOak}, {"alder", book.NewAlder},
		{"poplar", book.NewPoplar}, {"manzanita", book.NewManzanita},
		{"chaparral-brush", book.NewChaparralBrush}, {"joshua-tree", book.NewJoshuaTree},
		{"kandelia-obovata", book.NewKandeliaObovata}, {"aegiceras-corniculatum", book.NewAegicerasCorniculatum},
		{"avicennia-marina", book.NewAvicenniaMarina}, {"bruguiera-gymnorhiza", book.NewBruguieraGymnorhiza},
		{"sonneratia-apetala", book.NewSonneratiaApetala}, {"pandanus-tectorius", book.NewPandanusTectorius},
		{"scaevola-taccada", book.NewScaevolaTaccada}, {"metrosideros-polymorpha", book.NewMetrosiderosPolymorpha},
		{"barringtonia-asiatica", book.NewBarringtoniaAsiatica}, {"quercus-ilex", book.NewQuercusIlex},
		{"erica-arborea", book.NewEricaArborea}, {"salix-alba", book.NewSalixAlba},
	}
	for _, tc := range cases {
		row, err := tc.make()
		if err != nil || row.name != tc.name {
			t.Errorf("%s: row %q, %v", tc.name, row.name, err)
		}
	}
	var missing *PlantProfiles
	if _, err := missing.NewValleyOak(); err == nil {
		t.Fatal("nil book accepted")
	}
}

func TestPlantProfilesKeepProvenanceForReadAndDerivedData(t *testing.T) {
	for _, status := range []string{"read", "derived"} {
		raw := bytes.Replace(plantProfilesRaw, []byte("status: picked"), []byte("status: "+status), 1)
		if _, err := ReadPlantProfiles("plants.yaml", raw); err == nil {
			t.Fatalf("%s without source accepted", status)
		}
		raw = bytes.Replace(raw, []byte("status: "+status), []byte("status: "+status+"\n  source: source-id"), 1)
		if _, err := ReadPlantProfiles("plants.yaml", raw); err != nil {
			t.Fatalf("%s with source: %v", status, err)
		}
	}
	invalid := bytes.Replace(plantProfilesRaw, []byte("status: picked"), []byte("status: imagined"), 1)
	if _, err := ReadPlantProfiles("plants.yaml", invalid); err == nil {
		t.Fatal("unknown provenance accepted")
	}
}

func TestPlantCellsShareOnlyWithinBookAndByGeometry(t *testing.T) {
	firstBook, err := ReadPlantProfiles("first.yaml", plantProfilesRaw)
	if err != nil {
		t.Fatal(err)
	}
	secondBook, err := ReadPlantProfiles("second.yaml", plantProfilesRaw)
	if err != nil {
		t.Fatal(err)
	}
	row, err := firstBook.NewValleyOak()
	if err != nil {
		t.Fatal(err)
	}
	profile := row.how.(seasonalPlant).profile
	altered := profile
	altered.Kind, altered.By, altered.Date = "different-name", "someone", "tomorrow"
	a, err := profile.cell("quick", 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := altered.cell("quick", 0)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatal("nongeometry metadata created a second cell")
	}
	other, err := secondBook.NewValleyOak()
	if err != nil {
		t.Fatal(err)
	}
	c, err := other.how.(seasonalPlant).profile.cell("quick", 0)
	if err != nil {
		t.Fatal(err)
	}
	if a == c {
		t.Fatal("separate profile books share a process-global cache")
	}
}

func TestPlantProfilesRejectNumbersThatCannotBeGrown(t *testing.T) {
	profile := plantProfiles["valley-oak"]
	profile.Scale.Maximum = 1e300
	if err := profile.valid(); err == nil {
		t.Fatal("huge profile accepted")
	}
	profile = plantProfiles["valley-oak"]
	plan, err := profile.plan(sow(1))
	if err != nil {
		t.Fatal(err)
	}
	for _, spacing := range []float64{math.SmallestNonzeroFloat64, 1e-150} {
		profile.CellSpacing = spacing
		plant := seasonalPlant{profile: profile, season: "summer"}
		if _, err := plant.attachments(plan, "quick"); err == nil {
			t.Fatalf("spacing %g accepted", spacing)
		}
	}
}
