package assess

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/speech"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// SpeechFamily is the family name of the suite a talking face is assessed by.
const SpeechFamily = "speech"

// ErrSpeechSubject is a face with nothing to say, or no moments of its saying it.
var ErrSpeechSubject = errors.New("manufactory/assess: speech needs a line, a table and " +
	"at least two keys")

// The codes a talking face's findings carry.
const (
	// CodeLipsOpen is a closing sound that the lips never close for.
	CodeLipsOpen = "speech-lips-open"
	// CodeMouthFlutters is a mouth that opens and shuts faster than anybody can.
	CodeMouthFlutters = "speech-flutter"
	// CodePastRange is a jaw, or anything else, past where it goes.
	CodePastRange = "speech-past-range"
	// CodeDeadFace is a face that does nothing while the mouth talks on.
	CodeDeadFace = "speech-dead-face"
	// CodeRestless is a mouth that moves in a silence.
	CodeRestless = "speech-restless"
)

// The suite's limits. They are picked.
const (
	openShare   = .12  // of a control's range, that a closure may be missed by
	openBeside  = .035 // seconds beside a closure that it may still land in
	flutterMost = 9    // times a second that a mouth opens; quick talk has six
	flutterDeep = .10  // of a control's range, for an opening to count
	deadLong    = 3.0  // seconds of talk that a face may do nothing in
	deadLeast   = .05  // of a control's range, for it to have done something
	restShare   = .15  // of a control's range, that a mouth at rest may be off by
	restBeside  = .30  // seconds after talk that it may take to come to rest
	restBreath  = .65  // seconds before talk that belong to the breath
)

// SpokenPart is the Value of a talking face's part: what was said, by whose table,
// and the moments of the face that said it, whoever made them.
type SpokenPart struct {
	Line  speech.Line
	Table *speech.Table
	Keys  []speech.Key
}

// SpokenSubject is a face that says a line, for the speech suite. A finding's
// place is its time: X is seconds.
func SpokenSubject(part SpokenPart) (sassess.Subject, error) {
	if part.Table == nil || len(part.Keys) < 2 || part.Line.Check() != nil {
		return nil, ErrSpeechSubject
	}
	return SubjectFromParts("a talking face", []sassess.PartRef{{Path: "face",
		Bounds: maths.Box{Max: maths.V(part.Line.Long, 1, 1)}, Value: part}})
}

// SpeechSuite is the checks a talking face is assessed by.
func SpeechSuite() (sassess.Suite, error) {
	var checks []sassess.Criterion
	for _, one := range []struct {
		code  string
		check func(string, SpokenPart) ([]sassess.Finding, error)
	}{
		{CodeLipsOpen, unshut}, {CodeMouthFlutters, fluttering}, {CodePastRange, pastRange},
		{CodeDeadFace, deadFaced}, {CodeRestless, restless},
	} {
		criterion, err := sassess.NewCriterion(SpeechFamily+"."+one.code,
			func(_ context.Context, subject sassess.Subject) ([]sassess.Finding, error) {
				var all []sassess.Finding
				for _, ref := range subject.Parts() {
					if part, ok := ref.Value.(SpokenPart); ok {
						found, err := one.check(ref.Path, part)
						if err != nil {
							return nil, err
						}
						all = append(all, found...)
					}
				}
				return all, nil
			})
		if err != nil {
			return sassess.Suite{}, err
		}
		checks = append(checks, criterion)
	}
	return sassess.NewSuite(SpeechFamily, checks...)
}

// spokenFinding is one finding about a face at a time.
func spokenFinding(path, code string, severity sassess.Severity, at float64,
	measured sassess.Measurement, message, hint string,
) sassess.Finding {
	const about = .25 // seconds either way
	return sassess.Finding{Code: code, Severity: severity, PartPath: path,
		Region: sassess.PointRegion(maths.V(at, 0, 0), about), Measurement: measured,
		Message: message, Hint: hint}
}

// unshut finds closing sounds that no moment of the face is shut for.
func unshut(path string, part SpokenPart) ([]sassess.Finding, error) {
	closures, err := part.Table.Closures(part.Line)
	if err != nil {
		return nil, err
	}
	var found []sassess.Finding
	for _, one := range closures {
		least, by := math.Inf(1), ""
		for _, key := range part.Keys {
			if key.At < one.From-openBeside || key.At > one.To+openBeside {
				continue
			}
			worst, which := 0.0, ""
			for _, control := range slices.Sorted(maps.Keys(one.Held)) {
				off := math.Abs(key.Moves[control]-one.Held[control]) / part.Table.Most(control)
				if off > worst {
					worst, which = off, control
				}
			}
			if worst < least {
				least, by = worst, which
			}
		}
		if least <= openShare {
			continue
		}
		at := (one.From + one.To) / 2
		if math.IsInf(least, 1) {
			found = append(found, spokenFinding(path, CodeLipsOpen, sassess.SeverityViolation, at,
				sassess.Measurement{Quantity: "keys", Limit: 1, Minimum: true},
				fmt.Sprintf("no key is near the closing sound of %q at %.2f s", one.Word, at),
				"set keys no farther apart than a picture of the film, 0.0417 s"))
			continue
		}
		found = append(found, spokenFinding(path, CodeLipsOpen, sassess.SeverityViolation, at,
			sassess.Measurement{Quantity: by, Unit: "share", Measured: least, Limit: openShare},
			fmt.Sprintf("the lips never close for %q at %.2f s: %s is off by %.0f%% of its range",
				one.Word, at, by, 100*least),
			fmt.Sprintf("hold %s at %.2g from %.2f to %.2f s, whatever the sounds beside it do",
				by, one.Held[by], one.From, one.To)))
	}
	return found, nil
}

