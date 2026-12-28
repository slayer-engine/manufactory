package barber

// Fault is something wrong with a head of hair that somebody who saw it would
// say at once.
type Fault struct {
	Name, Says string
	// Mend is what to change.
	Mend string
}

// The names of the faults.
const (
	Helmet       = "helmet"
	Spikes       = "spikes"
	Frizz        = "frizz"
	WigLine      = "wig-line"
	SquareTemple = "square temple"
	SeenScalp    = "seen scalp"
	WideParting  = "wide parting"
	Strips       = "strips"
	OneLength    = "all one length"
	ThroughSkin  = "through the ear"
	OverFace     = "over the face"
)

// faultRow is a fault, and when a reading of a cut has it.
type faultRow struct {
	Fault
	has func(Cut, Reading) bool
}

// Where a reading's numbers begin to be faults. They were set by reading every
// cut worn every way on a usual woman and man, and lie a little outside all of
// those: the comments say how near the nearest came.
const (
	smoothest = .4   // millimetres an outline departs from smooth; .43
	roughest  = 6    // the same, the other way; 4.1
	apart     = .45  // how alike neighbouring hairs run
	thickest  = .4   // the first hairs' thickness, for the rest's; .11
	squarest  = 24   // millimetres a temple stands out; 19
	barest    = .5   // how much of the light is stopped; .69
	widest    = 3.5  // millimetres of scalp along a parting; 2
	farthest  = 12   // millimetres of crop between long pieces; 0
	alike     = 1.5  // times the short hairs the long ones are; 2.5
	deepest   = .003 // the share of places under some skin; .0008
	crossing  = .01  // the share of hairs that cross the face; .0002
)

// faultRows are all the faults this package can find by itself.
var faultRows = []faultRow{
	{Fault{Helmet, "its outline is as smooth as a ball's",
		"wear it another way, or give the cut less body"},
		func(_ Cut, read Reading) bool { return read.full() && read.Rough < smoothest }},
	{Fault{Spikes, "single hairs stand straight out of the outline",
		"look at what the hair lies on: a hole there, or an ear nobody was told of"},
		func(_ Cut, read Reading) bool { return read.Rough > roughest }},
	{Fault{Frizz, "every hair goes its own way, and all of it is a cap of noise",
		"let the hairs of a lock wind together, with fewer strays"},
		func(_ Cut, read Reading) bool { return read.full() && read.Together < apart }},
	{Fault{WigLine, "it is as thick at its first hair as a finger's breadth in",
		"let the hairline thin out"},
		func(_ Cut, read Reading) bool { return read.Front > thickest }},
	{Fault{SquareTemple, "the hairline runs level to the temple and turns a corner",
		"let it come down from the forehead in a curve"},
		func(_ Cut, read Reading) bool { return read.Corner > squarest }},
	{Fault{SeenScalp, "skin shows where the hair was left long",
		"longer hair there, or a lower fade"},
		func(_ Cut, read Reading) bool { return read.full() && read.Cover < barest }},
	{Fault{WideParting, "the parting is a stripe of scalp and not a line",
		"part it where the hair is longer, or wear it with less lift"},
		func(_ Cut, read Reading) bool { return read.Part > widest }},
	{Fault{Strips, "the fringe and the locks hang apart, with crop between them",
		"give the cut a rim"},
		func(_ Cut, read Reading) bool { return read.Gap > farthest }},
	{Fault{OneLength, "its layers are all alike",
		"a shorter crown, or a longer nape"},
		func(cut Cut, read Reading) bool { return cut.Line == nil && read.Layers < alike }},
	{Fault{ThroughSkin, "hairs run inside the skin or an ear",
		"more body, or less turn at the ends"},
		func(_ Cut, read Reading) bool { return read.Through > deepest }},
	{Fault{OverFace, "long hair that is no fringe hangs over the eyes",
		"a parting, or more of the cut's open"},
		func(_ Cut, read Reading) bool { return read.Face > crossing }},
}

// full says that the crown was left long, so that hair covers the whole head. A
// cropped head is meant to show its shape and some of its scalp.
func (read Reading) full() bool { return read.Long["crown"]*mm > cropped }

// AllFaults lists every fault the barber can find, for a guide to teach.
func AllFaults() []Fault {
	var made []Fault
	for _, row := range faultRows {
		made = append(made, row.Fault)
	}
	return made
}

// Faults are what is wrong with a head of hair in this style that measures so.
func (wear Wear) Faults(read Reading) ([]Fault, error) {
	made, err := wear.style()
	if err != nil {
		return nil, err
	}
	var faults []Fault
	for _, row := range faultRows {
		if row.has(made.cut, read) {
			faults = append(faults, row.Fault)
		}
	}
	return faults, nil
}
