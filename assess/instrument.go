package assess

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/manufactory/cluster/scale"
	"github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	"github.com/slayer-engine/ninjafilm/display/segment"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// InstrumentFamily is the family name of the instrument suite's
// reports.
const InstrumentFamily = "instrument"

// ErrInstrument is an instrument that cannot be assessed at all: one
// that does not validate, or options that make no sense. A gauge
// that is merely hard to read is not an error; it is a finding.
var ErrInstrument = errors.New("manufactory/assess: instrument")

// The codes of the instrument suite's findings. Each names one thing
// an instrument's maker can change.
const (
	// CodeNumeralSmall is numerals too small for their dial.
	CodeNumeralSmall = "numeral-small"
	// CodeTicksCrowded is ticks too close together to tell apart.
	CodeTicksCrowded = "ticks-crowded"
	// CodeTicksMany is a scale with more ticks than a dial can hold.
	CodeTicksMany = "ticks-many"
	// CodeStrokeNone is a tick or a band with no width to draw.
	CodeStrokeNone = "stroke-none"
	// CodeMarkOffFace is a dial that reaches past the face.
	CodeMarkOffFace = "mark-off-face"
	// CodeNeedleShort is a needle that stops well short of its ticks.
	CodeNeedleShort = "needle-short"
	// CodeNeedleLong is a needle that reaches past its dial.
	CodeNeedleLong = "needle-long"
	// CodeNeedlePegged is a needle held at an end of its scale.
	CodeNeedlePegged = "needle-pegged"
	// CodeSignalUnbound is a part whose signal was not given.
	CodeSignalUnbound = "signal-unbound"
	// CodePartOffFace is a part that reaches past the face.
	CodePartOffFace = "part-off-face"
	// CodePartsCollide is two parts set into the same place.
	CodePartsCollide = "parts-collide"
	// CodeRegionDead is a region of a readout that never lights.
	CodeRegionDead = "region-dead"
	// CodeRegionSmall is a region too small to see.
	CodeRegionSmall = "region-small"
	// CodeDigitsOverflow is a number too long for its cells.
	CodeDigitsOverflow = "digits-overflow"
	// CodeContrastLow is ink too near the colour of its ground.
	CodeContrastLow = "contrast-low"
	// CodeOpeningCrowded is an opening cut too near another, or too
	// near the edge of the face, to leave a web of plate between.
	CodeOpeningCrowded = "opening-crowded"
	// CodeMarkInOpening is a tick, a numeral or a word printed where
	// the face plate is cut away, and so lost.
	CodeMarkInOpening = "mark-in-opening"
	// CodeBallProud is a horizon's ball standing so far through its
	// opening that it pushes needles and glass far forward.
	CodeBallProud = "ball-proud"
	// CodeBallDeep is a horizon's ball set so far behind its opening
	// that its cap reads as a flat disc down a hole.
	CodeBallDeep = "ball-deep"
	// CodeHorizonBare is a horizon with no fixed mark in front of it
	// to read the attitude against.
	CodeHorizonBare = "horizon-bare"
	// CodeOpeningPlain is a part seen through an opening whose ground
	// is so near the face's colour that only the edge shows it.
	CodeOpeningPlain = "opening-plain"
)

// The limits the suite uses when its options give none, and those it
// always uses. Each was picked by the cluster work, 2026-12-15, from
// panel gauges read at arm's length, and none is measured.
const (
	// instrumentNumeralShare is the least a numeral's height may be,
	// as a share of its dial's radius.
	instrumentNumeralShare = 0.08
	// instrumentTickGap is the least distance between neighbouring
	// ticks along the dial, in millimetres.
	instrumentTickGap = 0.8
	// instrumentContrast is the least ratio of luminance between ink
	// and ground.
	instrumentContrast = 3.0
	// instrumentMostTicks is the most ticks one scale may have.
	instrumentMostTicks = 400
	// instrumentShortShare is the least a needle's length may be, as
	// a share of the radius its ticks' inner ends stand on.
	instrumentShortShare = 0.9
	// instrumentSmallest is the least a readout region's shorter side
	// may be, in millimetres.
	instrumentSmallest = 0.3
	// instrumentLooks is how many times the span is looked at when no
	// step is given, its two ends included.
	instrumentLooks = 11
	// instrumentFlare is the weight added to each luminance in a
	// contrast ratio, as screens' contrast is counted.
	instrumentFlare = 0.05
	// instrumentWeb is the least plate left between two openings,
	// and between an opening and the edge of the face, in
	// millimetres. Picked by the cockpit work, 2026-12-15.
	instrumentWeb = 1.0
	// instrumentProud is the most a ball's cap may stand in front
	// of the back of the plate, as a share of its opening's
	// radius. Picked by the cockpit work, 2026-12-15: past a half,
	// the cap is a dome that pushes needles and glass far forward.
	instrumentProud = 0.5
	// instrumentDeep is the least a ball's cap may stand forward, as
	// a share of its opening's radius. Picked by the cockpit work,
	// 2026-12-15, from the first ball drawn, which sat wholly behind
	// its plate and read as a ball down a hole.
	instrumentDeep = 0.1
	// instrumentPlain is the least ratio of luminance between the
	// face and the ground of a part seen through an opening.
	// Picked by the cockpit work, 2026-12-15, from the first
	// counter drawn, whose window read only by its edge.
	instrumentPlain = 1.25
)

// The numbers the bodies below count in. Each is defined, being true
// by definition or by the specification above, and none is picked.
const (
	// instrumentMetres is how many metres a millimetre is.
	instrumentMetres = 0.001
	// instrumentHalf is one half, as in half a width.
	instrumentHalf = 0.5
	// instrumentHalfTurn is the degrees in half a turn, so that a
	// degree is pi over this many radians.
	instrumentHalfTurn = 180.0
	// instrumentRedWeight is the share of a colour's red in its
	// luminance, as linear light.
	instrumentRedWeight = 0.2126
	// instrumentGreenWeight is the share of its green.
	instrumentGreenWeight = 0.7152
	// instrumentBlueWeight is the share of its blue.
	instrumentBlueWeight = 0.0722
	// instrumentFullStop is the character that takes no cell.
	instrumentFullStop = "."
	// instrumentFaceFormat names a face by its place in the list.
	instrumentFaceFormat = "face-%d"
	// instrumentCase is the name of an instrument's own case part.
	instrumentCase = "case"
	// instrumentSignal is the kind of name a needle, card, tape,
	// counter or board reads, as the findings say it.
	instrumentSignal = "signal"
	// instrumentAttitude is the kind of name a horizon reads.
	instrumentAttitude = "attitude"
)

// The ids of the criteria, in the order the suite runs them.
const (
	instrumentNumeralsID = "instrument.numerals"
	instrumentTicksID    = "instrument.ticks"
	instrumentStrokesID  = "instrument.strokes"
	instrumentReachID    = "instrument.reach"
	instrumentLengthID   = "instrument.needle-length"
	instrumentTravelID   = "instrument.travel"
	instrumentPlacesID   = "instrument.places"
	instrumentReadoutsID = "instrument.readouts"
	instrumentContrastID = "instrument.contrast"
	instrumentOpeningsID = "instrument.openings"
	instrumentSeenID     = "instrument.seen"
)

// InstrumentOptions is what the instrument suite measures against.
// A limit of nought is the limit picked here. From and To are the
// span of the scene's time the suite looks across, and Step how far
// apart it looks; with no step it looks eleven times, evenly, and
// with no span it looks at From alone. Bound is what the instrument
// reads over that span.
type InstrumentOptions struct {
	MinNumeralShare float64 // numeral height over dial radius
	MinTickGapMM    float64 // between neighbouring ticks, on the dial
	MinContrast     float64 // luminance ratio of ink to ground
	MinWebMM        float64 // plate left beside an opening
	MaxProudShare   float64 // a ball's cap over its opening's radius
	MinProudShare   float64 // the least a ball's cap may stand forward
	From, To, Step  time.Duration
	Bound           cluster.Bound
}

