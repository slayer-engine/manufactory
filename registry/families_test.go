package registry

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/janearc/gophernology"
	"github.com/slayer-engine/manufactory/manufacture"
)

// Kind paths of the families, as assets' taxa and manufactory's plant
// families name them.
const (
	fishesPath    = "animals/vertebrates/fishes"
	birdsPath     = "animals/vertebrates/dinosaurs/theropods/birds"
	pinnipedsPath = "animals/vertebrates/mammals/pinnipeds"
)

// How many fishes and birds the books hold today, and the most a seasonal
// book's rows could be short of its tens of rows.
const (
	fishCount        = 9
	birdCount        = 8
	seasonalAtLeast  = 21
	pinnipedLengthHS = 1.75
	cactusLeast      = 4
	cactusMost       = 9
)

// sceneNames are species the scenes name today with a file into
// manufactory, one or more of each family.
var sceneNames = []string{"pacific-sardine", "pacific-bluefin-tuna",
	"california-yellowtail", "grey-heron", "white-tailed-tropicbird",
	"great-frigatebird", "harbor-seal", "walrus", "valley-oak",
	"avicennia-marina", "pandanus-tectorius", "zea-mays", "saguaro"}

func TestEachFamilyIsWalkedAtItsKind(t *testing.T) {
	found := defaultRegistry(t)
	cases := map[string][]string{
		"plants/cacti":   {"saguaro"},
		"plants/cereals": {"zea-mays"},
		pinnipedsPath:    {"harbor-seal", "hawaiian-monk-seal", "walrus"},
	}
	for path, want := range cases {
		got := shortNames(Select(found.Under(path)).Kept)
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", path, got, want)
		}
	}
	if got := Select(found.Under(fishesPath)).Kept; len(got) != fishCount {
		t.Errorf("fishes = %d, want %d", len(got), fishCount)
	}
	if got := Select(found.Under(birdsPath)).Kept; len(got) != birdCount {
		t.Errorf("birds = %d, want %d", len(got), birdCount)
	}
	if got := Select(found.Under("plants/seasonal")).Kept; len(got) <
		seasonalAtLeast {
		t.Errorf("seasonal plants = %d, want %d or more", len(got),
			seasonalAtLeast)
	}
}

func TestTheNamesScenesUseFindEntries(t *testing.T) {
	found := defaultRegistry(t)
	for _, name := range sceneNames {
		if _, known := found.Named(name); !known {
			t.Errorf("%s is not named", name)
		}
	}
	heron, _ := found.Named("grey-heron")
	if byScience, _ := found.Named("Ardea cinerea"); byScience != heron {
		t.Fatal("the grey heron's binomial finds another entry")
	}
}

func TestScienceNamesAreOnlyWhatTheProfilesGive(t *testing.T) {
	found := defaultRegistry(t)
	cases := map[string]string{"grey-heron": "Ardea cinerea",
		"valley-oak": "Quercus lobata", "zea-mays": "Zea mays",
		"alder": "", "saguaro": "", "pacific-sardine": "", "walrus": ""}
	for short, want := range cases {
		entry, _ := found.Named(short)
		if got := entry.Names().Science; got != want {
			t.Errorf("%s science name = %q, want %q", short, got, want)
		}
	}
}

func TestAnimalSizeComesFromTheProfile(t *testing.T) {
	found := defaultRegistry(t)
	sardine, _ := found.Named("pacific-sardine")
	size, known := sardine.Size().Get()
	if !known || size.Dimension != "length" || size.Least <= 0 ||
		size.Most < size.Least || sardine.Size().From.Basis == 0 {
		t.Fatalf("sardine size = %+v", sardine.Size())
	}
	harbor, _ := found.Named("harbor-seal")
	if size, _ := harbor.Size().Get(); size.Least != pinnipedLengthHS ||
		harbor.Size().From.Basis != Authored {
		t.Fatalf("harbor seal size = %+v, want %v authored", harbor.Size(),
			pinnipedLengthHS)
	}
	walrus, _ := found.Named("walrus")
	if got := walrus.Size(); got.State != Unknown ||
		got.Reason != reasonNoLength {
		t.Fatalf("walrus size = %+v, want unknown for want of a length", got)
	}
}

func TestAnimalSeasonIsUnknownAndNeverAsksAPhenology(t *testing.T) {
	found := defaultRegistry(t)
	for _, name := range []string{"pacific-sardine", "grey-heron", "walrus"} {
		entry, _ := found.Named(name)
		got := entry.Season(tidalBasin, aprilFirst)
		if got.State != Unknown || got.Reason != reasonNoAnimals {
			t.Errorf("%s season = %+v", name, got)
		}
	}
}

