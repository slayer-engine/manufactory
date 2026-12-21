# Instrument Prompts for Manufactory

This page is for an agent that has never made a gauge. It says what an
instrument is, shows one made in Go, and shows how to assess it and read
what comes back. Every code named here is checked against the package by
`TestInstrumentPromptsNameOnlyWhatExists` and the test it is paired with.

## What an Instrument Is

A `cluster.Instrument` is one gauge, clock or readout as it is to be
made: a case, what is printed on its face, the parts that move, what
lights up, and any smaller instruments set into it. It names the signals
it reads and holds none, so the same instrument can be drawn from a
recording, a set file or a made-up ramp.

Its frame is the face. Lengths are millimetres. The middle of the case is
the origin, x runs to the right and y runs up, and z comes out toward
whoever reads it. Angles on a dial are degrees, nought at twelve o'clock
and growing clockwise. Colours are never written on a part. A part names
a colour role, such as `ink` or `needle`, and the instrument's
`cluster.Scheme` says what colour each role is.

The assessment looks at the same instrument in metres. `InstrumentSubject`
turns the millimetres of the face into metres, with the case's middle at
the origin and every part flat at z nought, so that a finding's region can
be asked of any other scrith tool.

## The Parts

- `Face`: printed scale, ticks, numerals, bands and words. No joint.
- `Needle`: a hand turning about a pivot. Its joint is `joint.Turn`.
- `Card`: a printed disc turning under a fixed mark. Its joint is
  `joint.Turn`.
- `Tape`: a part sliding up and down a strip. Its joint is `joint.Slide`.
- `Counter`: a row of numbered drums, as an odometer has. Its joint is
  `joint.Roll`.
- `Board`: a row of split-flap cells. Its joint is `joint.Flap`.
- `Horizon`: an attitude indicator's ball. Its joint is `joint.Ball`.
- `Readout`: a lit panel or tube from ninjafilm. No joint.
- `Chart`: a strip of map run behind a window and lit from behind. No
  joint: its plate stays, and its print follows the signal.
- `Inset`: a smaller instrument set into this one. Its parts have
  their own joints.

A counter has a `joint.Roll` for each drum and a board a `joint.Flap` for
each cell, named by `cluster.PartID`, as are the parts of an inset.

Readouts, charts and counters sit wholly behind the face plate and are seen
through holes cut in it. A horizon's ball sits behind it too, but with
its cap standing forward through its hole, and an inset is sunk until
its highest part is level with the plate.

The case makes room for them: its depth is the well they need plus at
least 1 mm, so a counter of ten faces wants a case about 35 mm deep.
Give such an instrument a `Case.Depth` to match, or it is refused,
saying how deep the well is and how deep the case.

A horizon's hole has the radius of its `Window`, or 0.6 of its `Radius`
when that is nought. The cap stands through it as far as the hole lets
the ball come, and needles are raised to clear a cap that stands higher
than they would. Give the ball a bigger `Radius`, or a smaller `Window`,
for a shallower cap, and a fixed word of a face over the hole to read
the attitude against.

A chart is a strip of map run behind a window and lit from behind, as a
period map projector's film is. `Wide` and `Tall` are the window, `Long`
the strip, and `Per` how many millimetres of strip one unit of the signal
is. Lines, marks and words are drawn on the strip in its own plane, from
its start, and `glow` lights it from behind. In a profile, a route of
three lines and two turning points, run along as `distance` grows:

```yaml
charts:
  - id: route
    signal: distance
    per: 0.5
    at: {x: 0, y: 0}
    wide: 40
    tall: 30
    long: 200
    lines:
      - {from: {x: -10, y: 10}, to: {x: -10, y: 80}, stroke: 1.5}
      - {from: {x: -10, y: 80}, to: {x: 12, y: 120}, stroke: 1.5}
      - {from: {x: 12, y: 120}, to: {x: 12, y: 190}, stroke: 1.5}
    marks:
      - {at: {x: -10, y: 80}, radius: 2.5}
      - {at: {x: 12, y: 120}, radius: 2.5}
    glow: 1.5
```

A horizon follows an attitude, not a signal. In a profile, write the
signals for pitch and roll under `signals:` and name them in an
`attitudes:` block, as
`attitudes: {own: {pitch: pitch-deg, roll: roll-deg}}`, and give the
horizon `attitude: own`.

An instrument has its own lighting, so its gauges read at night: its
printed marks and needles shine, and its case, bezel, tape and glass do
not. In a profile write `lighting: {level: 1.5, role: ink}`. The level is
how brightly, as a multiple of the colour that shines, nought for none;
the role, when given, is the one colour all shine in. An inset with no
level takes its host's.

## A Tachometer, Made and Assessed

This is a round gauge, 40 mm in radius, with a scale from 0 to 8 over 270
degrees and one needle.

