package coach

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// stage is how far an author has come. It is worked out from the file.
type stage int

// The stages, in order.
const (
	nothing stage = iota // no body
	bare                 // a body, with or without wheels
	glass                // openings or panes
	parts                // lamps, mirrors, pipes
	finish               // lamps, glass and what it is known by are all on
)

// stageNamed is a stage by its name in the tales.
func stageNamed(name string) stage {
	at := slices.IndexFunc(book().Stages, func(one stageWords) bool {
		return one.Name == name
	})
	if at < 0 {
		panic(fmt.Sprintf("assess/coach: no stage %q", name)) // tested
	}
	return stage(at)
}

// Tale is one thing that went wrong, as an instruction to the next author.
type Tale struct {
	// Code is the finding the tale is told with. A tale without one is told
	// before its stage is begun.
	Code  string `yaml:"code"`
	Stage string `yaml:"stage"`
	Name  string `yaml:"name"`
	// After are the codes that cause this one.
	After  []string `yaml:"after"`
	Did    string   `yaml:"did"`
	Looked string   `yaml:"looked"`
	Why    string   `yaml:"why"`
	Mended string   `yaml:"mended"`
}

// stageWords is what is said of a stage.
type stageWords struct{ Name, Title, Speaks, Done, Next string }

// words is the file of tales.
type words struct {
	Stages []stageWords `yaml:"stages"`
	Silent []struct{ Code, Why string }
	// Happened says where a tale is written down, by its code.
	Happened map[string]string `yaml:"happened"`

	Shapes []shapeWords `yaml:"shapes"`
	Tales  []Tale       `yaml:"tales"`
}

// shapeWords is one thing a line of a body may do: what it says, what to look
// up of the real car, and how a rail is brought to do it.
type shapeWords struct{ Name, Says, Look, Make string }

// book is the file of tales, read once.
var book = sync.OnceValue(func() words {
	var made words
	decode(talesFile, &made)
	return made
})

// taleOf is the tale of a code and its place in the order things are said in.
// A kind tells its own where it has one. A code with no tale is said last.
func taleOf(code string, kind *Kind) (Tale, int) {
	tales := book().Tales
	at := slices.IndexFunc(tales, func(one Tale) bool {
		return one.Code == code
	})
	if at < 0 {
		return Tale{Code: code, Stage: "finish", Name: code}, len(tales)
	}
	told := tales[at]
	if kind == nil {
		return told, at
	}
	for _, own := range kind.Tales {
		if own.Code == code {
			own.Name, own.Stage, own.After = told.Name, told.Stage, told.After
			return own, at
		}
	}
	return told, at
}

// stage works out how far a draft has come.
func (draft *Draft) stage() stage {
	if draft.body() == nil && len(draft.Parts) == 0 {
		return nothing
	}
	reached := bare
	for _, part := range draft.Parts {
		reached = max(reached, part.stage())
	}
	front, rear := draft.lamps()
	if reached == parts && front && rear && draft.allKnownOn() {
		return finish
	}
	return reached
}

// stage is the stage a part belongs to.
func (part Part) stage() stage {
	switch {
	case part.isWheel(), part.named("wheel", "arch/"):
		return bare
	case part.Shape == "box" && part.Finish == "dark":
		return bare // meant for a wall, whatever its name
	case part.isWindow(), part.Trace != nil && len(part.Trace.Line) > 0:
		return glass
	case part.Shape != "body" || part.named("lamp", "mirror", "bumper"):
		return parts
	}
	for _, one := range part.Openings {
		if one.View == "front" || one.View == "rear" {
			return glass
		}
	}
	return bare
}

// allKnownOn is whether all five things the car is known by are given, and
// the parts that carry them are in the file.
func (draft *Draft) allKnownOn() bool {
	return len(draft.known()) >= knownMany && len(draft.knownMissing()) == 0
}

// knownMissing are the things a car is known by whose part is not on yet.
func (draft *Draft) knownMissing() []KnownFor {
	return slices.DeleteFunc(draft.known(), func(one KnownFor) bool {
		return draft.has(one.Part)
	})
}

// Measured is what only the built model can say of a file.
type Measured struct {
	// Refused is why the file does not build, or nil.
	Refused error
	// Boxes are where its parts are, by name, both sides in one.
	Boxes map[string]maths.Box
	// Findings are what every other check says of it.
	Findings []sassess.Finding
	// Seen is how much of the car's outline each part is, by the side it is
	// looked at from and then by its name.
	Seen map[string]map[string]float64
	// Skins are the bodies made of rails, as built: at each place along, the
	// skin from the middle of the top out to its widest.
	Skins [][][]maths.Vec
}