// InstrumentSuite is the suite an instrument is assessed by. It never
// refuses an instrument for being odd: each criterion gives findings
// with a code, a severity, the part's name, where on the face it is,
// what was measured against what, and a hint of what to change.
//
// It is an ErrInstrument when a limit is below nought or not finite,
// To is before From, or Step is below nought. A subject not made by
// InstrumentSubject gives each criterion's error, wrapping
// ErrInvalidSubject.
//
// The criteria, in order, are those the functions below describe:
// numerals, ticks, strokes, the dial's reach, needles' lengths,
// needles' travel, parts' places, readouts, contrast, openings and
// what is seen through them.
//
// Each criterion looks at the instrument and then at each inset in
// it, in the inset's own frame and scheme, naming parts as
// InstrumentSubject does. Every limit is compared in millimetres, as
// the instrument is made, and only a finding's Region is in metres.
func InstrumentSuite(opts InstrumentOptions) (sassess.Suite, error) {
	if err := opts.check(); err != nil {
		return sassess.Suite{}, err
	}
	return sassess.NewSuite(InstrumentFamily,
		numeralCriterion(instrumentLimit(opts.MinNumeralShare,
			instrumentNumeralShare)),
		tickCriterion(instrumentLimit(opts.MinTickGapMM,
			instrumentTickGap)),
		strokeCriterion(),
		reachCriterion(),
		needleLengthCriterion(),
		travelCriterion(opts),
		placeCriterion(),
		readoutCriterion(opts),
		contrastCriterion(instrumentLimit(opts.MinContrast,
			instrumentContrast)),
		openingCriterion(instrumentLimit(opts.MinWebMM, instrumentWeb)),
		seenCriterion(instrumentLimit(opts.MaxProudShare,
			instrumentProud),
			instrumentLimit(opts.MinProudShare, instrumentDeep)),
	)
}

// instrumentLimit is the limit an option gives, or the one picked when
// the option is nought.
func instrumentLimit(given, picked float64) float64 {
	if given == 0 {
		return picked
	}
	return given
}

// check is nil for options that make sense, and otherwise an
// ErrInstrument saying which option is wrong and what it is.
func (opts InstrumentOptions) check() error {
	for _, limit := range []struct {
		field string
		value float64
	}{
		{"MinNumeralShare", opts.MinNumeralShare},
		{"MinTickGapMM", opts.MinTickGapMM},
		{"MinContrast", opts.MinContrast},
		{"MinWebMM", opts.MinWebMM},
		{"MaxProudShare", opts.MaxProudShare},
		{"MinProudShare", opts.MinProudShare},
	} {
		if math.IsNaN(limit.value) || math.IsInf(limit.value, 0) ||
			limit.value < 0 {
			return fmt.Errorf("%w: %s is %v, and a limit must be "+
				"a finite number not below nought",
				ErrInstrument, limit.field, limit.value)
		}
	}
	if opts.To < opts.From {
		return fmt.Errorf("%w: To %v is before From %v",
			ErrInstrument, opts.To, opts.From)
	}
	if opts.Step < 0 {
		return fmt.Errorf("%w: Step is %v, which is below nought",
			ErrInstrument, opts.Step)
	}
	return nil
}

// looks is the times the suite looks at the instrument: From alone
// when there is no span, From and each Step after it up to To when
// there is a step, and otherwise eleven evenly spaced times from From
// to To, both included.
func (opts InstrumentOptions) looks() []time.Duration {
	span := opts.To - opts.From
	switch {
	case span == 0:
		return []time.Duration{opts.From}
	case opts.Step > 0:
		var times []time.Duration
		for at := opts.From; at <= opts.To; at += opts.Step {
			times = append(times, at)
		}
		return times
	}
	times := make([]time.Duration, 0, instrumentLooks)
	for index := range instrumentLooks {
		along := float64(span) * float64(index) /
			float64(instrumentLooks-1)
		times = append(times,
			opts.From+time.Duration(math.Round(along)))
	}
	return times
}

// InstrumentSubject is an instrument as a subject to assess. Its
// space is the instrument's own, in metres: x to the right and y up
// on the face, the middle of the case at the origin, every part flat
// at z nought. Its bounds are the case's.
//
// Its parts are "case", whose value is the instrument itself, and
// one for each face, by the word face and its place in the list,
// "face-0", and for each needle, card, tape, counter, board, horizon,
// readout and chart by its name, each with the cluster value as its
// value.
//
// A part's bounds are the upright box it covers on the face at rest:
// a face's the circle of its dial's radius, a needle's the circle of
// its length about its pivot, a card's and a horizon's their circle,
// a counter's and a board's their whole row, and a tape's, a readout's
// and a chart's window their own size.
//
// An inset's parts follow under
// cluster.PartID of its name, moved to its place, its own "case"
// among them.
//
// It is an ErrInstrument when the instrument does not validate.
func InstrumentSubject(made cluster.Instrument) (sassess.Subject, error) {
	if err := made.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInstrument, err)
	}
	frames := instrumentFrames(made)
	var parts []sassess.PartRef
	for _, frame := range frames {
		for _, part := range frame.parts() {
			parts = append(parts, sassess.PartRef{
				Path: part.path,
				Bounds: instrumentBounds(frame.origin,
					part.shape.rect()),
				Value: part.value,
			})
		}
	}
	return instrumentSubject{
		partSubject: partSubject{
			name:   made.Name,
			bounds: parts[0].Bounds,
			parts:  parts,
		},
		frames: frames,
	}, nil
}

// instrumentSubject is the subject InstrumentSubject makes: the parts
// as any subject has them, and the instrument's frames, the
// instrument and each inset in it, which the criteria walk.
type instrumentSubject struct {
	partSubject
	frames []instrumentFrame
}

// instrumentShape is the ground a part covers on the face, in
// millimetres from the middle of the instrument it is in: where its
// middle is, how far it goes from there across and up, and whether it
// is a disc and not a box.
type instrumentShape struct {
	at         artwork.Point
	wide, tall float64
	round      bool
}

// instrumentRect is an upright box on the face, in millimetres, from
// its low corner to its high one.
type instrumentRect struct {
	low, high artwork.Point
}

// instrumentCircle is the shape of a disc of a radius about a place.
func instrumentCircle(at artwork.Point, radius float64) instrumentShape {
	return instrumentShape{at: at, wide: radius, tall: radius, round: true}
}

// instrumentBox is the shape of a box of a size about a place.
func instrumentBox(at artwork.Point, wide, tall float64) instrumentShape {
	return instrumentShape{
		at:   at,
		wide: wide * instrumentHalf,
		tall: tall * instrumentHalf,
	}
}

// instrumentCaseShape is the shape of a case about the middle: a disc
// when it is round and a box when it is square.
func instrumentCaseShape(box cluster.Case) instrumentShape {
	if box.Radius > 0 {
		return instrumentCircle(artwork.Point{}, box.Radius)
	}
	return instrumentBox(artwork.Point{}, box.Width, box.Height)
}

// rect is the upright box that holds the shape.
func (shape instrumentShape) rect() instrumentRect {
	return instrumentRect{
		low: artwork.Point{
			X: shape.at.X - shape.wide, Y: shape.at.Y - shape.tall,
		},
		high: artwork.Point{
			X: shape.at.X + shape.wide, Y: shape.at.Y + shape.tall,
		},
	}
}

// instrumentPoint is a place in millimetres, in a frame whose middle
// is at a place on the outermost instrument's plane, as a point in
// metres, flat at nought. It is the one place millimetres become
// metres.
func instrumentPoint(origin, at artwork.Point) maths.Vec {
	return maths.V((origin.X+at.X)*instrumentMetres,
		(origin.Y+at.Y)*instrumentMetres, 0)
}

// instrumentBounds is a box in millimetres, in a frame, as a box in
// metres.
func instrumentBounds(origin artwork.Point, area instrumentRect) maths.Box {
	return maths.Box{
		Min: instrumentPoint(origin, area.low),
		Max: instrumentPoint(origin, area.high),
	}
}

// instrumentPart is one part of an instrument: its path in the
// subject, the ground it covers and the cluster value it is.
type instrumentPart struct {
	path  string
	shape instrumentShape
	value any
}

// instrumentFrame is one instrument of the tree being assessed: the
// instrument itself or an inset in it, however deep. Its prefix is
// what its parts' paths begin with, nothing for the outermost, its
// origin is where its middle is on the outermost plane, and its
// scheme is its own or the one it takes from what it is set into.
type instrumentFrame struct {
	made   cluster.Instrument
	scheme cluster.Scheme
	prefix string
	origin artwork.Point
}

