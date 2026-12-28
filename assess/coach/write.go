package coach

import (
	"fmt"
	"reflect"
	"strings"
)

// This file prints pieces of a vehicle file, as an author would write them,
// and the difference between a file and the same file mended.

// row is some numbers in square brackets.
func row(values ...float64) string {
	said := make([]string, len(values))
	for i, value := range values {
		said[i] = number(value)
	}
	return "[" + strings.Join(said, ",") + "]"
}

// text is a rail on one line.
func (rail Rail) text() string {
	points := make([]string, len(rail.Points))
	for i, p := range rail.Points {
		points[i] = row(p[:]...)
	}
	edge := ""
	if rail.Edge {
		edge = ", edge: true"
	}
	return fmt.Sprintf("- {name: %s%s, points: [%s]}", rail.Name, edge,
		strings.Join(points, ","))
}

// keys are an opening's keys, the same in an opening and in a trace.
func (one Opening) keys() []string {
	said := []string{"view: " + one.View}
	pairs := func(name string, points [][2]float64) {
		if len(points) == 0 {
			return
		}
		rows := make([]string, len(points))
		for i, p := range points {
			rows[i] = row(p[:]...)
		}
		said = append(said, name+": ["+strings.Join(rows, ",")+"]")
	}
	if one.Oval != nil {
		said = append(said, "oval: "+row(one.Oval[:]...))
	}
	pairs("outline", one.Outline)
	pairs("line", one.Line)
	for _, flag := range []struct {
		name string
		is   bool
	}{{"loop", one.Loop}, {"curve", one.Curve}, {"mirror", one.Mirror}} {
		if flag.is {
			said = append(said, flag.name+": true")
		}
	}
	for _, size := range []struct {
		name  string
		value float64
	}{{"round", one.Round}, {"wide", one.Wide}, {"beyond", one.Beyond},
		{"reach", one.Reach}, {"lip", one.Lip}} {
		if size.value != 0 {
			said = append(said, size.name+": "+number(size.value))
		}
	}
	return said
}

// text is an opening on one line.
func (one Opening) text() string {
	return "- {" + strings.Join(one.keys(), ", ") + "}"
}

// text is a part: a body on many lines, anything else on one.
func (part Part) text() string {
	said := []string{"name: " + part.Name, "shape: " + part.Shape}
	if part.Finish != "" {
		said = append(said, "finish: "+part.Finish)
	}
	if part.Mirror {
		said = append(said, "mirror: true")
	}
	if part.At != ([3]float64{}) {
		said = append(said, "at: "+row(part.At[:]...))
	}
	if part.Size != ([3]float64{}) {
		said = append(said, "size: "+row(part.Size[:]...))
	}
	if part.Count != 0 {
		said = append(said, fmt.Sprintf("count: %d", part.Count))
	}
	if part.Trace != nil {
		trace := append([]string{"part: " + part.Trace.Part},
			part.Trace.keys()...)
		said = append(said, fmt.Sprintf("trace: {%s, out: %s, deep: %s}",
			strings.Join(trace, ", "), number(part.Trace.Out),
			number(part.Trace.Deep)))
	}
	if len(part.Rails) == 0 {
		return "  - {" + strings.Join(said, ", ") + "}\n"
	}
	made := "  - " + strings.Join(said, "\n    ") + "\n    rails:\n"
	for _, rail := range part.Rails {
		made += "      " + rail.text() + "\n"
	}
	if len(part.Openings) > 0 {
		made += "    openings:\n"
	}
	for _, one := range part.Openings {
		made += "      " + one.text() + "\n"
	}
	return made
}

// outlineText is the outline as it is written in the file, if there is one.
func (draft Draft) outlineText() string {
	if len(draft.Outline) == 0 {
		return ""
	}
	rows := make([]string, len(draft.Outline))
	for i, p := range draft.Outline {
		rows[i] = row(p[:]...)
	}
	return "outline: [" + strings.Join(rows, ",") + "]\n"
}

