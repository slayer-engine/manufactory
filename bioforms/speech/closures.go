package speech

// Closure is a sound that a mouth must make to have said it at all: the lips shut
// for an M, or the lower one on the teeth for an F. An ear forgives a great deal,
// and an eye does not forgive those.
type Closure struct {
	// Word is what it is in, and Shape which of the two it is.
	Word, Shape string
	From, To    float64
	// Held is where each control must be for it, of those that matter.
	Held map[string]float64
}

// Closures are those of a line, as this creature makes them. One that says nothing
// of its lips has only its jaw to shut, and no F.
func (table *Table) Closures(line Line) ([]Closure, error) {
	book, err := theSounds()
	if err != nil {
		return nil, err
	}
	var all []Closure
	for _, word := range line.Words {
		spans, err := book.said(word)
		if err != nil {
			return nil, err
		}
		for _, one := range spans {
			lips := table.Shapes[one.shape.Name]
			if one.shape.Lands < 1 || one.shape.Name != Shut && lips == nil {
				continue
			}
			held := map[string]float64{}
			for control := range lips {
				held[control], _ = table.asked(one.shape, control)
			}
			held[table.Jaw.Control], _ = table.asked(one.shape, table.Jaw.Control)
			all = append(all, Closure{Word: word.Text, Shape: one.shape.Name,
				From: one.from, To: one.to, Held: held})
		}
	}
	return all, nil
}

// Spoken are the stretches of a line in which somebody talks, from pause to pause,
// each from a time to a time in seconds.
func (line Line) Spoken() [][2]float64 {
	var all [][2]float64
	for _, word := range line.Words {
		if last := len(all) - 1; last >= 0 && word.From-all[last][1] < pause {
			all[last][1] = word.To
			continue
		}
		all = append(all, [2]float64{word.From, word.To})
	}
	return all
}