// instrumentFrames is the instrument's frame and then, in turn, the
// frames of each inset in it and theirs.
func instrumentFrames(made cluster.Instrument) []instrumentFrame {
	return instrumentFrame{made: made, scheme: made.Scheme}.frames()
}

// frames is the frame and then the frames of the insets in it, each
// followed by its own.
func (frame instrumentFrame) frames() []instrumentFrame {
	frames := []instrumentFrame{frame}
	for _, inset := range frame.made.Insets {
		child := instrumentFrame{
			made:   inset.Of,
			scheme: inset.Of.Scheme,
			prefix: frame.path(inset.Of.Name),
			origin: artwork.Point{
				X: frame.origin.X + inset.At.X,
				Y: frame.origin.Y + inset.At.Y,
			},
		}
		if child.scheme.Name == "" {
			child.scheme = frame.scheme
		}
		frames = append(frames, child.frames()...)
	}
	return frames
}

// path is the name of a part of the frame's instrument in the
// subject: the part's own name for the outermost instrument, and
// otherwise the name under cluster.PartID of the prefix.
func (frame instrumentFrame) path(name string) string {
	if frame.prefix == "" {
		return name
	}
	return cluster.PartID(frame.prefix, name)
}

// parts is the frame's own parts in the order the subject names them:
// the case, each face, then each needle, card, tape, counter, board,
// horizon, readout and chart. The insets' parts are those of their
// frames.
func (frame instrumentFrame) parts() []instrumentPart {
	made := frame.made
	parts := []instrumentPart{{
		path:  frame.path(instrumentCase),
		shape: instrumentCaseShape(made.Case),
		value: made,
	}}
	add := func(name string, shape instrumentShape, value any) {
		parts = append(parts, instrumentPart{
			path: frame.path(name), shape: shape, value: value,
		})
	}
	for index, face := range made.Faces {
		add(fmt.Sprintf(instrumentFaceFormat, index),
			instrumentCircle(face.At, face.Dial.Radius), face)
	}
	for _, needle := range made.Needles {
		add(needle.ID, instrumentCircle(needle.Pivot, needle.Length),
			needle)
	}
	for _, card := range made.Cards {
		add(card.ID, instrumentCircle(card.At, card.Radius), card)
	}
	for _, tape := range made.Tapes {
		add(tape.ID, instrumentBox(tape.At, tape.Wide, tape.Tall), tape)
	}
	for _, counter := range made.Counters {
		row := float64(counter.Drums) * counter.Wide
		add(counter.ID, instrumentBox(counter.At, row, counter.Tall),
			counter)
	}
	for _, board := range made.Boards {
		cells := float64(len(board.Signals))
		row := cells*board.Wide + (cells-1)*board.Gap
		add(board.ID, instrumentBox(board.At, row, board.Tall), board)
	}
	for _, horizon := range made.Horizons {
		add(horizon.ID, instrumentCircle(horizon.At, horizon.Radius),
			horizon)
	}
	for _, readout := range made.Readouts {
		add(readout.ID,
			instrumentBox(readout.At, readout.Wide, readout.Tall),
			readout)
	}
	for _, chart := range made.Charts {
		add(chart.ID,
			instrumentBox(chart.At, chart.Wide, chart.Tall), chart)
	}
	return parts
}

// instrumentPrints is whether a face prints a scale, that is, whether
// its scale has a Least, a Most or a Per. A face without one prints
// only its words, and its dial is not read.
func instrumentPrints(face cluster.Face) bool {
	return face.Scale.Least != 0 || face.Scale.Most != 0 ||
		face.Scale.Per != 0
}

// instrumentDial is a face that prints a scale: its part, the face
// itself and the ticks its scale has.
type instrumentDial struct {
	part  instrumentPart
	face  cluster.Face
	ticks []scale.Tick
}

// dials is the frame's faces that print a scale, in order.
func (frame instrumentFrame) dials() []instrumentDial {
	var dials []instrumentDial
	for _, part := range frame.parts() {
		face, isFace := part.value.(cluster.Face)
		if isFace && instrumentPrints(face) {
			dials = append(dials, instrumentDial{
				part:  part,
				face:  face,
				ticks: face.Scale.Ticks(),
			})
		}
	}
	return dials
}

// room is how far a shape goes from the middle of the frame's case,
// measured along the way that comes nearest to the face's edge, and
// that edge: the case's radius less its bezel, or on a square case
// half its width or half its height less its bezel. A disc is
// measured out from its middle and a box to its furthest corner on a
// round case, and along each axis on a square one.
func (frame instrumentFrame) room(
	shape instrumentShape) (reach, limit float64) {
	box := frame.made.Case
	if box.Radius > 0 {
		reach = math.Hypot(shape.at.X, shape.at.Y) + shape.wide
		if !shape.round {
			reach = math.Hypot(math.Abs(shape.at.X)+shape.wide,
				math.Abs(shape.at.Y)+shape.tall)
		}
		return reach, box.Radius - box.Bezel
	}
	across := math.Abs(shape.at.X) + shape.wide
	up := math.Abs(shape.at.Y) + shape.tall
	acrossLimit := box.Width*instrumentHalf - box.Bezel
	upLimit := box.Height*instrumentHalf - box.Bezel
	if across-acrossLimit >= up-upLimit {
		return across, acrossLimit
	}
	return up, upLimit
}

// report is a finding of a frame's part: the part's box as the area
// and its middle as the focus, in metres on the outermost plane.
func (frame instrumentFrame) report(part instrumentPart, code string,
	severity sassess.Severity, measure sassess.Measurement,
	message, hint string) sassess.Finding {
	area := instrumentBounds(frame.origin, part.shape.rect())
	return sassess.Finding{
		Code:     code,
		Severity: severity,
		PartPath: part.path,
		Region: sassess.Region{
			Area:  area,
			Focus: instrumentPoint(frame.origin, part.shape.at),
		},
		Measurement: measure,
		Message:     message,
		Hint:        hint,
	}
}

// instrumentMeasure is a measurement in millimetres, or in the unit
// given, of a quantity against its limit.
func instrumentMeasure(quantity, unit string, measured, limit float64,
	minimum bool) sassess.Measurement {
	return sassess.Measurement{
		Quantity: quantity, Unit: unit,
		Measured: measured, Limit: limit, Minimum: minimum,
	}
}

// instrumentCriterion is a criterion of the instrument suite: its id
// and what it finds in the frames of a subject made by
// InstrumentSubject.
type instrumentCriterion struct {
	id   string
	find func(frames []instrumentFrame) []sassess.Finding
}

// ID is the criterion's id.
func (criterion instrumentCriterion) ID() string { return criterion.id }

// Assess is what the criterion finds in the subject, or an error
// wrapping ErrInvalidSubject when the subject was not made by
// InstrumentSubject.
func (criterion instrumentCriterion) Assess(_ context.Context,
	subject sassess.Subject) ([]sassess.Finding, error) {
	made, ok := subject.(instrumentSubject)
	if !ok {
		return nil, fmt.Errorf("%w: criterion %q needs a subject made "+
			"by InstrumentSubject, not a %T",
			ErrInvalidSubject, criterion.id, subject)
	}
	return criterion.find(made.frames), nil
}

// warn is a warning of a frame's part: as report, in a warning's
// severity.
func (frame instrumentFrame) warn(part instrumentPart, code string,
	measure sassess.Measurement, message, hint string) sassess.Finding {
	return frame.report(part, code, sassess.SeverityWarning, measure,
		message, hint)
}

// advise is an advisory of a frame's part: as report, in an advisory's
// severity.
func (frame instrumentFrame) advise(part instrumentPart, code string,
	measure sassess.Measurement, message, hint string) sassess.Finding {
	return frame.report(part, code, sassess.SeverityAdvisory, measure,
		message, hint)
}

// instrumentPerFrame is a criterion that finds what it finds in each
// frame of the subject on its own, the instrument's and each inset's.
func instrumentPerFrame(id string,
	each func(frame instrumentFrame) []sassess.Finding) sassess.Criterion {
	return instrumentCriterion{id: id, find: func(
		frames []instrumentFrame) []sassess.Finding {
		var found []sassess.Finding
		for _, frame := range frames {
			found = append(found, each(frame)...)
		}
		return found
	}}
}

