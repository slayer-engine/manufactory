# Hull Prompts for Manufactory

This page is for an agent that has never carved a hull. It says what a
carved hull is and which way its axes run, shows a small one carved and
assessed in Go, and shows how to read what comes back and how to change
the recipe in answer. Every code named here is checked against the
package by `TestHullPromptsNameOnlyWhatExists` and the test it is paired
with.

## What a Carved Hull Is

A carved hull is a recipe for `scrith/scene/voxel/carve`: a box of cubes,
filled and carved in order by shapes, such as a loft of cross-sections
for the outside, a box for a room and a convex solid for a window. The
recipe's own axes are x east, y north and z up, counted in cubes. How far
a cube is, in metres, is the `size` you give when you assess it.

The hull is drawn as a smoothed mesh of triangles, which is the skin.
Under it, the recipe also says exactly how far any place is from its
surface, which is the form. The suite judges the skin against the form: a
skin that follows the form is the hull as carved, and one that does not
shows the steps of the cells.

The frame the suite reads it in is the frame of the recipe's form, in
metres, with the middle of the recipe's box at the origin. X is the
recipe's east, Y is its up, and Z is its south, so the recipe's north
runs toward minus Z. It is an aircraft's own frame, x to starboard, y up
and the nose toward minus z, when the recipe's east is starboard and its
north is the nose.

The suite calls along the Z axis, across the X axis and up the Y axis.
Along is the recipe's north, across its east and up its up. A station is
a Z, a place across an X and a height a Y. Every place in the options
is in this frame and in metres, and so is every region a finding gives.

## The Parts

The subject has two parts, each with the hull's box, which is the
recipe's dims at `size` about the origin.

- `form`: the recipe's own surface, as a distance, below nought inside.
- `skin`: the mesh a set would stage for the recipe at the pitch.

The skin is the one a set stages, by the same rule. A recipe with a
`surface-tolerance` is contoured directly from its form. Any other is
sampled into cells at the pitch and fitted, and the smoothing rounds it.
When the pitch does not divide the recipe's height, the skin is moved up
by half of what its cells overrun, so its floor lies on the box's floor.

## A Cabin, Carved and Assessed

This is a cabin five metres a side: a box of ten cubes each way, half a
metre a cube, with a room carved from cube 2 to cube 8 that leaves walls
of two cubes. The cubes are large so that the numbers are round; a real
hull is carved at a centimetre or two a cell.

```yaml
dims: [10, 10, 10]
palette:
  1: [200, 200, 200]
ops:
  - fill: {box: {min: [0, 0, 0], max: [10, 10, 10]}, paint: 1}
  - carve: {box: {min: [2, 2, 2], max: [8, 8, 8]}}
```

Read it with `carve.Read`, then make the subject and the suite. Each call
returns an error, which is checked as usual and left out to keep the
example short.

```go
recipe, err := carve.Read(source)

// size is metres a cube, pitch metres a cell, smoothing from 0 to 1.
// err is an ErrHull when any of them, or the recipe, makes no sense.
subject, err := massess.HullSubject("cabin", recipe, 0.5, 0.5, 0)

// err is an ErrHull when an option makes no sense.
suite, err := massess.HullSuite(massess.HullOptions{
    MinWallM: 1.1, Pieces: 2,
})

// err is an ErrInvalidSubject when subject was not made as above.
report, err := suite.Assess(ctx, subject)

for _, found := range report.Findings() {
    fmt.Println(found.Severity, found.Code, found.PartPath)
    fmt.Println("  ", found.Message)
    fmt.Println("  change:", found.Hint)
}
```

The room is sealed, so its walls are a piece of the skin that shares no
corner with the outside, and `Pieces: 2` says that two are right. The
walls are two cubes, a metre, and the least asked is 1.1 m, so the report
says:

```text
warning wall-thin form
   24 faces are on walls thinner than 1.1000 m, the thinnest 0.9980 m
  change: thicken the wall in the recipe, or pass a lower MinWallM
```

The wall is found to a hundredth of the pitch, 0.005 m here, so a metre
reads as a hair under. The skin has six outer and six inner rectangles,
each of two triangles, so 24 faces stand on walls that thin.