// countWanted finds the number of sides a finding asks for.
var countWanted = regexp.MustCompile(`set count: (\d+)`)

// foundThings are the findings of the other checks, one thing for each code:
// ten findings of one cause are one thing to say.
func (seen view) foundThings() []thing {
	var made []thing
	for i, found := range seen.made.Findings {
		if slices.ContainsFunc(seen.made.Findings[:i],
			func(one sassess.Finding) bool { return one.Code == found.Code }) ||
			slices.ContainsFunc(book().Silent,
				func(one struct{ Code, Why string }) bool {
					return one.Code == found.Code
				}) {
			continue
		}
		var all []sassess.Finding
		for _, one := range seen.made.Findings[i:] {
			if one.Code == found.Code {
				all = append(all, one)
			}
		}
		if one, said := seen.foundThing(all); said {
			made = append(made, one)
		}
	}
	return made
}

// foundThing is all the findings of one code as one thing. It is not said
// where no key of the file would mend it.
func (seen view) foundThing(all []sassess.Finding) (thing, bool) {
	found := all[0]
	made := thing{code: found.Code, here: sentence(found.Message),
		write: found.Hint}
	body := seen.draft.body()
	switch found.Code {
	case "part-faceted":
		return facetedThing(all)
	case "nose-flat", "body-hump":
		if body == nil || !strings.HasPrefix(found.PartPath, body.Name+"#") {
			// the end of a wing's blade is a hand wide, and is no nose
			return made, found.Code == "body-hump"
		}
		made.mend = func(draft *Draft) {
			if found.Code == "body-hump" {
				domed(draft.body())
				return
			}
			body := draft.body()
			body.Rails = seen.likely().nosed(body.Rails)
		}
		return made, true
	case "corner-hard":
		made.mend = foldedAll(all)
		return made, true
	case "body-sag":
		made.mend = func(draft *Draft) {
			for _, one := range all {
				name, _, _ := strings.Cut(one.PartPath, "#")
				held(draft.part(name))
			}
		}
	case "body-swallowed":
		name, _, _ := strings.Cut(found.PartPath, "#")
		made.mend = func(draft *Draft) { draft.wallsFor(name) }
		return made, true
	case "daylight":
		if hubs := hubNames(&seen.draft); body != nil && len(hubs) > 0 &&
			len(body.arches()) > 0 {
			made.mend = dressing(hubs)
		}
	}
	if more := len(all) - 1; more > 0 {
		made.here += fmt.Sprintf(" It is so in %d places in all; one thing "+
			"mends them.", len(all))
	}
	return made, true
}

// sentence is a message as a sentence, without the numbers that tell the
// copies of a part from each other.
func sentence(message string) string {
	copies := regexp.MustCompile(`#\d+`)
	message = copies.ReplaceAllString(message, "")
	return strings.ToUpper(message[:1]) + message[1:] + "."
}

// edgeOf is whether a finding calls a rail of a part a knife edge.
func edgeOf(one sassess.Finding, part Part, rail Rail) bool {
	return rail.Edge && strings.HasPrefix(one.PartPath, part.Name+"#") &&
		strings.HasPrefix(one.Message, "rail "+rail.Name+" ")
}

// likely is the car's kind by its facts, or by its size while they are not in.
func (seen view) likely() Kind {
	if seen.kind != nil {
		return *seen.kind
	}
	return kindBySize(seen.draft.sizes())
}

// foldedAll rounds every rail that a finding calls a knife edge.
func foldedAll(all []sassess.Finding) func(*Draft) {
	return func(draft *Draft) {
		for i := range draft.Parts {
			part := &draft.Parts[i]
			for _, rail := range slices.Clone(part.Rails) {
				if slices.ContainsFunc(all, func(one sassess.Finding) bool {
					return edgeOf(one, *part, rail)
				}) {
					folded(part, rail.Name)
				}
			}
		}
	}
}

// facetedThing keeps the round parts that the key count can mend.
func facetedThing(all []sassess.Finding) (thing, bool) {
	counts := map[string]int{}
	var names []string
	for _, found := range all {
		wanted := countWanted.FindStringSubmatch(found.Hint)
		if wanted == nil {
			continue
		}
		name, _, _ := strings.Cut(found.PartPath, "#")
		count, _ := strconv.Atoi(wanted[1]) // digits, by the pattern
		if counts[name] == 0 {
			names = append(names, name)
		}
		counts[name] = max(counts[name], count)
	}
	return thing{code: "part-faceted", here: "These round parts show flats: " +
		strings.Join(names, ", ") + ".",
		mend: func(draft *Draft) {
			for _, name := range names {
				if part := draft.part(name); part != nil {
					part.Count = counts[name]
				}
			}
		}}, len(names) > 0
}