func TestSeasonalPlantsAskGophernologyByBinomial(t *testing.T) {
	phenology := newPhenology(t)
	found, err := Default(phenology)
	if err != nil {
		t.Fatal(err)
	}
	phenology.EXPECT().State("Quercus lobata", tidalBasin, aprilFirst).
		Return(gophernology.State{Foliage: gophernology.Foliage{
			Stage: gophernology.FullLeaf}}, nil)
	oak, _ := found.Named("valley-oak")
	if leafing, known := oak.Leafing(tidalBasin, aprilFirst,
		gophernology.FullLeaf); !leafing || !known {
		t.Fatalf("valley oak in full leaf = %v, known %v", leafing, known)
	}
	for _, name := range []string{"alder", "saguaro"} {
		plant, _ := found.Named(name)
		if got := plant.Season(tidalBasin, aprilFirst); got.State !=
			Unknown || got.Reason != reasonNoScience {
			t.Errorf("%s season = %+v, want unknown for want of a name",
				name, got)
		}
	}
}

func TestPlantSizesSayWhatTheProfilesSay(t *testing.T) {
	found := defaultRegistry(t)
	saguaro, _ := found.Named("saguaro")
	if size, known := saguaro.Size().Get(); !known || size.Least !=
		cactusLeast || size.Most != cactusMost {
		t.Fatalf("saguaro size = %+v", saguaro.Size())
	}
	oak, _ := found.Named("valley-oak")
	if got := oak.Size(); got.State != Unknown || got.Reason !=
		reasonNoMetres {
		t.Fatalf("valley oak size = %+v, want unknown", got)
	}
	maize, _ := found.Named("zea-mays")
	if size, known := maize.Size().Get(); !known || size.Least <= 0 ||
		size.Most < size.Least {
		t.Fatalf("maize size = %+v", maize.Size())
	}
}

func TestEntriesBuildWhatTheyWrapWithTheirOptions(t *testing.T) {
	found := defaultRegistry(t)
	season := manufacture.SeasonNames()[0]
	cases := map[string]Options{"valley-oak": {Season: season},
		"saguaro": {}, "pacific-sardine": {Pose: "swim", Count: 5},
		"grey-heron":              {Pose: "standing"},
		"white-tailed-tropicbird": {Pose: "gliding"},
		"harbor-seal":             {Study: "bay"}, "walrus": {Pose: "lying"}}
	for name, options := range cases {
		entry, _ := found.Named(name)
		if _, err := entry.New(options); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestAFamilyRefusesAnOptionItDoesNotTake(t *testing.T) {
	found := defaultRegistry(t)
	sardine, _ := found.Named("pacific-sardine")
	if _, err := sardine.New(Options{Study: "bay"}); err == nil {
		t.Fatal("a fish took a study")
	}
	saguaro, _ := found.Named("saguaro")
	if _, err := saguaro.New(Options{Season: "no-such-season"}); err == nil {
		t.Fatal("a plant took a season it does not have")
	}
}

func TestACerealIsACropAndNotAKind(t *testing.T) {
	found := defaultRegistry(t)
	maize, _ := found.Named("zea-mays")
	if _, err := maize.New(Options{}); !errors.Is(err, errCerealIsACrop) {
		t.Fatalf("New of a cereal = %v, want the crop refusal", err)
	}
	if profile, err := maize.Crop(); err != nil || profile.Kind !=
		"zea-mays" {
		t.Fatalf("Crop = %q, %v", profile.Kind, err)
	}
	spruce, _ := found.Named("spruce")
	if _, err := spruce.Crop(); !errors.Is(err, errNoCrop) {
		t.Fatalf("Crop of a spruce = %v, want a refusal", err)
	}
}

func TestAProfileNoRowNamesIsRefused(t *testing.T) {
	maker := func(nameRow) *Entry { return nil }
	_, err := entriesOf(nil, map[string]builtThing{},
		map[string]entryMaker{"orphan": maker})
	if err == nil || !strings.Contains(err.Error(), "orphan") {
		t.Fatalf("a profile with no row gave %v", err)
	}
}

func TestARowNoProfileAnswersIsRefused(t *testing.T) {
	rows := []nameRow{{ID: "Lost", Short: "lost", Kind: "animals/lost"}}
	_, err := entriesOf(rows, map[string]builtThing{},
		map[string]entryMaker{})
	if err == nil || !strings.Contains(err.Error(), "Lost") {
		t.Fatalf("a row with no profile gave %v", err)
	}
}

func TestAKindTwoFamiliesGiveIsRefused(t *testing.T) {
	maker := func(nameRow) *Entry { return nil }
	first := map[string]entryMaker{"both": maker}
	second := map[string]entryMaker{"both": maker}
	if _, err := mergeMakers(first, second); err == nil {
		t.Fatal("two families gave one kind and it was joined")
	}
}

func TestALengthTheProfileLacksIsUnknown(t *testing.T) {
	got := lengthOf(animalRow{})
	if got.State != Unknown || got.Reason != reasonNoLength {
		t.Fatalf("length of a row with none = %+v", got)
	}
}

func TestAFigureIsMeasuredOnlyWhenItIsReadAndCited(t *testing.T) {
	cases := []struct {
		basis, source string
		want          Basis
	}{
		{"read", "a page", Measured}, {"derived", "a working", Measured},
		{"read", "", Authored}, {"picked", "a page", Authored},
	}
	for _, each := range cases {
		if got := provenanceOf(each.basis, "by", each.source).Basis; got !=
			each.want {
			t.Errorf("%q with source %q is %v, want %v", each.basis,
				each.source, got, each.want)
		}
	}
}