// numeralCriterion finds numerals too small. For each face whose
// dial has numerals, the numeral's height over the dial's radius is
// measured against the least share; below it is a warning,
// CodeNumeralSmall, at the face's place.
func numeralCriterion(least float64) sassess.Criterion {
	return instrumentPerFrame(instrumentNumeralsID,
		func(frame instrumentFrame) []sassess.Finding {
			return instrumentNumerals(frame, least)
		})
}

// instrumentNumerals is the warnings of a frame's dials whose
// numerals are too small.
func instrumentNumerals(frame instrumentFrame,
	least float64) []sassess.Finding {
	var found []sassess.Finding
	for _, dial := range frame.dials() {
		look := dial.face.Dial
		numbered := look.WithNumerals && len(dial.ticks) > 0
		if numbered && look.NumeralTall/look.Radius < least {
			found = append(found,
				instrumentNumeralFinding(frame, dial, least))
		}
	}
	return found
}

// instrumentNumeralFinding is the warning of a dial whose numerals
// are too small, with the share they are and the least share.
func instrumentNumeralFinding(frame instrumentFrame, dial instrumentDial,
	least float64) sassess.Finding {
	tall, radius := dial.face.Dial.NumeralTall, dial.face.Dial.Radius
	share := tall / radius
	return frame.warn(dial.part, CodeNumeralSmall,
		instrumentMeasure("numeral height over dial radius", "", share,
			least, true),
		fmt.Sprintf("the numerals of %s are %.2f mm tall on a dial "+
			"of radius %.2f mm, a share of %.4f against the least "+
			"%.4f", dial.part.path, tall, radius, share, least),
		fmt.Sprintf("raise Dial.NumeralTall to at least %.2f mm, or "+
			"pass a lower MinNumeralShare", least*radius))
}

// tickCriterion finds ticks that cannot be told apart. For each face
// with a scale, the distance between each tick and the next is the
// difference of their places, in degrees, as an arc on the dial's
// radius, in millimetres. The smallest such distance below the least
// gap is one warning for the face, CodeTicksCrowded.
//
// A scale with more ticks than the most allowed is an advisory, CodeTicksMany,
// with the count measured.
func tickCriterion(leastGap float64) sassess.Criterion {
	return instrumentPerFrame(instrumentTicksID,
		func(frame instrumentFrame) []sassess.Finding {
			return instrumentTicks(frame, leastGap)
		})
}

// instrumentTicks is what is found of the ticks of a frame's dials.
func instrumentTicks(frame instrumentFrame,
	leastGap float64) []sassess.Finding {
	var found []sassess.Finding
	for _, dial := range frame.dials() {
		more := instrumentTickFindings(frame, dial, leastGap)
		found = append(found, more...)
	}
	return found
}

// instrumentTickFindings is what is found of one dial's ticks: too
// many of them, and the smallest gap between neighbours when it is
// below the least.
func instrumentTickFindings(frame instrumentFrame, dial instrumentDial,
	leastGap float64) []sassess.Finding {
	var found []sassess.Finding
	if len(dial.ticks) > instrumentMostTicks {
		found = append(found, instrumentManyFinding(frame, dial))
	}
	smallest := math.Inf(1)
	for index := 1; index < len(dial.ticks); index++ {
		degrees := math.Abs(dial.ticks[index].At -
			dial.ticks[index-1].At)
		arc := dial.face.Dial.Radius * degrees * math.Pi /
			instrumentHalfTurn
		smallest = min(smallest, arc)
	}
	if smallest < leastGap {
		found = append(found, instrumentCrowdedFinding(frame, dial,
			smallest, leastGap))
	}
	return found
}

// instrumentManyFinding is the advisory of a dial with more ticks
// than the most allowed.
func instrumentManyFinding(frame instrumentFrame,
	dial instrumentDial) sassess.Finding {
	count := len(dial.ticks)
	return frame.advise(dial.part, CodeTicksMany,
		instrumentMeasure("ticks on the scale", "", float64(count),
			instrumentMostTicks, false),
		fmt.Sprintf("the scale of %s has %d ticks, and at most %d "+
			"can be told apart", dial.part.path, count,
			instrumentMostTicks),
		"raise Scale.Major, or lower Scale.Minor, so the scale has "+
			"fewer ticks")
}

// instrumentCrowdedFinding is the warning of a dial whose nearest
// ticks are a gap apart, nearer than the least gap.
func instrumentCrowdedFinding(frame instrumentFrame, dial instrumentDial,
	gap, least float64) sassess.Finding {
	return frame.warn(dial.part, CodeTicksCrowded,
		instrumentMeasure("gap between neighbouring ticks", "mm", gap,
			least, true),
		fmt.Sprintf("two ticks of %s are %.4f mm apart on the dial, "+
			"nearer than the least %.4f mm", dial.part.path, gap,
			least),
		"give Scale.Travel more degrees, raise Dial.Radius, or raise "+
			"Scale.Major or lower Scale.Minor so the ticks are "+
			"further apart, or pass a lower MinTickGapMM")
}

// strokeCriterion finds what artwork cannot draw. A face with ticks
// and a dial stroke of nought is a warning, CodeStrokeNone, and so
// is each band of width nought, since a line of no width is refused
// when the face is drawn. These findings carry no measurement, since
// no number of theirs has a limit to be measured against.
func strokeCriterion() sassess.Criterion {
	return instrumentPerFrame(instrumentStrokesID, instrumentStrokes)
}

// instrumentStrokes is what is found of the strokes of a frame's
// dials.
func instrumentStrokes(frame instrumentFrame) []sassess.Finding {
	var found []sassess.Finding
	for _, dial := range frame.dials() {
		more := instrumentStrokeFindings(frame, dial)
		found = append(found, more...)
	}
	return found
}

// instrumentStrokeFindings is the ticks and the bands of a dial that
// have no width to draw.
func instrumentStrokeFindings(frame instrumentFrame,
	dial instrumentDial) []sassess.Finding {
	var found []sassess.Finding
	path := dial.part.path
	if len(dial.ticks) > 0 && dial.face.Dial.Stroke == 0 {
		found = append(found, frame.warn(dial.part, CodeStrokeNone,
			sassess.Measurement{},
			fmt.Sprintf("the ticks of %s have a stroke of nought, "+
				"so they cannot be drawn", path),
			"set Dial.Stroke above nought"))
	}
	for index, band := range dial.face.Scale.Bands {
		if band.Width != 0 {
			continue
		}
		found = append(found, frame.warn(dial.part, CodeStrokeNone,
			sassess.Measurement{},
			fmt.Sprintf("band %d of %s has a width of nought, so "+
				"it cannot be drawn", index, path),
			fmt.Sprintf("set Scale.Bands[%d].Width above nought",
				index)))
	}
	return found
}

// reachCriterion finds a dial that runs off its face. A face's reach
// is the greater of its dial's radius and, for each band, the band's
// radius plus half its width.
//
// On a round case the face's distance
// from the middle plus its reach is measured against the case's
// radius less its bezel; on a square one, the same along x against
// half the width less the bezel, and along y against half the
// height. Beyond is a warning, CodeMarkOffFace.
func reachCriterion() sassess.Criterion {
	return instrumentPerFrame(instrumentReachID, instrumentReaches)
}

// instrumentReaches is what is found of the reach of a frame's dials.
func instrumentReaches(frame instrumentFrame) []sassess.Finding {
	var found []sassess.Finding
	for _, dial := range frame.dials() {
		more := instrumentReachFindings(frame, dial)
		found = append(found, more...)
	}
	return found
}

// instrumentReachFindings is the warning, if there is one, of a dial
// whose marks reach past the face.
func instrumentReachFindings(frame instrumentFrame,
	dial instrumentDial) []sassess.Finding {
	reach := dial.face.Dial.Radius
	for _, band := range dial.face.Scale.Bands {
		edge := dial.face.Dial.BandAt + band.Width*instrumentHalf
		reach = max(reach, edge)
	}
	part := dial.part
	part.shape = instrumentCircle(dial.face.At, reach)
	measured, limit := frame.room(part.shape)
	if !(measured > limit) {
		return nil
	}
	return []sassess.Finding{frame.warn(part, CodeMarkOffFace,
		instrumentMeasure("reach from the middle", "mm", measured,
			limit, false),
		fmt.Sprintf("the marks of %s reach %.2f mm from the middle, "+
			"past the %.2f mm the face has", part.path, measured,
			limit),
		fmt.Sprintf("lower Dial.Radius, or Dial.BandAt and the "+
			"bands' Width, until the reach is at most %.2f mm, or "+
			"widen the Case or narrow its Bezel", limit))}
}

