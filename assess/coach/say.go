package coach

import (
	"fmt"
	"slices"
	"strings"
)

// sayMost is how many things are said at once. An author does three things
// well and twenty badly.
const sayMost = 3

// told is a thing with its tale, ready to be put in order.
type toldThing struct {
	thing
	tale  Tale
	stage stage
	rank  int
}

// Say is what an author is told of a file: where they are, at most three
// things with their tales, the names of what waits, and what to write.
func Say(draft Draft, made Measured) string {
	seen := view{draft: draft, made: made}
	if draft.usable() {
		kind, _ := KindOf(*draft.Facts)
		seen.kind = &kind
	}
	switch at := draft.stage(); {
	case at == nothing && seen.kind == nil:
		return draft.ask()
	case at == nothing:
		return seen.handOver()
	case made.Refused != nil:
		return fmt.Sprintf("The file cannot be built yet, so nothing in it "+
			"can be measured. Mend this first, and run again:\n\n  %v\n",
			made.Refused)
	default:
		return seen.walk(at)
	}
}

// header says where the author is.
func header(at stage) string {
	const last = 4 // the stages after nothing
	return fmt.Sprintf("WHERE YOU ARE: %d of %d. %s\n", at, last,
		book().Stages[at].Title)
}

// ask is said of a file with nothing in it: the few facts that fix a car.
func (draft Draft) ask() string {
	said := header(nothing)
	if draft.Facts != nil {
		if odd := draft.Facts.odd(); len(odd) > 0 {
			said += "\nThese facts cannot be so. Mend them first:\n- " +
				strings.Join(odd, "\n- ") + "\n"
		}
		if missing := draft.missing(); len(missing) > 0 {
			said += "\nStill to be filled in: " + strings.Join(missing, ", ") +
				".\n"
		}
	}
	name := draft.Name
	if name == "" {
		name = "  # the car, in small letters with - between: maker-model-year"
	}
	return said + "\nWHAT TO DO: write this in the file, and fill in every " +
		"empty key. Take the numbers from what is published of the real car. " +
		"They choose the kind of car, and the next run gives you a whole body " +
		"to begin from, already the right size. Do not draw anything yet.\n\n" +
		"version: 1\nname: " + strings.TrimPrefix(name, " ") + "\n" +
		draft.factsText() + draft.knownText() + "\n" + tyreHelp + "\n\n" +
		"known-by is for the five things by which people know this car from " +
		"every other. Give each a name, the name you will give the part that " +
		"carries it, and the side it is seen from: front, side, rear or top. " +
		"A line for another car might be:\n" +
		"  - {name: round lamps that stand up out of the wings, part: " +
		"lamp/head, seen: front}\n" +
		"Where the body itself carries it, say what a line of the body does " +
		"there, and where along the car, from 0 at the nose to 1 at the tail:\n" +
		"  - {name: a roof that falls straight to the tail, part: body/shell, " +
		"seen: side, shows: straight, at: [0.6, 0.95]}\n" +
		shapeList() + "\nThen run this again on the same file.\n"
}

// shapeList says each thing a line of the body may be said to do.
func shapeList() string {
	said := "shows is one of these words:\n"
	for _, one := range book().Shapes {
		said += fmt.Sprintf("  %s: %s\n", one.Name, one.Says)
	}
	return said
}

// handOver is said of a file that has its facts and no body: the kind of car
// it is, and a whole file to begin from.
func (seen view) handOver() string {
	facts := *seen.draft.Facts
	kind, unlike := KindOf(facts)
	start := kind.Start(facts)
	start.Name, start.KnownBy = seen.draft.Name, seen.draft.KnownBy
	start.Outline = seen.draft.Outline
	if start.Name == "" {
		start.Name = "my-car"
	}
	said := header(nothing) + fmt.Sprintf("\nBy its facts this car is %s: a "+
		"%s of %d with %d doors, %.2f times as wide as it is high.\n",
		kind.Title, facts.Body, facts.Year, facts.Doors,
		facts.Width/facts.Height)
	if len(unlike) > 0 {
		said += "No kind known here fits it well. This one is the nearest, " +
			"and what does not fit is " + strings.Join(unlike, " and ") + ".\n"
	}
	if given := len(seen.draft.known()); given < knownMany {
		said += fmt.Sprintf("known-by has %d of its %d things. Fill in the "+
			"others when you copy the file below.\n", given, knownMany)
	}
	return said + "\nWHAT TO DO: put this in the file in place of everything " +
		"in it. It is a bare body of that kind, already as long, wide and high " +
		"as your car, with its wheels on their hubs and its arches cut to the " +
		"tyre. It is not your car yet. Change nothing in it before you run " +
		"this again.\n\n" + start.text()
}

