package manufacture

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/bioforms/way"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A thing made in code has parts with no names, and they are fused by
// material before anyone sees them. A finding against such a part is of no
// use to whoever must mend it, so while a thing is assessed each part
// remembers the line of code that made it.

// madeAt is where in the code a part was made.
type madeAt struct {
	function, file string
	line           int
}

// remembering counts the things being assessed; parts are stamped while it
// is not nought, and cost nothing otherwise.
var remembering atomic.Int32

// whereMade is the nearest caller that is not one of the shared builders.
func whereMade() madeAt {
	if remembering.Load() == 0 {
		return madeAt{}
	}
	const deep, own = 12, 2 // frames read, and the two that are this and add
	var frames [deep]uintptr
	walk := runtime.CallersFrames(frames[:runtime.Callers(own, frames[:])])
	for {
		frame, more := walk.Next()
		name := frame.Function[strings.LastIndex(frame.Function, "/")+1:]
		if !strings.Contains(name, "instrumentAssembly)") &&
			!strings.HasSuffix(name, ".whereMade") {
			// drop the package, the receiver and the closure's number
			fields := strings.Split(strings.TrimPrefix(name, "manufacture."), ".")
			short := fields[0]
			if strings.HasPrefix(short, "(") && len(fields) > 1 {
				short = fields[1]
			}
			return madeAt{function: short, file: path.Base(frame.File),
				line: frame.Line}
		}
		if !more {
			return madeAt{}
		}
	}
}

// AssessKind assesses anything that can be made. A vehicle has its own
// suite; of everything else each part is asked whether it is cut into
// flats, buried or floating, and is named by its material and by the line
// that made it.
func AssessKind(ctx context.Context, row Kind) (sassess.Report, error) {
	if profile, err := vehicleProfileOf(row); err == nil &&
		len(profile.parts) > 0 {
		return AssessVehicle(ctx, row, massess.VehicleOptions{})
	}
	rounds, solids, err := kindRefs(row)
	if err != nil {
		return sassess.Report{}, err
	}
	var found []sassess.Finding
	for _, one := range []struct {
		refs  []sassess.PartRef
		build func() (sassess.Criterion, error)
	}{{rounds, massess.RoundnessCriterion}, {solids, massess.ShowingCriterion}} {
		if len(one.refs) == 0 {
			continue
		}
		subject, err := massess.SubjectFromParts(row.name, one.refs)
		if err != nil {
			return sassess.Report{}, err
		}
		criterion, err := one.build()
		if err != nil {
			return sassess.Report{}, err
		}
		more, err := criterion.Assess(ctx, subject)
		if err != nil {
			return sassess.Report{}, err
		}
		found = append(found, more...)
	}
	walked, err := walkFindings(row)
	if err != nil {
		return sassess.Report{}, err
	}
	swum, err := swimFindings(row)
	if err != nil {
		return sassess.Report{}, err
	}
	const first = 1 // a report's passes are counted from one
	return sassess.NewReport("kind", row.name, first,
		slices.Concat(toldOnce(found), walked, swum)), nil
}

// swimFindings is what is wrong with the way an animal swims; none for a thing
// that does not swim.
func swimFindings(row Kind) ([]sassess.Finding, error) {
	swimmer, swims := row.how.(whaleSwimmer)
	if !swims {
		return nil, nil
	}
	faults, err := swimmer.faults()
	return faultsFound(row.name+"/swims", faults), err
}

// faultsFound is the faults of an animal's way as findings, each said with when
// it is and what to change.
func faultsFound(part string, faults []way.Fault) []sassess.Finding {
	found := make([]sassess.Finding, 0, len(faults))
	for _, fault := range faults {
		found = append(found, sassess.Finding{Code: fault.Code,
			Severity: sassess.SeverityViolation, PartPath: part,
			Message: fmt.Sprintf("from %.1f to %.1f s, worst at %.1f: %s",
				fault.From, fault.Until, fault.Most, fault.Said),
			Hint: fault.Hint})
	}
	return found
}

// copyNumber is what tells one copy of a part in a recipe from the next.
var copyNumber = regexp.MustCompile(`[0-9]+`)