Thicken the walls by carving the room smaller, `min: [3, 3, 3],
max: [7, 7, 7]`, so that they are three cubes, and the finding goes.

A sight is a straight line from one place to another, in the same frame.
Add `Clear: []massess.HullSight{{Name: "eye", From: maths.V(0, 0, 0),
To: maths.V(4, 0, 0)}}` to the options, a line from the middle of the
room east through the wall, and the report also says:

```text
warning sight-blocked form
   sight "eye" should pass clear, and 0.8750 m of its 4.0000 m is inside the hull
  change: open the way for "eye": carve the opening wider or move the sight
```

## Reading a Finding

- `Code` names one thing the maker can change. The list below names them.
- `Severity` is `advisory` for a suggestion and `warning` for a likely
  defect. `report.OK()` is true with advisories and false with warnings.
- `PartPath` is `form` for what is measured on the recipe's own surface
  and `skin` for what is measured on the mesh that is drawn.
- `Region` says where, in metres in the hull's frame: a box a cell either
  side of the place, and the place as its `Focus`.
- `Measurement` says what was measured against what: `Measured` against
  `Limit`, with `Minimum` true when `Measured` should have been at least
  the limit. A finding with no number to measure has none.
- `Message` says what is wrong and `Hint` says what to change.

## The Loop

1. Carve the recipe.
2. Assess it with `HullSubject` and `HullSuite`.
3. Read the findings, warnings first, and decide which to act on.
4. Change one thing in the recipe, or in how it is sampled.
5. Assess again, and compare with `next.Delta(prev).Improved()`.

```go
next, err := suite.Assess(ctx, nextSubject)
if next.Delta(report).Improved() {
    // something was put right, and nothing new went wrong
}
```

`Improved` is true when at least one finding was resolved and none was
introduced. Make the new subject from the changed recipe with
`HullSubject` again; a hull is assessed as it is carved, so a change to
the recipe is a new subject. Change one thing at a time, and an
assessment that is worse points at the change that made it so.

## The Findings

Limits are picked, not measured, from the A-12's forebody carved at about
a centimetre a cell. `HullOptions` can change the steepest a face may lean
from the form, the share of the skin that may be stepped, how far a corner
may stand from the form, the least wall in metres and in cells, and the
share of places that may differ from their mirror. A limit of nought is
the one picked here. A list left empty is not looked at.

- `hull-proportion`, warning: two chords not in the ratio wanted. Change
  the shape or the ratio's `Want`.
- `hull-stepped`, warning: faces that lean from the form as steps do.
  Change `smoothing`, `surface-tolerance` or the pitch.
- `hull-off`, warning: a corner of the skin stands from the form. Change
  `smoothing` or the pitch.
- `wall-thin`, warning: a wall under the least in metres. Change the
  recipe's walls, or `MinWallM`.
- `feature-thin`, advisory: a wall of a cell or two. Change the pitch or
  thicken the part.
- `sight-blocked`, warning: a line that should pass clear meets the hull.
  Change the opening or the sight.
- `sight-open`, warning: a line that should meet the hull passes clear.
  Change the post, the bulkhead or the sight.
- `room-tight`, warning: the hull stands in a room or too near it. Change
  the room, the recipe or `Margin`.
- `hull-lopsided`, warning: not the same on both sides of the middle.
  Change the recipe, or leave `Mirrored` unsaid.
- `hull-open`, warning: an edge of the skin has one face alone, a hole.
  Change the pitch, or thicken the part.
- `hull-pieces`, warning: the skin is in more pieces than asked. Change
  the recipe or the pitch, or `Pieces`.
- `look-coarse`, advisory: a look held to the most places, so far apart.
  Change the room or the pitch.

What each one asks, in more words:

- A proportion is the Of chord over the Over chord. A chord is a line
  across the whole hull's box, at a station and a height, or at a station
  and a place across when it runs up. It is measured on the form, in steps
  of a quarter of the pitch, from the first place inside to the last.
- Each end of a chord is then found to a hundredth of the pitch, so a
  box's chord is its width, and across a room it is the hull's outside.
  A ratio further from `Want` than `Within` is a warning, and so is an
  Over chord of nought.