// things are everything wrong with a file, in the order they are said: the
// earliest stage first, and in a stage what most spoils the likeness.
func (seen view) things(at stage) []toldThing {
	var all []toldThing
	add := func(found thing) {
		tale, rank := taleOf(found.code, seen.kind)
		for i := range all { // two of one cause are one thing to say
			if all[i].code == found.code {
				all[i].thing = all[i].and(found)
				return
			}
		}
		if of := stageNamed(tale.Stage); of <= at {
			all = append(all, toldThing{found, tale, of, rank})
		}
	}
	if seen.draft.body() == nil {
		add(seen.railless())
	}
	for _, check := range checks {
		for _, found := range check(seen) {
			add(found)
		}
	}
	for _, found := range seen.foundThings() {
		add(found)
	}
	all = slices.DeleteFunc(all, func(one toldThing) bool {
		return slices.ContainsFunc(all, func(cause toldThing) bool {
			return slices.Contains(one.tale.After, cause.code)
		})
	})
	slices.SortStableFunc(all, func(a, b toldThing) int {
		return a.rank - b.rank // the tales are in the order of their stages
	})
	return all
}

// and is two things of one code as one, mended one after the other.
func (first thing) and(second thing) thing {
	first.here += " " + second.here
	if one, other := first.mend, second.mend; one != nil && other != nil {
		first.mend = func(draft *Draft) {
			one(draft)
			other(draft)
		}
	}
	return first
}

// railless is a file with parts and no body made of rails.
func (seen view) railless() thing {
	made := thing{code: "rails-none", here: "No part of shape body has rails."}
	if seen.kind == nil {
		made.write = "Fill in the facts. The next run then gives you a body " +
			"to begin from."
		return made
	}
	made.mend = func(draft *Draft) {
		for _, part := range seen.kind.Start(*seen.draft.Facts).Parts {
			draft.put(part)
		}
	}
	return made
}

// walk is said of a file with a body: what is wrong, or what comes next.
func (seen view) walk(at stage) string {
	all := seen.things(at)
	if at == finish && slices.ContainsFunc(all, func(one toldThing) bool {
		return strings.HasPrefix(one.code, "known-")
	}) {
		at = parts // having the parts is not yet being known by them
		all = seen.things(at)
	}
	said := header(at)
	if len(all) == 0 {
		return said + seen.next(at)
	}
	if first := all[0].stage; first < at {
		said += fmt.Sprintf("But something under it is still wrong, and "+
			"nothing laid on top will look right until it is mended. So this "+
			"speaks of %s.\n", book().Stages[first].Speaks)
	} else {
		said += fmt.Sprintf("This speaks only of %s. Add nothing new yet.\n",
			book().Stages[at].Speaks)
	}
	now := all[:min(sayMost, len(all))]
	for now[len(now)-1].stage != now[0].stage { // one stage at a time
		now = now[:len(now)-1]
	}
	said += "\n" + choose(len(now) == 1, "One thing is",
		fmt.Sprintf("%d things are", len(now))) + " to be mended now, the " +
		"worst first.\n"
	for i, one := range now {
		said += one.text(i + 1)
	}
	said += seen.block(now)
	if later := all[len(now):]; len(later) > 0 {
		said += waiting(later)
	}
	return said + "\nThen run this again on the same file.\n"
}

// text is a thing as a tale in four parts, then what is so in this file.
func (one toldThing) text(number int) string {
	said := fmt.Sprintf("\n%d. %s\n", number, strings.ToUpper(one.tale.Name))
	if one.tale.Did != "" {
		_, happened := book().Happened[one.code]
		said += fmt.Sprintf("   %s: %s\n   How it looked: %s\n"+
			"   Why it went wrong: %s\n   What mends it: %s\n",
			choose(happened, "What somebody did", "What can go wrong"),
			one.tale.Did, one.tale.Looked, one.tale.Why, one.tale.Mended)
	}
	said += "   In your file: " + one.here + "\n"
	if one.mend == nil {
		said += "   What to do: " +
			strings.ReplaceAll(one.write, "\n", "\n   ") + "\n"
	}
	return said
}

