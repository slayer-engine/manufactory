// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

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

// TestTheOtherFamiliesAreBuiltWithTheirOptions
//
//	tests: Registry.Named, Entry.New
//	behaviour: each entry of the other families builds with its listed options
//	ft:id=registry.others.the_other_families_are_built_with_their_options
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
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

// TestAFamilyIsOnlyItsOwnNotTheOneAboveIt
//
//	tests: Registry.Find
//	behaviour: a heron is no theropod, nor a python a reptile, nor a spruce a fern
//	ft:id=registry.others.a_family_is_only_its_own_not_the_one_above_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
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

// TestAFossilsEraIsNotClaimedAndALivingOnesIs
//
//	tests: Registry.Named, Entry.Era, Answer.Get
//	behaviour: a diplodocus's era is unknown and an orca's is the present
//	ft:id=registry.others.a_fossils_era_is_not_claimed_and_a_living_ones_is
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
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

// TestASnakeSaysItsLengthAndAWhaleDoesNot
//
//	tests: Registry.Named, Answer.Get, Entry.Size
//	behaviour: titanoboa gives a length and the orca's size is unknown
//	ft:id=registry.others.a_snake_says_its_length_and_a_whale_does_not
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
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

// TestAnAssemblyIsBuiltByNameAndSaysWhatItReadFrom
//
//	tests: Registry.FindAssembly, Entry.New, Entry.Source
//	behaviour: the garrett-t76 assembly builds and names its profile and library files
//	ft:id=registry.others.an_assembly_is_built_by_name_and_says_what_it_read_from
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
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

// TestTheGearboxStudyIsAnAssemblyOfTheLibrary
//
//	tests: Registry.FindAssembly, Entry.New
//	behaviour: planetary-stage-study is found as an assembly and builds exploded
//	ft:id=registry.others.the_gearbox_study_is_an_assembly_of_the_library
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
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

// TestEveryAssemblyOfTheCatalogueIsBuiltByName
//
//	tests: Registry.Under, Entry.Source, Entry.Names
//	behaviour: there are at least minimumAssemblies assemblies, and each gives its source
//	ft:id=registry.others.every_assembly_of_the_catalogue_is_built_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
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

// TestTheV12IsAnEngineWithComponentsAndNotAnAssembly
//
//	tests: Registry.FindEngine, Entry.New, Entry.Source, Registry.FindAssembly
//	behaviour: v12 builds whole or by component as an engine, and is not found as an assembly
//	ft:id=registry.others.the_v12_is_an_engine_with_components_and_not_an_assembly
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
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

// TestAThingMadeFromNoProfileHasNoSource
//
//	tests: Registry.Named, Entry.Source, Registry.FindAssembly
//	behaviour: a spruce has no source and is not an assembly
//	ft:id=registry.others.a_thing_made_from_no_profile_has_no_source
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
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

// TestNoEngineSaysWhatItPowersWhereNoFileDoes
//
//	tests: Registry.Named, Entry.Powers
//	behaviour: what the j58-power-unit powers is unknown
//	ft:id=registry.others.no_engine_says_what_it_powers_where_no_file_does
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestNoEngineSaysWhatItPowersWhereNoFileDoes(t *testing.T) {
	found := defaultRegistry(t)
	// No vehicle file names the F135; several name the J58's unit now.
	power, _ := found.Named("f135-power-unit")
	if power.Powers().State != Unknown {
		t.Fatalf("f135-power-unit powers = %+v, want unknown", power.Powers())
	}
}

// TestEveryFilePathIsRefusedAsABook
//
//	tests: IsBookPath
//	behaviour: builtin and relative paths into manufactory are known as book paths
//	ft:id=registry.others.every_file_path_is_refused_as_a_book
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestEveryFilePathIsRefusedAsABook(t *testing.T) {
	for _, file := range []string{"@builtin/propulsion/mutsu.yaml",
		"../../../manufactory/manufacture/propulsion/mutsu.yaml"} {
		if !IsBookPath(file) {
			t.Errorf("%q is manufactory's and was not known", file)
		}
	}
}
