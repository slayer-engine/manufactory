package manufacture

import "fmt"

// AnimalOptions identifies one animal within a checked family book. Pointer
// fields distinguish an omitted option from an explicitly supplied zero.
type AnimalOptions struct {
	Species string
	Pose    *string
	Count   *int
	Seconds *float64
}

// AnimalBook wraps one checked family book without registering its species.
type AnimalBook struct {
	family   string
	fish     *FishProfiles
	bird     *BirdProfiles
	pinniped *PinnipedProfiles
	theropod *TheropodProfiles
}

// ReadAnimalBook checks and snapshots a family-specific authored book.
func ReadAnimalBook(family, file string, raw []byte) (*AnimalBook, error) {
	book := &AnimalBook{family: family}
	var err error
	switch family {
	case "fish":
		book.fish, err = ReadFishProfiles(file, raw)
	case "bird":
		book.bird, err = ReadBirdProfiles(file, raw)
	case "pinniped":
		book.pinniped, err = ReadPinnipedProfiles(file, raw)
	case "theropod":
		book.theropod, err = ReadTheropodProfiles(file, raw)
	default:
		return nil, fmt.Errorf("manufacture: unknown animal family %q", family)
	}
	if err != nil {
		return nil, err
	}
	return book, nil
}

// New applies the family-specific pose and option rules to this book.
func (book *AnimalBook) New(options AnimalOptions) (Kind, error) {
	if book == nil {
		return Kind{}, fmt.Errorf("manufacture: no animal book")
	}
	pose := ""
	if options.Pose != nil {
		pose = *options.Pose
	}
	switch book.family {
	case "fish":
		if options.Seconds != nil || (pose != "" && pose != "swim" && pose != "glide" && pose != "bones") {
			return Kind{}, fmt.Errorf("invalid fish pose or time")
		}
		count := 0
		if options.Count != nil {
			count = *options.Count
		}
		return book.fish.NewFish(options.Species, FishOptions{Glide: pose == "glide", Bones: pose == "bones", School: count})
	case "bird":
		if options.Seconds != nil || options.Count != nil {
			return Kind{}, fmt.Errorf("bird does not take count or time")
		}
		if pose == "" {
			pose = "standing"
		}
		return book.bird.NewBird(options.Species, pose)
	case "pinniped":
		if options.Seconds != nil || options.Count != nil {
			return Kind{}, fmt.Errorf("pinniped does not take count or time")
		}
		return book.pinniped.NewPinniped(options.Species, pose)
	case "theropod":
		if options.Pose != nil || options.Count != nil {
			return Kind{}, fmt.Errorf("theropod takes time, not pose or count")
		}
		seconds := 0.
		if options.Seconds != nil {
			seconds = *options.Seconds
		}
		return book.theropod.NewTheropod(options.Species, seconds)
	default:
		return Kind{}, fmt.Errorf("manufacture: unknown animal family %q", book.family)
	}
}

// EmbeddedAnimalBook returns a copy of the named family's embedded profile
// book. Callers may validate or snapshot it without exposing mutable globals.
func EmbeddedAnimalBook(family string) (name string, raw []byte, err error) {
	switch family {
	case "fish":
		return "fish.yaml", append([]byte(nil), fishRaw...), nil
	case "bird":
		return "birds.yaml", append([]byte(nil), birdRaw...), nil
	case "pinniped":
		return "pinniped_profiles.yaml", append([]byte(nil), pinnipedProfilesRaw...), nil
	case "theropod":
		return "allosaurus-profiles.yaml", append([]byte(nil), allosaurusProfilesRaw...), nil
	default:
		return "", nil, fmt.Errorf("manufacture: unknown animal family %q", family)
	}
}