// text is a whole file to begin from.
func (draft Draft) text() string {
	said := "version: 1\nname: " + draft.Name + "\n" +
		"paint: [0.35,0.36,0.38]   # the car's colour: red, green, blue, " +
		"each 0 to 1\ntrim: [0.02,0.02,0.02]\n" +
		draft.factsText() + draft.knownText() + draft.outlineText() +
		"# along: the nose is minus, the tail is plus, 0 is midway between " +
		"the axles.\n# up: 0 is the ground. out: 0 is the middle of the car." +
		"\n# a rail's points are [along, out, up]; at is [out, up, along].\n" +
		"parts:\n"
	for _, part := range draft.Parts {
		said += part.text()
	}
	return said
}

// changes says what to write to make one draft into another: whole rails,
// whole lines and whole parts, never half of one.
func changes(before, after Draft) string {
	var said strings.Builder
	for i := range before.Parts {
		old := before.Parts[i]
		now := after.part(old.Name)
		if now == nil {
			fmt.Fprintf(&said, "Take the part %s out of the file: all of "+
				"it.\n", old.Name)
			continue
		}
		said.WriteString(old.changed(*now))
	}
	for _, now := range after.Parts {
		if before.part(now.Name) == nil {
			fmt.Fprintf(&said, "Add this part at the end of the file:\n%s",
				now.text())
		}
	}
	return said.String()
}

// changed says what is different in one part.
func (old Part) changed(now Part) string {
	said := ""
	keys := []string{}
	if old.Finish != now.Finish {
		keys = append(keys, "    finish: "+now.Finish)
	}
	if old.At != now.At {
		keys = append(keys, "    at: "+row(now.At[:]...))
	}
	if old.Size != now.Size {
		keys = append(keys, "    size: "+row(now.Size[:]...))
	}
	if old.Count != now.Count {
		keys = append(keys, fmt.Sprintf("    count: %d", now.Count))
	}
	if len(keys) > 0 {
		said = fmt.Sprintf("In the part %s, write these in place of what it "+
			"has:\n%s\n", old.Name, strings.Join(keys, "\n"))
	}
	if old.Trace != nil && !reflect.DeepEqual(old.Trace, now.Trace) {
		said += "Write this in place of the whole part " + old.Name + ":\n" +
			now.text()
	}
	return said + old.railsChanged(now) + old.openingsChanged(now)
}

// railsChanged gives every rail that is new or different, whole. Where a rail
// is added or taken away the order matters, so all of them are given.
func (old Part) railsChanged(now Part) string {
	same := len(old.Rails) == len(now.Rails)
	for i := range old.Rails {
		same = same && old.Rails[i].Name == now.Rails[i].Name
	}
	var lines []string
	for i, rail := range now.Rails {
		if !same || !reflect.DeepEqual(rail, old.Rails[i]) {
			lines = append(lines, "      "+rail.text())
		}
	}
	switch {
	case len(lines) == 0:
		return ""
	case len(lines) == len(now.Rails):
		return fmt.Sprintf("In the part %s, write these in place of all its "+
			"rails:\n    rails:\n%s\n", old.Name, strings.Join(lines, "\n"))
	}
	return fmt.Sprintf("In the part %s, write each of these in place of the "+
		"rail of the same name, and leave the other rails:\n%s\n", old.Name,
		strings.Join(lines, "\n"))
}

// openingsChanged gives each opening that is new or different, with the line
// it takes the place of.
func (old Part) openingsChanged(now Part) string {
	said := ""
	for i, one := range now.Openings {
		switch {
		case i >= len(old.Openings) && i == 0:
			said += fmt.Sprintf("In the part %s, after its rails, write:\n"+
				"    openings:\n      %s\n", old.Name, one.text())
		case i >= len(old.Openings):
			said += fmt.Sprintf("In the part %s, add to its openings:\n"+
				"      %s\n", old.Name, one.text())
		case !reflect.DeepEqual(one, old.Openings[i]):
			said += fmt.Sprintf("In the part %s, number %d of its openings "+
				"is now\n      %s\n  Write in its place:\n      %s\n",
				old.Name, i+1, old.Openings[i].text(), one.text())
		}
	}
	return said
}
