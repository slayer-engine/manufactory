package registry

import (
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

// A thing's kind path is also where it lives. What it is made from, its profile
// or its code, is kept under manufacture in the folder its kind path names, or
// in its family's folder where one book makes the whole family. The registry
// refuses a thing that is anywhere else.

// ErrOutOfPlace is the refusal of a thing whose file is not where its kind path
// says.
var ErrOutOfPlace = errors.New("registry: out of place")

// misplacedList is the files that were out of place when the rule was made. A
// file leaves it when it moves. Nothing is ever added to it.
//
//go:embed misplaced.list
var misplacedList string

// madeFrom gives every entry of a family the file the family is read from.
func madeFrom(file string, read func() (map[string]entryMaker, error)) func() (map[string]entryMaker, error) {
	return func() (map[string]entryMaker, error) {
		makers, err := read()
		if err != nil {
			return nil, err
		}
		for kind, maker := range makers {
			makers[kind] = func(row nameRow) *Entry {
				entry := maker(row)
				entry.file = file
				return entry
			}
		}
		return makers, nil
	}
}

// inPlace says whether a file is where a kind path says: in the thing's own
// folder, beside its nearest kin, or in its family's.
func inPlace(kind, file string) bool {
	folder := path.Dir(file)
	return folder == kind || folder == path.Dir(kind) ||
		folder != "." && folder == familyKinds[familyOf(kind)]
}

// checkPlaces refuses an entry that is out of place and not yet excused, an
// entry that does not say what it is made from, and an excuse that is no longer
// needed, so the list only ever grows shorter.
func checkPlaces(entries []*Entry, excused string) error {
	left := map[string]bool{}
	for line := range strings.Lines(excused) {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			left[line] = true
		}
	}
	needed := map[string]bool{}
	for _, entry := range entries {
		switch {
		case entry.file == "":
			return fmt.Errorf("%w: %q does not say what file it is made from", ErrOutOfPlace, entry.names.Short)
		case inPlace(entry.kind, entry.file):
		case left[entry.file]:
			needed[entry.file] = true
		default:
			return fmt.Errorf("%w: %q is %s, but is made from manufacture/%s; move that to manufacture/%s/",
				ErrOutOfPlace, entry.names.Short, entry.kind, entry.file, entry.kind)
		}
	}
	maps.DeleteFunc(left, func(file string, _ bool) bool { return needed[file] })
	if len(left) > 0 {
		return fmt.Errorf("%w: %v need no excuse now; take them off registry/misplaced.list",
			ErrOutOfPlace, slices.Sorted(maps.Keys(left)))
	}
	return nil
}