```go
rpm := scale.Scale{
    Least: 0, Most: 8, Start: -135, Travel: 270,
    Major: 1, Minor: 1, Format: "%g",
}
tach := cluster.Instrument{
    Name:  "tach",
    Title: "Tachometer",
    Scheme: cluster.Scheme{Name: "dark", Roles: map[string]string{
        cluster.RoleFace:   "#1a1a1a",
        cluster.RoleInk:    "#f0f0f0",
        cluster.RoleNeedle: "#ff6a00",
        cluster.RoleBezel:  "#808080",
    }},
    Case: cluster.Case{Radius: 40, Depth: 20, Bezel: 3},
    Faces: []cluster.Face{{
        Scale: rpm,
        Dial: scale.Dial{
            Radius: 34, MajorLength: 5, MinorLength: 3, Stroke: 0.6,
            NumeralAt: 25, NumeralTall: 4.5, BandAt: 30,
            Font: "plain", WithNumerals: true,
        },
    }},
    Needles: []cluster.Needle{{
        ID: "needle", Signal: "rpm", Scale: rpm,
        Length: 30, Tail: 5, Width: 1.5,
    }},
}
```

The assessment needs the instrument, and what it reads over the time to
look across. A needle that reads `rpm` is given a ramp here. Each call
returns an error, which is checked as usual and left out to keep the
example short.

```go
// err is an ErrInstrument when the instrument does not validate.
subject, err := massess.InstrumentSubject(tach)

// err is an ErrInstrument when a limit or the span makes no sense.
suite, err := massess.InstrumentSuite(massess.InstrumentOptions{
    To: 10 * time.Second,
    Bound: cluster.Bound{Signals: map[string]signal.Signal{
        "rpm": signal.Ramp{From: 0, To: 8, Over: 10 * time.Second},
    }},
})

// err is an ErrInvalidSubject when subject was not made as above.
report, err := suite.Assess(ctx, subject)

for _, found := range report.Findings() {
    fmt.Println(found.Severity, found.Code, found.PartPath)
    fmt.Println("  ", found.Message)
    fmt.Println("  change:", found.Hint)
}
```

This tachometer has no findings, and `report.OK()` is true. Make its
numerals 2 mm tall, `Dial.NumeralTall: 2`, and the report says:

```text
warning numeral-small face-0
   the numerals of face-0 are 2.00 mm tall on a dial of radius 34.00 mm, a
   share of 0.0588 against the least 0.0800
  change: raise Dial.NumeralTall to at least 2.72 mm, or pass a lower
  MinNumeralShare
```

## Reading a Finding

- `Code` names one thing the maker can change. The list below names them.
- `Severity` is `advisory` for a suggestion and `warning` for a likely
  defect. `report.OK()` is true with advisories and false with warnings.
- `PartPath` is the part's name in the subject: `case`, `face-0` for the
  first face, the name of a needle, card, tape, counter, board, horizon or
  readout, and for an inset its name, a stroke and the part's.
- `Region` says where on the face, in metres on the instrument's own plane.
- `Measurement` says what was measured against what: `Measured` against
  `Limit`, with `Minimum` true when `Measured` should have been at least
  the limit. A finding with no number to measure has none.
- `Message` says what is wrong and `Hint` says what to change.

## The Loop

1. Make the instrument.
2. Assess it with `InstrumentSubject` and `InstrumentSuite`.
3. Read the findings, warnings first, and decide which to act on.
4. Change the field the hint names.
5. Assess again, and compare with `next.Delta(prev).Improved()`.

```go
next, err := suite.Assess(ctx, subject)
if next.Delta(report).Improved() {
    // something was put right, and nothing new went wrong
}
```

`Improved` is true when at least one finding was resolved and none was
introduced. Change one thing at a time, and an assessment that is worse
points at the change that made it so.

## The Findings

Limits are picked, not measured, from panel gauges read at arm's length.
`InstrumentOptions` can change the numeral share, the tick gap, the
contrast, the web between openings and the least and most a ball's cap
may stand forward, as a share of its opening's radius; a limit of
nought is the one picked here.

- `numeral-small`, warning: numerals too small. Change `Dial.NumeralTall`.
- `ticks-crowded`, warning: ticks too close. Change `Scale.Travel`, `Major`.
- `ticks-many`, advisory: too many ticks. Change `Scale.Major`, `Minor`.
- `stroke-none`, warning: no width to draw. Change `Dial.Stroke`, `Width`.
- `mark-off-face`, warning: dial past the face. Change `Dial.Radius`, `Case`.
- `needle-short`, advisory: short of its ticks. Change `Needle.Length`.
- `needle-long`, warning: past its dial. Change `Needle.Length`.
- `needle-pegged`, warning: signal past scale. Change `Scale.Least`, `Most`.
- `signal-unbound`, advisory: name not bound. Change `Bound`, `Signal`.
- `part-off-face`, warning: part past the face. Change the part's `At`.
- `parts-collide`, warning: two parts overlap. Change one part's `At`.
- `region-dead`, advisory: region never lit. Change `Display.Control`.
- `region-small`, advisory: region too small. Change the region's marks.
- `digits-overflow`, warning: number too long. Change `Format`, `Cells`.
- `contrast-low`, warning: ink near its ground. Change scheme colours.
- `opening-crowded`, warning: an opening cut too near another, or too near
  the edge of the face. Change the part's `At`, or its size.
