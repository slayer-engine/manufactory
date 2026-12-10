package registry

import (
	"slices"
	"testing"
)

// otherFamilyOptions are options each of the other families takes, one
// species of each, as a scene names them.
var otherFamilyOptions = map[string]Options{
	"allosaurus": {Seconds: 0.5}, "humboldt-squid": {Phase: 0.25},
	"orca": {Pose: "swim", Representation: "skin"}, "pliosaur": {},
	"hatzegopteryx": {Study: "detailed"}, "python-sebae": {},
	"diplodocus-carnegii": {}, "fern": {},
	"macrocystis-pyrifera": {Condition: "moderate", Forest: true},
}

func TestTheOtherFamiliesAreBuiltWithTheirOptions(t *testing.T) {
	found := defaultRegistry(t)
	for name, options := range otherFamilyOptions {
		entry, known := found.Named(name)
		if !known {
			t.Fatalf("%s is not named", name)
		}
		if _, err := entry.New(options); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestAFamilyIsOnlyItsOwnNotTheOneAboveIt(t *testing.T) {
	found := defaultRegistry(t)
	refused := [][2]string{{"theropod", "grey-heron"},
		{"reptile", "python-sebae"}, {"snake", "hatzegopteryx"},
		{"fern", "spruce"}, {"kelp", "fern"}}
	for _, pair := range refused {
		if _, err := found.Find(pair[0], pair[1]); err == nil {
			t.Errorf("%s was found as a %s", pair[1], pair[0])
		}
	}
}

func TestAFossilsEraIsNotClaimedAndALivingOnesIs(t *testing.T) {
	found := defaultRegistry(t)
	sauropod, _ := found.Named("diplodocus-carnegii")
	if sauropod.Era().State != Unknown {
		t.Errorf("a sauropod's era = %+v, want unknown", sauropod.Era())
	}
	orca, _ := found.Named("orca")
	if era, known := orca.Era().Get(); !known || era != Present {
		t.Errorf("an orca's era = %+v, want present", orca.Era())
	}
}

func TestASnakeSaysItsLengthAndAWhaleDoesNot(t *testing.T) {
	found := defaultRegistry(t)
	snake, _ := found.Named("titanoboa-cerrejonensis")
	if size, known := snake.Size().Get(); !known || size.Least <= 0 {
		t.Errorf("a snake's size = %+v", snake.Size())
	}
	orca, _ := found.Named("orca")
	if orca.Size().State != Unknown {
		t.Errorf("an orca's size = %+v, want unknown", orca.Size())
	}
}

func TestAnAssemblyIsBuiltByNameAndSaysWhatItReadFrom(t *testing.T) {
	found := defaultRegistry(t)
	entry, err := found.FindAssembly("garrett-t76")
	if err != nil {
		t.Fatal(err)
	}
	options := Options{Component: "cutaway"}
	if _, err := entry.New(options); err != nil {
		t.Fatal(err)
	}
	source, err := entry.Source(options)
	if err != nil {
		t.Fatal(err)
	}
	if source.Label != "propulsion/garrett-t76.yaml" || len(source.Raw) == 0 {
		t.Fatalf("source = %q, %d bytes", source.Label, len(source.Raw))
	}
	libraries := []string{}
	for _, library := range source.Libraries {
		libraries = append(libraries, library.Label)
	}
	if !slices.Contains(libraries,
		"propulsion/libraries/power-unit-hardware.yaml") {
		t.Fatalf("libraries read = %v", libraries)
	}
}

func TestTheGearboxStudyIsAnAssemblyOfTheLibrary(t *testing.T) {
	found := defaultRegistry(t)
	entry, err := found.FindAssembly("planetary-stage-study")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.New(Options{Component: "exploded"}); err != nil {
		t.Fatal(err)
	}
}

func TestEveryAssemblyOfTheCatalogueIsBuiltByName(t *testing.T) {
	found := defaultRegistry(t)
	count := 0
	for entry := range found.Under("machines") {
		if entry.sort != sortAssembly {
			continue
		}
		count++
		if _, err := entry.Source(Options{}); err != nil {
			t.Errorf("%s: %v", entry.Names().Short, err)
		}
	}
	if count < minimumAssemblies {
		t.Fatalf("%d assemblies, want %d or more", count, minimumAssemblies)
	}
}

// minimumAssemblies is the number of profiles the propulsion catalogue
// held when its entries were made.
const minimumAssemblies = 87

func TestTheV12IsAnEngineWithComponentsAndNotAnAssembly(t *testing.T) {
	found := defaultRegistry(t)
	engine, err := found.FindEngine("v12")
	if err != nil {
		t.Fatal(err)
	}
	for _, options := range []Options{{},
		{Component: "assembled-engine"},
		{Component: "piston", Bank: "left", Cylinder: 3}} {
		if _, err := engine.New(options); err != nil {
			t.Errorf("%+v: %v", options, err)
		}
	}
	if _, err := engine.New(Options{Bank: "left"}); err == nil {
		t.Error("a bank was taken with no component")
	}
	source, err := engine.Source(Options{})
	if err != nil || source.Label != "wide-v12.yaml" {
		t.Errorf("source = %q, %v", source.Label, err)
	}
	if _, err := found.FindAssembly("v12"); err == nil {
		t.Error("the V12 was found as an assembly")
	}
	if _, err := found.FindEngine("garrett-t76"); err == nil {
		t.Error("an assembly was found as an engine")
	}
}

func TestAThingMadeFromNoProfileHasNoSource(t *testing.T) {
	found := defaultRegistry(t)
	spruce, _ := found.Named("spruce")
	if _, err := spruce.Source(Options{}); err == nil {
		t.Fatal("a spruce gave a source")
	}
	if _, err := found.FindAssembly("spruce"); err == nil {
		t.Fatal("a spruce was found as an assembly")
	}
}

func TestNoEngineSaysWhatItPowersWhereNoFileDoes(t *testing.T) {
	found := defaultRegistry(t)
	power, _ := found.Named("j58-power-unit")
	if power.Powers().State != Unknown {
		t.Fatalf("j58-power-unit powers = %+v, want unknown", power.Powers())
	}
}

func TestEveryFilePathIsRefusedAsABook(t *testing.T) {
	for _, file := range []string{"@builtin/propulsion/mutsu.yaml",
		"../../../manufactory/manufacture/propulsion/mutsu.yaml"} {
		if !IsBookPath(file) {
			t.Errorf("%q is manufactory's and was not known", file)
		}
	}
}