// needleLengthCriterion finds needles the wrong length for their
// dial. A needle's dial is that of the first face at the needle's
// pivot, and a needle with none is passed over. The ticks' inner end
// is the dial's radius less its major length. A needle shorter than
// the short share of that is an advisory, CodeNeedleShort. One
// longer than the dial's radius is a warning, CodeNeedleLong.
func needleLengthCriterion() sassess.Criterion {
	return instrumentPerFrame(instrumentLengthID, instrumentLengths)
}

// instrumentLengths is the frame's needles that are the wrong length
// for the dial they stand on.
func instrumentLengths(frame instrumentFrame) []sassess.Finding {
	var found []sassess.Finding
	dials := frame.dials()
	for _, part := range frame.parts() {
		needle, isNeedle := part.value.(cluster.Needle)
		if !isNeedle {
			continue
		}
		for _, dial := range dials {
			if dial.face.At != needle.Pivot {
				continue
			}
			more := instrumentLengthFindings(frame, part, needle,
				dial.face.Dial)
			found = append(found, more...)
			break
		}
	}
	return found
}

// instrumentLengthFindings is what is found of one needle against the
// dial it stands on: that it stops short of the ticks, or reaches
// past the dial.
func instrumentLengthFindings(frame instrumentFrame, part instrumentPart,
	needle cluster.Needle, dial scale.Dial) []sassess.Finding {
	var found []sassess.Finding
	inner := dial.Radius - dial.MajorLength
	shortest := instrumentShortShare * inner
	if needle.Length < shortest {
		found = append(found, frame.advise(part, CodeNeedleShort,
			instrumentMeasure("needle length", "mm", needle.Length,
				shortest, true),
			fmt.Sprintf("%s is %.2f mm long and its ticks begin "+
				"%.2f mm from the pivot, so it stops %.2f mm "+
				"short of them", part.path, needle.Length,
				inner, inner-needle.Length),
			fmt.Sprintf("raise Needle.Length to at least %.2f mm",
				shortest)))
	}
	if needle.Length > dial.Radius {
		found = append(found, frame.warn(part, CodeNeedleLong,
			instrumentMeasure("needle length", "mm", needle.Length,
				dial.Radius, false),
			fmt.Sprintf("%s is %.2f mm long and reaches past "+
				"its dial of radius %.2f mm", part.path,
				needle.Length, dial.Radius),
			fmt.Sprintf("lower Needle.Length to at most %.2f mm",
				dial.Radius)))
	}
	return found
}

// travelCriterion finds needles and tapes held at an end of their
// scale. At each time looked at, a part's signal is read; a value
// below its scale's least or above its most, on a scale that does
// not wrap, is a warning, CodeNeedlePegged, once for the part, with
// the value furthest outside measured against the end it passed.
//
// A part whose signal is not bound is an advisory, CodeSignalUnbound,
// once for each name, and so is a horizon whose attitude is not.
// The part is the first that reads the name, and the finding carries
// no measurement. A card, counter, board and chart are read for their
// names but not held to the ends of a scale.
func travelCriterion(opts InstrumentOptions) sassess.Criterion {
	looks := opts.looks()
	return instrumentCriterion{id: instrumentTravelID, find: func(
		frames []instrumentFrame) []sassess.Finding {
		var found []sassess.Finding
		told := map[string]bool{}
		for _, frame := range frames {
			for _, part := range frame.parts() {
				more := instrumentTravels(frame, part,
					opts.Bound, looks, told)
				found = append(found, more...)
			}
		}
		return found
	}}
}

// instrumentTravels is what is found of one part's reads: each name
// not bound, unless it has been told already, and each signal bound
// that goes past an end of the scale it is held to.
func instrumentTravels(frame instrumentFrame, part instrumentPart,
	bound cluster.Bound, looks []time.Duration,
	told map[string]bool) []sassess.Finding {
	var found []sassess.Finding
	for _, read := range instrumentReads(part) {
		key := read.kind + " " + read.name
		switch {
		case !read.bound(bound) && told[key]:
		case !read.bound(bound):
			told[key] = true
			found = append(found,
				instrumentUnboundFinding(frame, part, read))
		case read.ends && read.by.Per == 0:
			more := instrumentPegged(frame, part, read,
				bound.Signals[read.name], looks)
			found = append(found, more...)
		}
	}
	return found
}

// instrumentUnboundFinding is the advisory of a part reading a name
// that is not bound.
func instrumentUnboundFinding(frame instrumentFrame, part instrumentPart,
	read instrumentRead) sassess.Finding {
	return frame.advise(part, CodeSignalUnbound, sassess.Measurement{},
		fmt.Sprintf("%s reads the %s %q, which is not bound",
			part.path, read.kind, read.name),
		fmt.Sprintf("bind %q in InstrumentOptions.Bound, or correct "+
			"%s", read.name, read.field))
}

// instrumentRead is one name a part reads: the name, the field it is
// written in, whether it is a signal or an attitude, and for a part
// with ends to its scale, whether it is held to them and the scale.
type instrumentRead struct {
	name, field, kind string
	ends              bool
	by                scale.Scale
}

// bound is whether what the read names is bound, and not to nil.
func (read instrumentRead) bound(from cluster.Bound) bool {
	if read.kind == instrumentAttitude {
		return from.Attitudes[read.name] != nil
	}
	return from.Signals[read.name] != nil
}

// instrumentReads is the names a part reads: its signal, a board's
// one for each cell, or a horizon's attitude. Only a needle and a tape
// are held to the ends of their scale.
func instrumentReads(part instrumentPart) []instrumentRead {
	signalRead := func(name, field string) instrumentRead {
		return instrumentRead{name: name, field: field,
			kind: instrumentSignal}
	}
	switch value := part.value.(type) {
	case cluster.Needle:
		read := signalRead(value.Signal, "Needle.Signal")
		read.ends, read.by = true, value.Scale
		return []instrumentRead{read}
	case cluster.Card:
		return []instrumentRead{signalRead(value.Signal, "Card.Signal")}
	case cluster.Tape:
		read := signalRead(value.Signal, "Tape.Signal")
		read.ends, read.by = true, value.Scale
		return []instrumentRead{read}
	case cluster.Counter:
		return []instrumentRead{
			signalRead(value.Signal, "Counter.Signal"),
		}
	case cluster.Board:
		var reads []instrumentRead
		for _, name := range value.Signals {
			reads = append(reads, signalRead(name, "Board.Signals"))
		}
		return reads
	case cluster.Chart:
		return []instrumentRead{
			signalRead(value.Signal, "Chart.Signal"),
		}
	case cluster.Horizon:
		return []instrumentRead{{
			name: value.Attitude, field: "Horizon.Attitude",
			kind: instrumentAttitude,
		}}
	}
	return nil
}

// instrumentPegged is the finding, if there is one, of a part whose
// signal at the times looked at goes past an end of its scale: once
// for the part, with the value furthest outside measured against the
// end it passed.
func instrumentPegged(frame instrumentFrame, part instrumentPart,
	read instrumentRead, sig signal.Signal,
	looks []time.Duration) []sassess.Finding {
	var worst, value, end float64
	var below bool
	for _, at := range looks {
		now := sig.At(at)
		var outside, passed float64
		var under bool
		switch {
		case now < read.by.Least:
			outside, passed, under = read.by.Least-now,
				read.by.Least, true
		case now > read.by.Most:
			outside, passed = now-read.by.Most, read.by.Most
		default:
			continue
		}
		if outside > worst {
			worst, value, end, below = outside, now, passed, under
		}
	}
	if !(worst > 0) {
		return nil
	}
	return []sassess.Finding{frame.warn(part, CodeNeedlePegged,
		instrumentMeasure("signal against the end of its scale", "",
			value, end, below),
		fmt.Sprintf("%s is held at the end of its scale: its signal "+
			"%q reaches %v, past %v", part.path, read.name, value,
			end),
		fmt.Sprintf("widen Scale.Least or Scale.Most of %s to hold "+
			"%v, or scale the signal %q down", part.path, value,
			read.name))}
}

