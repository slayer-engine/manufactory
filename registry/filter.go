package registry

import "iter"

// Verdict is what a filter says of one entry.
type Verdict int

// The three verdicts. A filter that cannot tell says Unsure, never Keep.
const (
	// Drop is a known non-match, or an attribute that does not apply.
	Drop Verdict = iota
	// Keep is a known match.
	Keep
	// Unsure is that the entry has the attribute and it is unknown.
	Unsure
)

// Filter is a plain function of an entry: keep it, drop it, or say it
// cannot tell.
type Filter func(*Entry) Verdict

// Result is what Select found: the entries every filter kept, and how
// many it set aside because a filter could not tell.
type Result struct {
	Kept     []*Entry
	SetAside int
}

// Select keeps the entries every filter keeps. One a filter drops is
// gone, even when another filter cannot tell. One that no filter drops
// and some filter cannot tell is counted in SetAside, so a question never
// quietly loses half its answer.
func Select(entries iter.Seq[*Entry], filters ...Filter) Result {
	var result Result
	for entry := range entries {
		switch verdictOf(entry, filters) {
		case Keep:
			result.Kept = append(result.Kept, entry)
		case Unsure:
			result.SetAside++
		}
	}
	return result
}

// verdictOf runs every filter on an entry: Drop if any drops, else
// Unsure if any cannot tell, else Keep.
func verdictOf(entry *Entry, filters []Filter) Verdict {
	verdict := Keep
	for _, filter := range filters {
		switch filter(entry) {
		case Drop:
			return Drop
		case Unsure:
			verdict = Unsure
		}
	}
	return verdict
}

// combine is the verdict of two verdicts both of which must hold.
func combine(left, right Verdict) Verdict {
	if left == Drop || right == Drop {
		return Drop
	}
	if left == Unsure || right == Unsure {
		return Unsure
	}
	return Keep
}

// LivesAt keeps what lives at a place in an era: its range holds the
// place and its era overlaps. Pass Present for now.
func LivesAt(place Place, era Era) Filter {
	return func(entry *Entry) Verdict {
		return combine(rangeVerdict(entry.Range(), place),
			eraVerdict(entry.Era(), era))
	}
}

// rangeVerdict is whether an answer's range holds a place.
func rangeVerdict(answer Answer[Range], place Place) Verdict {
	where, known := answer.Get()
	switch {
	case answer.State == Unknown:
		return Unsure
	case known && where.Contains(place):
		return Keep
	default:
		return Drop
	}
}

// eraVerdict is whether an answer's era overlaps the one asked.
func eraVerdict(answer Answer[Era], era Era) Verdict {
	when, known := answer.Get()
	switch {
	case answer.State == Unknown:
		return Unsure
	case known && when.Overlaps(era):
		return Keep
	default:
		return Drop
	}
}

// Flowering keeps what is in bloom on a date at a place, by
// gophernology's bloom status. What does not flower, a machine, is
// dropped; what cannot say is unsure. It asks the phenology once.
func Flowering(place Place, date Date) Filter {
	return func(entry *Entry) Verdict {
		season := entry.Season(place, date)
		blooming, known := bloomingIn(season)
		return foliageVerdict(season, blooming, known)
	}
}

// Leafing keeps what is in a leaf stage on a date at a place, by
// gophernology's leaf stage. What has no leaves, a machine, is dropped;
// what cannot say is unsure. It asks the phenology once.
func Leafing(place Place, date Date, stage LeafStage) Filter {
	return func(entry *Entry) Verdict {
		season := entry.Season(place, date)
		leafing, known := leafingIn(season, stage)
		return foliageVerdict(season, leafing, known)
	}
}

// foliageVerdict is the verdict of a question put to a season already
// asked for: what the question does not apply to is dropped, what
// cannot say is unsure, and the rest is kept when it matches.
func foliageVerdict(season Answer[Foliage], matches, known bool) Verdict {
	switch {
	case season.State == NotApplicable:
		return Drop
	case !known:
		return Unsure
	case matches:
		return Keep
	default:
		return Drop
	}
}

// OfClass keeps what is built to a racing class: every J, whoever drew her. What
// is built to another or to none is dropped.
func OfClass(class string) Filter {
	return func(entry *Entry) Verdict {
		if built, known := entry.Class().Get(); known && built == class {
			return Keep
		}
		return Drop
	}
}

// Powers keeps what powers something at or under a kind path: the
// engines that power fixed-wing aircraft. What powers nothing is
// dropped; what has no power relation known is unsure.
func (found *Registry) Powers(path string) Filter {
	return func(entry *Entry) Verdict {
		targets := entry.Powers()
		names, known := targets.Get()
		switch {
		case targets.State == Unknown:
			return Unsure
		case known && found.anyUnder(names, path):
			return Keep
		default:
			return Drop
		}
	}
}

// anyUnder says whether any of the named entries is at or under a path.
func (found *Registry) anyUnder(names []string, path string) bool {
	for _, name := range names {
		if target, known := found.Named(name); known &&
			under(target.kind, path) {
			return true
		}
	}
	return false
}
