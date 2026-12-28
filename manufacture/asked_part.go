package manufacture

import (
	"fmt"
	"strings"
)

// A part of a cluster or a roof is asked by name: a kind's name, and
// after it any pose and variant wanted past the default, as
// "alfa variant=painted" or "b-1 pose=swept variant=r".

const (
	// askedPose is the word of a part's name that says its pose.
	askedPose = "pose"
	// askedVariant is the word of a part's name that says its variant.
	askedVariant = "variant"
)

// PartKind is the kind a part's name asks for. A name with no pose or
// variant is the kind's own. It refuses a name that is no kind, a word
// that is neither a pose nor a variant, and a choice the kind lacks.
func PartKind(name string) (Kind, error) {
	words := strings.Fields(name)
	if len(words) == 0 {
		return Kind{}, fmt.Errorf("manufacture: a part has no name")
	}
	if _, made := table()[words[0]]; !made {
		return Kind{}, fmt.Errorf("manufacture: %q is no kind", words[0])
	}
	if len(words) == 1 {
		return kindNamed(words[0])
	}
	pose, variant, err := partChoices(words[1:])
	if err != nil {
		return Kind{}, fmt.Errorf("manufacture: part %q: %w", name, err)
	}
	return PosedKind(words[0], pose, variant)
}

// partChoices reads the words after a part's kind, each a pose or a
// variant said once, as pose=swept.
func partChoices(words []string) (pose, variant string, err error) {
	said := map[string]string{}
	for _, word := range words {
		key, value, split := strings.Cut(word, "=")
		_, twice := said[key]
		known := key == askedPose || key == askedVariant
		if !split || value == "" || twice || !known {
			return "", "", fmt.Errorf("%q is not a %s= or a %s= said once",
				word, askedPose, askedVariant)
		}
		said[key] = value
	}
	return said[askedPose], said[askedVariant], nil
}