- A face is stepped when it leans more than 12 degrees from the form's
  own outward direction at the face's middle. The direction is the way the
  form's distance grows fastest, worked a quarter of a pitch either side.
  When more than 0.02 of the skin's area is stepped the skin is one
  warning, at the middle of the stepped faces. A skin at smoothing nought
  is the exact wrap of the cells, and curved forms show it.
- A corner of the skin is off when it stands further from the form than
  half a cell. All of them are one warning, at the worst. A heavily
  smoothed small part shrinks and shows it, and so does a pitch that does
  not divide the recipe, whose last cells stand past the form.
- A wall is measured from the form's surface nearest the middle of each
  face of the skin, found by moving along the form's outward direction by
  the form's distance, twice. From there the walk goes in, in steps of a
  quarter of the pitch, until it is out of the form, the end found to a
  hundredth of the pitch, or past the greater of the limits. Under 0.02 m
  is `wall-thin`; the message counts the faces.
- Under two cells, and not under the least in metres, a wall is
  `feature-thin`: a coarser sample could lose it, so sample finer first.
- A sight is walked on the form in steps of a quarter of the pitch, both
  ends included. A clear sight is `sight-blocked` at the first place
  inside the hull, measured as how much of its length is inside, which is
  the places inside times the space between places. A blocked sight that
  has no place inside is `sight-open`, at its middle.
- A room is a box that has to be empty, with at least `Margin` between it
  and the hull. The suite looks along each side of it at places no more
  than two cells apart, and at least 24, in every combination, so the
  inside is looked at as well as the faces. The least distance found is
  measured against the margin, a place inside the hull counting below
  nought. A `Margin` below nought or not finite is refused.
- When `Mirrored` is asked, the suite looks along each side of the box,
  from its low end across to its middle, at places spaced the same way,
  and at each asks whether the place and its mirror are both inside or
  both outside. More than 0.002 of the places unlike their mirror is
  `hull-lopsided`.
- A look takes at most 1048576 places in all, which holds a room of 2 m
  at a pitch of a centimetre. When that cut a look so that its places
  stand more than two cells apart, `look-coarse` says how far apart they
  do stand, at the room's middle or the box's. A feature smaller than
  that spacing can be missed, so a coarse look is never silent.
- An edge of the skin on one face alone is open, unless other edges lie
  along it end to end, or it lies along a longer one. The skin is welded
  so that corners at one place are one corner. The exact wrap, at
  smoothing nought, joins cells into rectangles, and where a rectangle's
  side is met by smaller sides of another plane's they close each other,
  so a closed skin is closed at any smoothing. An open edge is a hole.
- Pieces are faces joined through shared corners. `Pieces` unsaid is one,
  and more is `hull-pieces`, at the middle of the smallest piece. A piece
  that floats is often noise from the recipe, or a part thinner than the
  pitch has cells for. A sealed room is a piece of its own, its walls
  sharing no corner with the outside, so say `Pieces: 2` for one. A room
  open to the outside through a window is one piece with it.

## What the Suite Cannot See

The suite judges geometry against the recipe's own form. It does not
judge these, and a clean report is silent on them:

- the look of the glass, its tint, reflections or distortion;
- colour, paint and shading, which are the palette's and the renderer's;
- anything smaller than a cell, which the pitch cannot hold, and a
  feature of a cell or two that a look between places can miss;
- whether the reference numbers of a proportion are themselves right: it
  holds the hull to the ratio given, not the ratio to the aircraft.

## Notes From the First Hull

To be filled from the A-12 forebody's sculptor's notes.

## Assessment Is Help, Not a Gate

A finding is not a failure. The suite reads a hull and says what looks
unlike the form it was carved from and what would help; it never refuses
an odd one. A hull may be stepped on purpose, thin on purpose, or in
pieces on purpose.

Read each finding, decide, and change what you agree with. The only
errors are `ErrHull`, for a hull that cannot be assessed or options that
make no sense, and `ErrInvalidSubject`, for a subject that `HullSubject`
did not make.