// block is what to write to mend all of some things at once. They are mended
// one after another in one copy, so that no line undoes another.
func (seen view) block(now []toldThing) string {
	after := seen.draft.copied()
	var which []string
	for i, one := range now {
		if one.mend != nil {
			one.mend(&after)
			which = append(which, fmt.Sprint(i+1))
		}
	}
	lines := changes(seen.draft, after)
	if lines == "" {
		return ""
	}
	return fmt.Sprintf("\nWHAT TO WRITE. This mends %s. Every number is "+
		"worked out already; copy the lines as they are.\n\n%s",
		strings.Join(which, " and "), lines)
}

// waiting is one line that names what is not said yet.
func waiting(later []toldThing) string {
	var names []string
	for _, one := range later {
		if !slices.Contains(names, one.tale.Name) {
			names = append(names, one.tale.Name)
		}
	}
	return fmt.Sprintf("\n%d more %s, for later: %s.\n", len(names),
		choose(len(names) == 1, "waits", "wait"), strings.Join(names, "; "))
}

// outlineAsk asks for the real car's outline, before anything is laid on the
// body. It is the author's to find, and may be left out.
const outlineAsk = "\nBefore that, if you can: this body is any car of its " +
	"kind, and the outline from the side is what makes it yours. Write down, " +
	"from what is published or from a drawing you trace yourself, how high the " +
	"top of the car is at eight to twelve places, and put it under known-by. " +
	"Each is [along, up]: along is 0 at the nose and 1 at the tail, up is 0 at " +
	"the road and 1 at the roof. Take the places where the line turns: the " +
	"front edge of the bonnet, the foot of the screen, the front and the back " +
	"of the roof, the foot of the rear glass, the end of the tail.\n" +
	"  outline: [[along,up],[along,up]]\nThe next run says where your body " +
	"leaves it.\n"

// next is said when nothing at this stage is wrong: what comes after it, and
// what went wrong there for somebody before.
func (seen view) next(at stage) string {
	now := book().Stages[at]
	if at == bare && seen.kind != nil && !seen.kind.Closed {
		now.Next = "Stand up the radiator ahead of the bonnet and the " +
			"screen behind it, and line the cockpit."
	}
	said := "\n" + now.Done + "\n\nWHAT TO DO NEXT: " + now.Next + "\n"
	if at == finish {
		return said
	}
	if at == bare && len(seen.draft.Outline) == 0 {
		said += outlineAsk
	}
	if seen.kind != nil {
		said += seen.warnings(at + 1)
	}
	after := seen.draft.copied()
	switch closed := seen.kind != nil && seen.kind.Closed; {
	case at == bare && closed:
		after.glaze(seen.doors(), "glass/screen", "glass/rear",
			"glass/side-front", "glass/side-rear")
	case at == glass:
		after.addLamps("front")
		after.addLamps("rear")
	}
	if lines := changes(seen.draft, after); lines != "" {
		said += "\nWHAT TO WRITE. Every number is worked out from your file.\n\n" +
			lines
	}
	if at >= glass {
		said += seen.stillKnown()
	}
	return said + "\nThen run this again on the same file.\n"
}

// warnings are a kind's tales of the stage that comes next.
func (seen view) warnings(at stage) string {
	said, count := "", 0
	for _, one := range seen.kind.Tales {
		if one.Code != "" || stageNamed(one.Stage) != at || count == sayMost {
			continue
		}
		count++
		said += fmt.Sprintf("- %s %s %s What mends it: %s\n", one.Did,
			one.Looked, one.Why, one.Mended)
	}
	if said == "" {
		return ""
	}
	return "\nWhat went wrong there before, on cars of this kind:\n" + said
}

// stillKnown names the things the car is known by that are not on yet.
func (seen view) stillKnown() string {
	missing := seen.draft.knownMissing()
	said := ""
	for _, one := range missing {
		said += fmt.Sprintf("- %s: no part is called %s yet. It is seen from "+
			"the %s.\n", one.Name, one.Part, one.Seen)
	}
	if given := len(seen.draft.known()); given < knownMany {
		said += fmt.Sprintf("- known-by has %d of its %d things: fill in the "+
			"others.\n", given, knownMany)
	}
	if said == "" {
		return ""
	}
	return "\nStill to come, of what people know this car by:\n" + said
}