// placeCriterion finds parts set where they cannot go. A card,
// tape, counter, board, horizon, readout, chart or inset whose box reaches
// outside the face, as reachCriterion measures a face, is a warning,
// CodePartOffFace.
//
// Two such parts of one instrument whose boxes
// share more than their edges are a warning, CodePartsCollide,
// naming both, once for the pair, on the part that comes first.
// The collision's measurement is the area the two boxes share, in
// square millimetres, against a limit of nought. An inset is set by
// its case, and is named by the path of its case.
func placeCriterion() sassess.Criterion {
	return instrumentPerFrame(instrumentPlacesID, instrumentPlaces)
}

// instrumentPlaces is the frame's placed parts that reach past its
// face or lie on one another.
func instrumentPlaces(frame instrumentFrame) []sassess.Finding {
	var found []sassess.Finding
	placed := frame.placed()
	for index, part := range placed {
		measured, limit := frame.room(part.shape)
		if measured > limit {
			off := instrumentOffFinding(frame, part, measured,
				limit)
			found = append(found, off)
		}
		for _, other := range placed[index+1:] {
			found = append(found,
				instrumentCollision(frame, part, other)...)
		}
	}
	return found
}

// instrumentOffFinding is the warning of a placed part that reaches
// a distance from the middle, past the limit the face has.
func instrumentOffFinding(frame instrumentFrame, part instrumentPart,
	reach, limit float64) sassess.Finding {
	return frame.warn(part, CodePartOffFace,
		instrumentMeasure("reach from the middle", "mm", reach, limit,
			false),
		fmt.Sprintf("%s reaches %.2f mm from the middle, past the "+
			"%.2f mm the face has", part.path, reach, limit),
		fmt.Sprintf("move %s towards the middle or make it smaller, "+
			"so it reaches at most %.2f mm, or widen the Case",
			part.path, limit))
}

// placed is the frame's parts that are set on the face as a box or a
// disc and may not leave it or lie on one another: its cards, tapes,
// counters, boards, horizons, readouts and charts, and then each inset,
// by the path of the inset's case.
func (frame instrumentFrame) placed() []instrumentPart {
	var placed []instrumentPart
	for _, part := range frame.parts() {
		switch part.value.(type) {
		case cluster.Card, cluster.Tape, cluster.Counter, cluster.Board,
			cluster.Horizon, cluster.Readout, cluster.Chart:
			placed = append(placed, part)
		}
	}
	for _, inset := range frame.made.Insets {
		shape := instrumentCaseShape(inset.Of.Case)
		shape.at = inset.At
		placed = append(placed, instrumentPart{
			path: cluster.PartID(frame.path(inset.Of.Name),
				instrumentCase),
			shape: shape,
			value: inset,
		})
	}
	return placed
}

// instrumentCollision is the finding, if there is one, of two placed
// parts whose boxes share more than their edges: a warning on the
// first, naming both, with the area they share in square millimetres.
func instrumentCollision(frame instrumentFrame,
	first, second instrumentPart) []sassess.Finding {
	one, two := first.shape.rect(), second.shape.rect()
	across := min(one.high.X, two.high.X) - max(one.low.X, two.low.X)
	up := min(one.high.Y, two.high.Y) - max(one.low.Y, two.low.Y)
	shared := max(across, 0) * max(up, 0)
	if !(shared > 0) {
		return nil
	}
	return []sassess.Finding{frame.warn(first, CodePartsCollide,
		instrumentMeasure("area two parts share", "mm2", shared, 0,
			false),
		fmt.Sprintf("%s and %s are set into the same place, sharing "+
			"%.2f square millimetres", first.path, second.path,
			shared),
		fmt.Sprintf("move %s or %s so their boxes only touch at "+
			"their edges, or make one smaller", first.path,
			second.path))}
}

// readoutCriterion finds trouble in panels. For each readout with a
// panel: a region whose marks' box has a shorter side below the
// smallest allowed is an advisory, CodeRegionSmall. A region no
// controller lights at any time looked at is an advisory,
// CodeRegionDead.
//
// A segment.Digits controller whose value, written
// by its format at a time looked at, has more characters than it has
// cells, full stops not counted, is a warning, CodeDigitsOverflow,
// once for the controller, with the count of characters measured.
// A readout that is a tube is passed over, and a dead region carries
// no measurement.
func readoutCriterion(opts InstrumentOptions) sassess.Criterion {
	looks := opts.looks()
	return instrumentPerFrame(instrumentReadoutsID,
		func(frame instrumentFrame) []sassess.Finding {
			var found []sassess.Finding
			for _, part := range frame.parts() {
				more := instrumentReadouts(frame, part, looks)
				found = append(found, more...)
			}
			return found
		})
}

// instrumentReadouts is what is found of a part when it is a readout
// with a panel, and nothing when it is any other part.
func instrumentReadouts(frame instrumentFrame, part instrumentPart,
	looks []time.Duration) []sassess.Finding {
	readout, isReadout := part.value.(cluster.Readout)
	if !isReadout || readout.Panel == nil {
		return nil
	}
	shown := readout.Panel.Display
	return append(instrumentRegionFindings(frame, part, shown, looks),
		instrumentDigitsFindings(frame, part, shown, looks)...)
}

// instrumentRegionFindings is what is found of a panel's regions: each
// whose marks are too small to see, and each that no controller
// lights at any of the times looked at.
func instrumentRegionFindings(frame instrumentFrame, part instrumentPart,
	shown segment.Segmented, looks []time.Duration) []sassess.Finding {
	var found []sassess.Finding
	lit := map[string]bool{}
	for _, at := range looks {
		for _, controller := range shown.Control {
			for name := range controller.Lights(at) {
				lit[name] = true
			}
		}
	}
	for _, region := range shown.Regions {
		low, high := artwork.Extent(region.Marks)
		shorter := min(high.X-low.X, high.Y-low.Y)
		if shorter < instrumentSmallest {
			small := instrumentSmallFinding(frame, part, region.ID,
				shorter)
			found = append(found, small)
		}
		if !lit[region.ID] {
			found = append(found,
				instrumentDeadFinding(frame, part, region.ID))
		}
	}
	return found
}

// instrumentSmallFinding is the advisory of a region whose shorter
// side is too small to see.
func instrumentSmallFinding(frame instrumentFrame, part instrumentPart,
	id string, shorter float64) sassess.Finding {
	return frame.advise(part, CodeRegionSmall,
		instrumentMeasure("shorter side of the region", "mm", shorter,
			instrumentSmallest, true),
		fmt.Sprintf("region %q of %s is %.2f mm across at its "+
			"narrowest, too small to see", id, part.path, shorter),
		fmt.Sprintf("draw region %q at least %.2f mm wide and tall",
			id, instrumentSmallest))
}

// instrumentDeadFinding is the advisory of a region that no
// controller lights at any time looked at.
func instrumentDeadFinding(frame instrumentFrame, part instrumentPart,
	id string) sassess.Finding {
	return frame.advise(part, CodeRegionDead, sassess.Measurement{},
		fmt.Sprintf("region %q of %s is never lit at any time "+
			"looked at", id, part.path),
		fmt.Sprintf("name region %q in a controller of the panel's "+
			"Display.Control, or remove it", id))
}

// instrumentDigitsFindings is what is found of a panel's digits: each
// whose writing, at one of the times looked at, has more characters
// than the digits have cells, once for the controller, with the most
// characters seen. A full stop is not counted.
func instrumentDigitsFindings(frame instrumentFrame, part instrumentPart,
	shown segment.Segmented, looks []time.Duration) []sassess.Finding {
	var found []sassess.Finding
	for index, controller := range shown.Control {
		digits, isDigits := controller.(segment.Digits)
		if !isDigits {
			continue
		}
		most := 0
		for _, at := range looks {
			written := fmt.Sprintf(digits.Format, digits.Of.At(at))
			written = strings.ReplaceAll(written,
				instrumentFullStop, "")
			most = max(most, utf8.RuneCountInString(written))
		}
		if most > len(digits.Cells) {
			found = append(found, instrumentOverflowFinding(frame,
				part, index, digits, most))
		}
	}
	return found
}