// toldOnce keeps one finding for all the parts that one line of code makes
// with the same fault, and says how many there are.
func toldOnce(found []sassess.Finding) []sassess.Finding {
	var kept []sassess.Finding
	var count []int
	at := map[string]int{}
	for _, one := range found {
		name, _, _ := strings.Cut(one.PartPath, "#")
		if !strings.Contains(name, "(") {
			// blade-1 and blade-2 are the same trouble twice
			name = copyNumber.ReplaceAllString(name, "N")
		}
		key := one.Code + "|" + name
		if index, seen := at[key]; seen {
			count[index]++
			continue
		}
		at[key] = len(kept)
		one.Hint = strings.ReplaceAll(one.Hint, ", or write faceted: true if "+
			"you want the flats", madeBy(name))
		kept, count = append(kept, one), append(count, 0)
	}
	for i, more := range count {
		if more > 0 {
			kept[i].Message += fmt.Sprintf(" (and %d more it makes)", more)
		}
	}
	return kept
}

// madeBy says where to go to change a part.
func madeBy(name string) string {
	if strings.Contains(name, "(") {
		return "; the line named made it"
	}
	return "; its path is its ids in the recipe"
}

// Family is the code or data a kind is made by, for gathering what is
// mended together.
func Family(row Kind) string {
	return strings.TrimPrefix(fmt.Sprintf("%T", row.how), "manufacture.")
}

// kindRefs are a made thing's parts, each on its own, as the flats check
// and the showing checks read them.
func kindRefs(row Kind) (rounds, solids []sassess.PartRef, err error) {
	remembering.Add(1)
	defer remembering.Add(-1)
	made, err := Make(row, Sow(1))
	if err != nil {
		return nil, nil, err
	}
	add := func(name string, piece thing.Thing, flats bool) {
		if piece.Motion == nil {
			piece.Motion = thing.Still(maths.Local())
		}
		pieces := []thing.Thing{piece}
		rounds = appendRound(rounds, name, massess.RoundPart{Faceted: flats},
			pieces)
		value := massess.SolidPart{Works: len(made.called) > 0}
		solidPieces(&value, pieces)
		value.Glass = piece.Material != nil && (piece.Attrs.Clear ||
			strings.Contains(strings.ToLower(piece.Material.Name), "glass"))
		solids = appendSolid(solids, name, value)
	}
	grouped := map[slot]bool{}
	for of, group := range made.groups {
		grouped[of] = true
		add(fmt.Sprintf("%s (repeated)", made.lookName(of)), thing.Thing{
			Shape: group, Material: made.dressed[of],
			Motion: thing.Still(maths.Local())}, false)
	}
	for i, one := range made.parts {
		if grouped[one.of] {
			continue
		}
		skin, err := one.ownMesh()
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", one.name(made, i), err)
		}
		add(one.name(made, i), thing.Thing{Shape: skin,
			Material: made.dressed[one.of], Motion: thing.Still(one.space)},
			meansFlats(one.shape))
	}
	// a shut mouth rightly hides an animal's teeth
	_, swims := row.how.(whaleSwimmer)
	for i, one := range made.native {
		if swims && i > 0 {
			break
		}
		name := "surface"
		if len(made.called) == len(made.native) {
			name = made.called[i]
		} else if one.Material != nil && one.Material.Name != "" {
			name = one.Material.Name
		}
		add(fmt.Sprintf("%s#%d", name, i), one, false)
	}
	return rounds, solids, nil
}

// flatForm is a shape whose flats are wanted: a building's sides, or the
// tubes a rocket's bell is made of. It is not asked to be round.
type flatForm interface{ flats() }

// meansFlats is whether a shape's flats are wanted, however it is shaded.
func meansFlats(shape form) bool {
	if bent, ok := shape.(bentShape); ok {
		shape = bent.form
	}
	_, wanted := shape.(flatForm)
	return wanted
}

// lookName is what a matter is called.
func (made good) lookName(of slot) string {
	if look := made.dressed[of]; look != nil && look.Name != "" {
		return look.Name
	}
	return fmt.Sprintf("matter-%d", of)
}

// name says which part this is, in words that find it: what makes it, and
// at which line, then its matter and its number.
func (one part) name(made good, index int) string {
	if one.made.line == 0 {
		return fmt.Sprintf("%s#%d", made.lookName(one.of), index)
	}
	return fmt.Sprintf("%s (%s:%d, %s)#%d", one.made.function, one.made.file,
		one.made.line, made.lookName(one.of), index)
}