- `mark-in-opening`, warning: a tick, a numeral or a word printed where the
  face plate is cut away. Change the part's `At`, or the dial.
- `ball-proud`, advisory: a ball's cap stands far through its opening.
  Change `Horizon.Radius` or `Window`, or pass a higher `MaxProudShare`.
- `ball-deep`, warning: a ball set so far behind its opening that its cap
  reads as a flat disc down a hole. Change `Horizon.Radius` or `Window`,
  or pass a lower `MinProudShare`.
- `horizon-bare`, advisory: no word of a face within the opening of a
  horizon to read it against. Add a `Word` to a `Face` over the horizon.
- `opening-plain`, advisory: a counter's ground too near the face's colour.
  Change the counter's `Ground` role, or the scheme's colours.

What each one asks, in more words:

- Numerals are measured as their height over the dial's radius. The least
  share is 0.08, so on a dial of radius 34 they should be at least 2.72 mm
  tall.
- Ticks are measured as the arc between neighbours on the dial's radius.
  The least gap is 0.8 mm. Give the scale more degrees of travel, a larger
  dial, or fewer ticks. More than 400 ticks on one scale is `ticks-many`.
- A tick stroke of nought, or a band of width nought, cannot be drawn, and
  the face is refused when it is drawn.
- A dial, or a band with half its width, must reach no further from the
  middle than the case's radius less its bezel. On a square case the same
  is measured along x against half the width and along y against half the
  height.
- A needle shorter than 0.9 of the radius its ticks begin on is
  `needle-short`. A needle longer than its dial's radius is `needle-long`.
  A needle's dial is the first face at the needle's pivot.
- A needle or tape is `needle-pegged` when its signal, at a time looked
  at, goes below the scale's least or above its most. A wrapping scale is
  never pegged. The value furthest outside is the one measured.
- A signal or attitude that the instrument reads and the bound does not
  give is `signal-unbound`, told once for each name.
- A card, tape, counter, board, horizon, readout, chart or inset must stay
  on the face as a dial does, and two of them must not cover the same
  place. Boxes that only share an edge are not a collision.
- A region of a panel narrower than 0.3 mm is `region-small`. A region no
  controller lights at any time looked at is `region-dead`. Digits that
  write more characters than they have cells, not counting a full stop,
  are `digits-overflow`.
- Contrast is the brighter luminance plus 0.05 over the darker plus 0.05,
  with luminance counted as 0.2126 of red, 0.7152 of green and 0.0722 of
  blue as linear light. The least is 3. Each role is measured once, against
  the face role, on the first part that uses it.
- Openings are the holes cut in the face plate for readouts, charts,
  horizons, counters and insets. Two of them, or one and the edge of the
  face, should leave at least 1 mm of plate between;
  `InstrumentOptions.MinWebMM` changes that.
- A tick's outer end, a numeral's middle or a word's place that falls inside
  an opening is lost with the plate, and is `mark-in-opening`, told once for
  each face and opening.
- A ball's cap stands in front of the back of the plate by its radius less
  the root of its radius squared less its opening's radius squared. Over
  0.5 of the opening's radius it is `ball-proud`, for it is then a dome
  that pushes needles and glass far forward. `MaxProudShare` changes that.
- A ball whose cap stands forward less than 0.1 of its opening's radius
  is `ball-deep`, and its message begins with the words `balls too deep:`.
  It reads as a ball down a hole. Make the ball smaller or its `Window`
  wider; `MinProudShare` changes the least.
- A horizon is `horizon-bare` when no word of any face of the instrument
  stands within its opening. A needle, a card or a tape moves, and does
  not count as a mark to read against.
- A counter's ground role, the face role when it names none, is measured
  against the face role as contrast is. Under 1.25 the window of the drums
  shows only by its edge, and is `opening-plain`.

An inset is assessed in its own frame and its own scheme, or the scheme of
the instrument it is set into when it has none. Its parts are named by
`cluster.PartID` from its name.

## Assessment Is Help, Not a Gate

A finding is not a failure. The suite reads an instrument and says what
looks hard to read and what would help; it never refuses an odd one. A
gauge may be small on purpose, crowded on purpose or pegged on purpose.

Read each finding, decide, and change what you agree with. The only errors
are `ErrInstrument`, for an instrument that does not validate or options
that make no sense, and `ErrInvalidSubject`, for a subject that
`InstrumentSubject` did not make.