// instrumentOverflowFinding is the warning of digits that write more
// characters than they have cells.
func instrumentOverflowFinding(frame instrumentFrame, part instrumentPart,
	index int, digits segment.Digits, most int) sassess.Finding {
	cells := len(digits.Cells)
	return frame.warn(part, CodeDigitsOverflow,
		instrumentMeasure("characters written", "", float64(most),
			float64(cells), false),
		fmt.Sprintf("digits %d of %s write %d characters into %d "+
			"cells", index, part.path, most, cells),
		fmt.Sprintf("give the digits more Cells, or change Format "+
			"%q so it writes at most %d characters", digits.Format,
			cells))
}

// contrastCriterion finds ink that does not stand out. A colour's
// luminance is 0.2126 of its red, 0.7152 of its green and 0.0722 of
// its blue, as linear light.
//
// The contrast of two colours is the
// brighter's luminance plus the flare over the darker's plus the
// flare. Each face's ink role, each needle's role and each word's
// role is measured against the face role; below the least contrast
// is a warning, CodeContrastLow, once for each role, on the first
// part that uses it.
func contrastCriterion(least float64) sassess.Criterion {
	return instrumentPerFrame(instrumentContrastID,
		func(frame instrumentFrame) []sassess.Finding {
			return instrumentContrasts(frame, least)
		})
}

// instrumentContrasts is the roles of a frame's faces, words and
// needles that are too near the face role, each told once on the
// first part that uses it.
func instrumentContrasts(frame instrumentFrame,
	least float64) []sassess.Finding {
	var found []sassess.Finding
	told := map[string]bool{}
	for _, part := range frame.parts() {
		for _, role := range instrumentRoles(part) {
			if told[role] {
				continue
			}
			told[role] = true
			more := instrumentContrastFindings(frame, part, role,
				least)
			found = append(found, more...)
		}
	}
	return found
}

// instrumentRoles is the colour roles a part is printed in that the
// contrast is measured for: a face's ink and its words', and a
// needle's.
func instrumentRoles(part instrumentPart) []string {
	switch value := part.value.(type) {
	case cluster.Face:
		roles := []string{instrumentRole(value.Ink, cluster.RoleInk)}
		for _, word := range value.Words {
			roles = append(roles,
				instrumentRole(word.Role, cluster.RoleInk))
		}
		return roles
	case cluster.Needle:
		return []string{instrumentRole(value.Role, cluster.RoleNeedle)}
	}
	return nil
}

// instrumentContrastFindings is the warning, if there is one, of a
// role whose contrast against the face role is below the least.
func instrumentContrastFindings(frame instrumentFrame, part instrumentPart,
	role string, least float64) []sassess.Finding {
	ratio := instrumentRatio(instrumentLuminance(frame.scheme, role),
		instrumentLuminance(frame.scheme, cluster.RoleFace))
	if !(ratio < least) {
		return nil
	}
	return []sassess.Finding{frame.warn(part, CodeContrastLow,
		instrumentMeasure("contrast of "+role+" on the face", "",
			ratio, least, true),
		fmt.Sprintf("role %q, used by %s, has a contrast of %.3f "+
			"against the face role, below the least %.3f", role,
			part.path, ratio, least),
		fmt.Sprintf("change the colour of role %q in the scheme, or "+
			"give %s another role, so that it stands out from the "+
			"face role", role, part.path))}
}

// instrumentRole is a role a part asks for, or the one it falls back
// to when it asks for none.
func instrumentRole(asked, otherwise string) string {
	if asked == "" {
		return otherwise
	}
	return asked
}

// instrumentLuminance is the luminance of a scheme's role: its red,
// green and blue as linear light, weighted. The scheme has been
// validated, so every role there is has a colour that can be read.
func instrumentLuminance(scheme cluster.Scheme, role string) float64 {
	light, _ := scheme.Light(role)
	return instrumentRedWeight*light.R + instrumentGreenWeight*light.G +
		instrumentBlueWeight*light.B
}

// instrumentRatio is the contrast of two luminances: the brighter's
// plus the flare over the darker's plus the flare.
func instrumentRatio(one, other float64) float64 {
	return (max(one, other) + instrumentFlare) /
		(min(one, other) + instrumentFlare)
}

// openingCriterion is the criterion of the holes cut in a face plate,
// instrument.openings. It looks at each frame on its own, the
// instrument's and each inset's, at the openings its instrument's
// Openings gives, and web is the least plate to leave, in
// millimetres. The suite gives it MinWebMM, or instrumentWeb when
// that is nought, and runs it after the contrast criterion.
//
// Two openings less than the web apart, as Opening.Apart counts it,
// are one warning, CodeOpeningCrowded, for the pair, named by the
// first of the two in the openings' order, at the place half way
// between their middles. It measures the distance apart against the
// web, in millimetres.
//
// An opening less than the web inside the face, as Opening.Inset
// counts it against the frame's case, is one warning,
// CodeOpeningCrowded, named by the opening, at its middle, measuring
// that distance against the web.
//
// A mark of a face that an opening covers is lost. A face's marks
// are each tick's outer end and each numeral's middle, as its dial
// places them on the instrument's plane, and each word's own place.
// Each face that loses marks to an opening is one warning for that
// face and that opening, CodeMarkInOpening, named by the face, at the
// opening's middle, measuring how many marks are lost against none.
//
// A frame with no openings gives no finding.
func openingCriterion(web float64) sassess.Criterion {
	return instrumentPerFrame(instrumentOpeningsID,
		func(frame instrumentFrame) []sassess.Finding {
			return instrumentOpenings(frame, web)
		})
}

// instrumentOpenings is what is found of a frame's openings: each
// pair and each opening too near the face's edge, and then the marks
// of each face that the openings cover.
func instrumentOpenings(frame instrumentFrame,
	web float64) []sassess.Finding {
	var found []sassess.Finding
	holes := frame.made.Openings()
	for index, hole := range holes {
		for _, other := range holes[index+1:] {
			if apart := hole.Apart(other); apart < web {
				pair := instrumentPairFinding(frame, hole,
					other, apart, web)
				found = append(found, pair)
			}
		}
		if inset := hole.Inset(frame.made.Case); inset < web {
			found = append(found, instrumentEdgeFinding(frame, hole,
				inset, web))
		}
	}
	for _, part := range frame.parts() {
		face, isFace := part.value.(cluster.Face)
		if !isFace {
			continue
		}
		for _, hole := range holes {
			if lost := instrumentLost(face, hole); lost > 0 {
				found = append(found,
					instrumentLostFinding(frame, part, hole,
						lost))
			}
		}
	}
	return found
}

// instrumentHolePart is an opening as a part of the frame: named by
// the opening, and covering its own round or square ground.
func instrumentHolePart(frame instrumentFrame,
	hole cluster.Opening) instrumentPart {
	shape := instrumentBox(hole.At, hole.Wide, hole.Tall)
	if hole.Radius > 0 {
		shape = instrumentCircle(hole.At, hole.Radius)
	}
	return instrumentPart{path: frame.path(hole.ID), shape: shape,
		value: hole}
}

// instrumentPairFinding is the warning of two openings a gap apart,
// nearer than the web, on the first, at the half way of their
// middles.
func instrumentPairFinding(frame instrumentFrame, hole, other cluster.Opening,
	gap, web float64) sassess.Finding {
	part := instrumentHolePart(frame, hole)
	found := frame.warn(part, CodeOpeningCrowded,
		instrumentMeasure("plate between two openings", "mm", gap, web,
			true),
		fmt.Sprintf("%s and %s are %.3f mm apart, nearer than the "+
			"web of %.3f mm", part.path, frame.path(other.ID), gap,
			web),
		fmt.Sprintf("move %s or %s so that %.3f mm of plate is left "+
			"between them, or pass a lower MinWebMM", part.path,
			frame.path(other.ID), web))
	found.Region.Focus = instrumentPoint(frame.origin, artwork.Point{
		X: (hole.At.X + other.At.X) * instrumentHalf,
		Y: (hole.At.Y + other.At.Y) * instrumentHalf,
	})
	return found
}

// instrumentEdgeFinding is the warning of an opening whose edge is a
// distance inside the face, nearer than the web.
func instrumentEdgeFinding(frame instrumentFrame, hole cluster.Opening,
	inset, web float64) sassess.Finding {
	part := instrumentHolePart(frame, hole)
	return frame.warn(part, CodeOpeningCrowded,
		instrumentMeasure("plate between an opening and the face's "+
			"edge", "mm", inset, web, true),
		fmt.Sprintf("%s is %.3f mm inside the face, nearer than the "+
			"web of %.3f mm", part.path, inset, web),
		fmt.Sprintf("move %s towards the middle or make it smaller so "+
			"that %.3f mm of plate is left, or pass a lower "+
			"MinWebMM", part.path, web))
}

