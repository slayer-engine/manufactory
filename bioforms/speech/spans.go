package speech

// span is a stretch of a line with one shape, in seconds.
type span struct {
	from, to float64
	shape    *Shape
	// stress is how hard it is said, nought to one, and faint how much less it
	// holds than its shape does, one being as firmly.
	stress, faint float64
	// told says that somebody timed this sound, and that it is not only guessed at
	// by the voice.
	told bool
}

// long is how many seconds it lasts.
func (one span) long() float64 { return one.to - one.from }

// phrase is a stretch of speech between two breaths. Inhales is when its breath
// begins, and that is its own beginning where there is no time for one.
type phrase struct {
	inhales, from, to float64
}

// The gaps between words, in seconds.
const (
	// pause is the shortest that is a pause, with a breath in it.
	pause = .30
	// joined is the longest that is none at all.
	joined = .05
	// quiet is how long before and after a line its silence is taken to go on.
	quiet = 10.0
)

// spansOf is a line as the shapes it goes through, silence and breaths among
// them, and its phrases.
func (book *sounds) spansOf(line Line) (all []span, phrases []phrase, err error) {
	last := -quiet
	for _, word := range line.Words {
		gap := word.From - max(0, last)
		if last < 0 || gap >= pause {
			inhales, before := book.paused(last, word.From, gap)
			all = append(all, before...)
			phrases = append(phrases, phrase{inhales: inhales, from: word.From})
		} else if gap > joined {
			all = append(all, span{from: last, to: word.From, shape: book.Shapes[Rest],
				faint: (gap - joined) / (pause - joined)})
		}
		said, err := book.said(word)
		if err != nil {
			return nil, nil, err
		}
		all = append(all, said...)
		last = word.To
		phrases[len(phrases)-1].to = last
	}
	return append(all, span{from: last, to: line.Long + quiet, shape: book.Shapes[Rest],
		faint: 1}), phrases, nil
}

// paused is the silence from one time to a word, and the breath at its end if
// there is room for one. Gap is how much of it is in the line.
func (book *sounds) paused(from, to, gap float64) (inhales float64, made []span) {
	const (
		share, most = .8, .55 // of the gap that a breath takes, and seconds
		ready       = .05     // seconds between the breath and the voice
	)
	if gap < pause {
		return to, []span{{from: from, to: to, shape: book.Shapes[Rest], faint: 1}}
	}
	inhales = to - min(most, share*gap)
	return inhales, []span{{from: from, to: inhales, shape: book.Shapes[Rest], faint: 1},
		{from: inhales, to: to - ready, shape: book.Shapes[Inhale], faint: 1}}
}

// said is a word as spans. The first of two vowels that are written as one sound
// has the most of its time, and any others share it alike.
func (book *sounds) said(word Word) ([]span, error) {
	if len(word.Sounds) == 0 {
		return []span{{from: word.From, to: word.To, shape: book.Shapes[loose], faint: 1}}, nil
	}
	const first = .6
	var all []span
	for _, sound := range word.Sounds {
		shapes, stress, err := book.spelt(sound.Written)
		if err != nil {
			return nil, err
		}
		share := 1 / float64(len(shapes))
		glides := len(shapes) == 2 && shapes[0].Vowel && shapes[1].Vowel
		at := sound.From
		for i := range shapes {
			part := share
			if glides {
				part = [2]float64{first, 1 - first}[i]
			}
			next := at + part*(sound.To-sound.From)
			all = append(all, span{from: at, to: next, shape: &shapes[i], stress: stress,
				faint: 1, told: true})
			at = next
		}
	}
	return all, nil
}