// openings are the times at which a control stands highest between two lows.
func openings(keys []speech.Key, control string, deep float64) []float64 {
	var all []float64
	low, high, at, rising := math.Inf(1), math.Inf(-1), 0.0, false
	for _, key := range keys {
		amount := key.Moves[control]
		if amount > high {
			high, at = amount, key.At
		}
		low = min(low, amount)
		switch {
		case !rising && amount-low > deep:
			rising, high, at = true, amount, key.At
		case rising && high-amount > deep:
			all = append(all, at)
			rising, low, high = false, amount, amount
		}
	}
	return all
}

// fluttering finds a mouth that opens more often in a second than one can.
func fluttering(path string, part SpokenPart) ([]sassess.Finding, error) {
	var found []sassess.Finding
	for _, control := range part.Table.Mouth() {
		deep := flutterDeep * part.Table.Most(control)
		if control == part.Table.Jaw.Control {
			deep = flutterDeep * part.Table.Jaw.Talks
		}
		all := openings(part.Keys, control, deep)
		for i := range all {
			last := i + flutterMost
			if last >= len(all) || all[last]-all[i] > 1 {
				continue
			}
			found = append(found, spokenFinding(path, CodeMouthFlutters, sassess.SeverityWarning,
				all[i], sassess.Measurement{Quantity: "openings", Unit: "a second",
					Measured: flutterMost + 1, Limit: flutterMost},
				fmt.Sprintf("%s opens more than %d times in the second from %.2f s", control,
					flutterMost, all[i]),
				"leave out every second key, or smooth the loudness it goes by over 0.06 s: "+
					"a fast sound does not get all the way, and only closures must"))
			break
		}
	}
	return found, nil
}

// pastRange finds controls that go farther than the creature's table lets them.
func pastRange(path string, part SpokenPart) ([]sassess.Finding, error) {
	var found []sassess.Finding
	for _, control := range slices.Concat(part.Table.Mouth(), part.Table.Living()) {
		most, farthest, when := part.Table.Most(control), 0.0, 0.0
		for _, key := range part.Keys {
			amount := key.Moves[control]
			if off := max(amount-most, -amount); off > farthest {
				farthest, when = off, key.At
			}
		}
		const slight = 1e-6
		if farthest <= slight {
			continue
		}
		found = append(found, spokenFinding(path, CodePastRange, sassess.SeverityViolation, when,
			sassess.Measurement{Quantity: control, Measured: most + farthest, Limit: most},
			fmt.Sprintf("%s goes %.2g past its range of 0 to %.2g at %.2f s", control, farthest,
				most, when),
			fmt.Sprintf("hold it at %.2g; for a louder voice open the lips and lift the brows "+
				"besides, and not the jaw alone", most)))
	}
	return found, nil
}

// deadFaced finds talk that nothing but the mouth goes with.
func deadFaced(path string, part SpokenPart) ([]sassess.Finding, error) {
	living := part.Table.Living()
	if len(living) == 0 {
		return nil, nil // a creature with nothing to do it with
	}
	for _, spoken := range part.Line.Spoken() {
		for from := spoken[0]; from+deadLong <= spoken[1]; from += deadLong / 2 {
			most := 0.0
			for _, control := range living {
				low, high := math.Inf(1), math.Inf(-1)
				for _, key := range part.Keys {
					if key.At >= from && key.At <= from+deadLong {
						low, high = min(low, key.Moves[control]), max(high, key.Moves[control])
					}
				}
				most = max(most, (high-low)/part.Table.Most(control))
			}
			if most >= deadLeast {
				continue
			}
			return []sassess.Finding{spokenFinding(path, CodeDeadFace, sassess.SeverityWarning,
				from+deadLong/2, sassess.Measurement{Quantity: "moves", Unit: "share",
					Measured: max(0, most), Limit: deadLeast, Minimum: true},
				fmt.Sprintf("the mouth talks from %.1f to %.1f s, and nothing else in the face moves",
					from, from+deadLong),
				fmt.Sprintf("raise %s by 0.2 to 0.3 a twentieth of a second before the syllable that "+
					"carries the sense, once in a second or less, and blink in the pauses", living[0]))}, nil
		}
	}
	return nil, nil
}

// restless finds a mouth that is not quiet in a silence. A breath is no silence.
func restless(path string, part SpokenPart) ([]sassess.Finding, error) {
	ends, spoken := 0.0, part.Line.Spoken()
	for i := range len(spoken) + 1 {
		from, to := ends+restBeside, part.Line.Long
		if i < len(spoken) {
			to, ends = spoken[i][0]-restBreath, spoken[i][1]
		}
		for _, key := range part.Keys {
			if key.At < from || key.At > to {
				continue
			}
			for _, control := range part.Table.Mouth() {
				off := key.Moves[control] / part.Table.Most(control)
				if off <= restShare {
					continue
				}
				return []sassess.Finding{spokenFinding(path, CodeRestless, sassess.SeverityAdvisory,
					key.At, sassess.Measurement{Quantity: control, Unit: "share", Measured: off,
						Limit: restShare},
					fmt.Sprintf("nobody talks at %.2f s, and %s is at %.0f%%", key.At, control, 100*off),
					"let the mouth come to rest within 0.3 s of the last sound; a look or a smile is "+
						"another layer, over it")}, nil
			}
		}
	}
	return nil, nil
}