// instrumentMarks is the places a face's marks stand, on the frame's
// plane: each tick's outer end, each numeral's middle, and each
// word's own place.
func instrumentMarks(face cluster.Face) []artwork.Point {
	var marks []artwork.Point
	if instrumentPrints(face) {
		for _, tick := range face.Scale.Ticks() {
			marks = append(marks, artwork.Polar(face.At,
				face.Dial.Radius, tick.At))
			if tick.Major && face.Dial.WithNumerals {
				marks = append(marks, artwork.Polar(face.At,
					face.Dial.NumeralAt, tick.At))
			}
		}
	}
	for _, word := range face.Words {
		marks = append(marks, artwork.Point{
			X: face.At.X + word.At.X, Y: face.At.Y + word.At.Y})
	}
	return marks
}

// instrumentLost is how many of a face's marks an opening covers.
func instrumentLost(face cluster.Face, hole cluster.Opening) int {
	lost := 0
	for _, mark := range instrumentMarks(face) {
		if hole.Covers(mark) {
			lost++
		}
	}
	return lost
}

// instrumentLostFinding is the warning of a face that loses marks to
// an opening, at the opening's middle.
func instrumentLostFinding(frame instrumentFrame, face instrumentPart,
	hole cluster.Opening, lost int) sassess.Finding {
	found := frame.warn(face, CodeMarkInOpening,
		instrumentMeasure("marks lost to an opening", "", float64(lost),
			0, false),
		fmt.Sprintf("%d marks of %s are printed where %s is cut away",
			lost, face.path, frame.path(hole.ID)),
		fmt.Sprintf("move %s clear of the marks of %s, or move the "+
			"marks", frame.path(hole.ID), face.path))
	found.Region.Focus = instrumentPoint(frame.origin, hole.At)
	return found
}

// seenCriterion is the criterion of what is seen through openings,
// instrument.seen: things first caught by eye in the first pictures
// drawn, which no gate caught. It looks at each frame on its own.
//
// Proud is the most a ball's cap may stand forward, as a
// share of its opening's radius; the suite gives it MaxProudShare,
// or instrumentProud when that is nought, and runs it after the
// openings criterion.
//
// A horizon whose Proud, over its Opening, is above proud is one
// advisory, CodeBallProud, named by the horizon, at its place,
// measuring that share against proud. Its hint says to make the
// ball bigger or its Window smaller.
//
// A horizon whose Proud, over its Opening, is below deep is one
// warning, CodeBallDeep, named by the horizon, at its place,
// measuring that share against deep, as a least. Its message begins
// with the words "balls too deep: ". Its hint says to make the ball
// smaller or its Window wider. The suite gives deep as MinProudShare,
// or instrumentDeep when that is nought.
//
// A horizon with no fixed mark in front of it is one advisory,
// CodeHorizonBare, named by the horizon, at its place, with no
// measurement. A fixed mark is a word of any face of the frame whose
// place is within the horizon's Opening of its middle. A needle, a
// card or a tape is not fixed, and does not count.
//
// A counter whose ground is too near the face is one advisory,
// CodeOpeningPlain, named by the counter, at its place. It measures
// the contrast of the counter's ground role, the face role when it
// names none, against the face role, counted as the contrast
// criterion counts it, against instrumentPlain. A counter with no
// ground role of its own always has a contrast of one.
//
// A frame with no horizon and no counter gives no finding.
func seenCriterion(proud, deep float64) sassess.Criterion {
	return instrumentPerFrame(instrumentSeenID,
		func(frame instrumentFrame) []sassess.Finding {
			return instrumentSeen(frame, proud, deep)
		})
}

// instrumentSeen is what is found of a frame's horizons and counters,
// in the order of the frame's parts: for a horizon its proud finding,
// its deep one and then its bare one, and for a counter its plain one.
func instrumentSeen(frame instrumentFrame,
	proud, deep float64) []sassess.Finding {
	var found []sassess.Finding
	for _, part := range frame.parts() {
		switch value := part.value.(type) {
		case cluster.Horizon:
			share := value.Proud() / value.Opening()
			if share > proud {
				found = append(found, instrumentProudFinding(
					frame, part, share, proud))
			}
			if share < deep {
				found = append(found, instrumentDeepFinding(
					frame, part, share, deep))
			}
			if !instrumentFixed(frame, value) {
				found = append(found,
					instrumentBareFinding(frame, part))
			}
		case cluster.Counter:
			plain := instrumentPlainRatio(frame, value)
			if plain < instrumentPlain {
				found = append(found, instrumentPlainFinding(
					frame, part, plain))
			}
		}
	}
	return found
}

// instrumentProudFinding is the advisory of a ball whose cap stands a
// share of its opening's radius forward, more than the most.
func instrumentProudFinding(frame instrumentFrame, part instrumentPart,
	share, most float64) sassess.Finding {
	return frame.advise(part, CodeBallProud,
		instrumentMeasure("cap's height over its opening's radius", "",
			share, most, false),
		fmt.Sprintf("%s's cap stands %.3f of its opening's radius in "+
			"front of the plate, above the most %.3f", part.path,
			share, most),
		fmt.Sprintf("make %s bigger or its Window smaller, so that "+
			"its cap stands less far through the plate, or pass a "+
			"higher MaxProudShare", part.path))
}

// instrumentDeepFinding is the warning of a ball whose cap stands a
// share of its opening's radius forward, less than the least.
func instrumentDeepFinding(frame instrumentFrame, part instrumentPart,
	share, least float64) sassess.Finding {
	return frame.warn(part, CodeBallDeep,
		instrumentMeasure("cap's height over its opening's radius", "",
			share, least, true),
		fmt.Sprintf("balls too deep: %s's cap stands %.3f of its "+
			"opening's radius in front of the plate, below the "+
			"least %.3f", part.path, share, least),
		fmt.Sprintf("make %s smaller or its Window wider, so that its "+
			"cap stands further through the plate, or pass a "+
			"lower MinProudShare", part.path))
}

// instrumentFixed is whether a word of any face of the frame stands
// within the opening of a horizon, at the word's place on the plane.
func instrumentFixed(frame instrumentFrame, ball cluster.Horizon) bool {
	hole := cluster.Opening{ID: ball.ID, At: ball.At,
		Radius: ball.Opening()}
	for _, face := range frame.made.Faces {
		for _, word := range face.Words {
			if hole.Covers(artwork.Point{X: face.At.X + word.At.X,
				Y: face.At.Y + word.At.Y}) {
				return true
			}
		}
	}
	return false
}

// instrumentBareFinding is the advisory of a horizon with no fixed mark
// in front of it.
func instrumentBareFinding(frame instrumentFrame,
	part instrumentPart) sassess.Finding {
	return frame.advise(part, CodeHorizonBare, sassess.Measurement{},
		fmt.Sprintf("%s has no word of a face within its opening to "+
			"read the attitude against", part.path),
		fmt.Sprintf("add a word to a face, such as a small aircraft "+
			"mark, within the opening of %s", part.path))
}

// instrumentPlainRatio is the contrast of a counter's ground role,
// the face role when it names none, against the face role.
func instrumentPlainRatio(frame instrumentFrame,
	counter cluster.Counter) float64 {
	ground := instrumentRole(counter.Ground, cluster.RoleFace)
	return instrumentRatio(instrumentLuminance(frame.scheme, ground),
		instrumentLuminance(frame.scheme, cluster.RoleFace))
}

// instrumentPlainFinding is the advisory of a counter whose ground is
// so near the face that only its edge shows it.
func instrumentPlainFinding(frame instrumentFrame, part instrumentPart,
	ratio float64) sassess.Finding {
	return frame.advise(part, CodeOpeningPlain,
		instrumentMeasure("contrast of the ground on the face", "",
			ratio, instrumentPlain, true),
		fmt.Sprintf("%s has a ground with a contrast of %.3f against "+
			"the face role, below the least %.3f", part.path, ratio,
			instrumentPlain),
		fmt.Sprintf("give %s a ground role whose colour stands out "+
			"from the face role", part.path))
}
