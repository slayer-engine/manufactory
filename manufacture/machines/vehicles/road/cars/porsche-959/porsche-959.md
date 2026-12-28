# Porsche 959 Komfort: how it was built, and what went wrong

The road car of 1986 to 1988, silver, stock. Recipe: porsche-959.yaml, beside
this page. Six passes, then one test with a small author. Rounds 7 to 9 were
planned and called off, the car being held good enough. It was never passed
by a fresh judge in its final state: round 5 had no judge and neither did
round 6. It is recognised at once from behind. Faults of form remain.

Every shape number that is not published was a guess from text. No photograph
or drawing was looked at, by the authors or the judges.

## The numbers

Axes in the description: ground y 0, centreline x 0, +x to the car's right,
z 0 midway between the axles, forward is -z. A recipe rail point is
[along, out, up], which is [z, x, y].

Published (German and English Wikipedia, auto-data, autozine):

| what | metres |
|---|---|
| length | 4.260 |
| width without mirrors | 1.840 |
| height | 1.280 (the 959 S is 1.240; do not use it) |
| wheelbase | 2.272 (2.300 in some databases is a rounding) |
| track, front / rear | 1.504 / 1.550 |
| ground clearance | 0.12 to 0.18; model at 0.15 |
| front tyre | 235/45 VR17, 0.643 across, 0.235 wide |
| rear tyre | 255/40 VR17, 0.636 across, 0.255 wide |

Guessed, and used in the finished recipe unless noted:

| what | value |
|---|---|
| overhangs, front / rear | 0.93 / 1.06 (only their sum, 1.988, is firm) |
| nose / tail | z -2.066 / +2.194 |
| roof peak | z +0.15, y 1.28 |
| cowl / screen top | z -0.55 y 0.898 / z -0.22 y 1.215 |
| belt, bottom of side glass | y 0.915 |
| half-width at z -1.95, -1.50, -1.14 | about 0.71, 0.86, 0.885 |
| half-width at the doors / hips (z 1.14) | 0.812 / 0.920 |
| wing crown y at z -1.86, -1.71, -1.50 | 0.682, 0.757, 0.802 |
| haunch crown y at z 1.14, 1.45, 1.75, 1.98 | 0.894, 0.908, 0.945, 0.978 |
| arch ovals | 0.365 along, 0.362 up, centre y 0.32 |
| headlamp | centre x 0.635, y 0.70; half sizes 0.094 by 0.072 |
| headlamp slope | about 43 degrees back, 0.20 long |
| wing | z 1.70 to 2.07, top 1.010, underside 0.960 |
| tail lamp band | y 0.62 to 0.74, x +/-0.775 |
| mirror | from x 0.665 out to about 0.965, y 0.985, z -0.45 |
| exhaust outlets | x 0.42, y 0.29, radius 0.04 |
| engine lid grille | z 1.17 to 1.58, x +/-0.45, seven slats |

The body is 1.84 wide as built and 1.89 over the mirrors.

## Steps

### Before round 1

A description was written from text: dimensions, a side silhouette table, plan
half-widths, a list of what people get wrong, and a 25-item checklist with
tolerances.

The body was not made with warp: at 72 cells a 4.26 m car has
59 mm cells, and a warp-profile tapers only from one end to the other. The
body became rails (lines along the car with one smooth skin through them),
openings (outlines cut out) and traces (the skin inside an outline drawn on a
flat view, for glass, lamps and shut lines).

### Round 1

Changed: the whole car, 11 rails on 21 shared stations. Every published
dimension met at once (side view 4.26 by 1.28, wheelbase 2.269).

Assess: buried arch roofs, a buried exhaust plug, floating mirrors, handle and
wiper, a badge overlap. All moved or removed. Left: 32 sharp-edge notes on
warp parts and some facet notes on trace corners that were not meant as flats.

Eye: recognisable at once. Judge 23 of 25; failed the wing (a thin blade laid
on level haunches, tips overhanging dark gaps) and the lamps (sunken round
eyes with bright rings).

15 faults in all: mirrors as capsules on 0.18 m of
bare tube; five loose paddles over a thin-spoked wheel; windows with straight
chords and kinks; A pillar at 33 degrees from level; chrome exhaust tubes
hanging behind the valance; contour wrinkles behind the lamps; side vents like
stuck-on grilles; no sill; a flat shelf in the fastback; a square nose in
plan (0.76 half-width only 0.09 back from the tip).

Done in code: rails now keep their curvature even along the car (monotone
curves had kinked the highlights); an outline takes curve and round together.

### Round 2

Changed: wing made a second rails body, a hoop. Haunch crest raised to 0.95 at
z 1.75. Cowl to -0.55, screen top to -0.22. Panes for glass. Dished one-piece
wheel with five wedge holes. Mirrors as wedges. Sill 0.045 proud.

Assess: one floating mirror, mended. Left: 12 sharp-edge notes, 2 facet notes.

Eye: judge 23 of 25; failed the wing join and slot (slot 0.12 high against
0.09, ending in straight black-edged walls).

15 faults: wing a rectangular
slab, chord 0.40 against 0.33; side glass a slit (belt 0.94, door glass 0.245
tall); lamps cartoon eyes (white egg bowl, a ring only 0.076 across); knobs on
the wing tops by the cowl and hollows on the bonnet; jagged blades at the four
lower corners; each mirror two separate blobs; sill running dead straight
nose to tail like a bolted skirt; loose shut-line ends.

The knob was in the data: the crest rail went .862, .905, .91 and stopped.
Done in code: a hoop's end is closed to its own outline (a fan from the ring's
middle had filled the slot); each trace is its own mesh and a refusal names
the part.

### Round 3

Changed: chord to 1.72 to 2.06, slot closing in a curve, crest climbing evenly
(.828, .858, .880, .888, .890), belt down to 0.915, sill made a soft turn and
kept only between the arches, ribbed lens in a metal bowl, mirrors one body
each, vent strakes 14 to 18 mm deep, shut lines closed into loops.

Assess: nothing floating, buried or overlapping. 16 sharp-edge warnings, 8
facet notes. It found no fault of form, this round or the next.

Eye: a 959 at once from behind, not from in front. Judge 23 of 25; failed the
wing join and lamp form.

12 faults: the lamps were pointed leaves 0.40 m long,
laid 64 degrees from upright, because the crest fell at only 26 degrees
through them (measured on the rail afterwards: 35, 26, 13 degrees); wing ends
drooping like sausages; wheels like stamped hubcaps; mirrors like clubs on
0.3 m necks; haunch crest at 0.965 against a wing top of 1.00, so the loop
vanished in side view.

### Round 4

Changed: the crest under the lamp made to stay high and then fall (.575 at
z -1.985, .640, .705, .765, .800, .815, .820 at -1.50), gutter and shoulder
with it, so the lamp's patch of skin was nearly flat across. Wing legs dived
under the haunch. Larger wheel holes. Mirror shell on a fin.

Assess: clean. 17 sharp-edge notes (16 before), 17 facet notes. Not acted on.

Eye: the lamps were round, 0.20 long, laid back 43 degrees, and the front was
a 959. Judge 24 of 25, one marginal (wings 0.13 above the bonnet against 0.08
guessed).

10 faults: wing a square-cornered slab in plan; folded slivers and
black creases at both slot ends; haunch too high and level, leaving the wing
0.05 above it and a boxy upright tail; mirrors lozenges on a raw bar; lamps
like portholes; a pale chin strip stuck under the mouth; sharp points at all
four lower corners; shut lines stopping in mid-panel.

Done in code: a trace drawn on the rear had also come out on the bonnet, both
facing the rear. A trace now keeps to the skin nearest the viewer; the reach
key says otherwise.

### Round 5

Changed: haunch let down (.893 at 1.14, .920 at 1.98), tail face leaning, wing
swept in plan (0.58 half-width at the front station, 0.66 at the rear), legs
with no ends, mirrors short teardrops at x 0.665 (at 0.70 assess had them
floating 2 cm off the glass), lamps flusher, chin strip removed.

Assess: clean again. 16 sharp-edge, 18 facet notes. Not acted on. The car's
own three tests passed (published sizes, what sets it apart, nothing buried or
floating).

Eye (no judge; the sheet and a wing close-up only): five faults found after it
by a reviewer. The nose a slab from lamp to bumper; the wing a block on a
level tail; rings in the paint by the wing ends; hard lower corners; lettering
too faint. Also seen: the front had lost its 2 cm of chin with the strip.
Lowering the haunch in this round had been a mistake.

### Round 6

Changed: nose dropped in one curve (top rail 0.47 at the tip, was 0.50; wing
crown lowered); haunch raised again into the wing (.908 at 1.45, .945 at 1.75,
.978 at 1.98, .957 at 2.06); lower corners rounded with two added rails; a
third floor rail; lettering in trim, 6 mm strokes, 32 mm high.

Assess, with four new checks: corner-hard 1 (chin, 80 degrees at once), then
body-sag 1 (the floor hung 44 mm under its lowest rail, caused by following
corner-hard's own rails) and mark-faint 1 (brightness 0.48 on 0.51), with 25
to 27 facet notes. Then daylight past both arch walls and through the vent
ahead of the rear wheel: true, and closed with the numbers it printed.

The checks were wrong five times on the way: body-sag at a nose tip and on a
hoop's legs, mark-faint on brass over silver, fitment-gap on lamps set in
holes, plate-grey on a clear lens.

Eye: haunches stood up as small horns beside the wing ends in the rear view;
rings in the paint of the hollows; sill thin. Nobody judged this round with
fresh eyes and no sculptor's report was written for it.

### The ratio

| round | assess found by itself | only an eye found |
|---|---|---|
| 1 | buried, floating, overlapping parts | 15 |
| 2 | the last of the same | 15 |
| 3 | 0 | 12 |
| 4 | 0 | 10 |
| 5 | 0 | 5 |
| 6 | 1 (daylight, three places) | 3 |

Repeats are counted. The judges' 25-item scores were 23, 23, 23, 24 while
their fault lists stayed long: the checklist passed things that looked wrong.

## The exam

Given: one small model, the first committed recipe (the car as of an early
round), the coachwork and warp guides, what assess prints, and the published
dimensions. No picture, no notes. Six runs allowed. It used two, took under
three minutes, and stopped because nothing was left that it could act on.

| finding | start | what it did | end |
|---|---|---|---|
| corner-hard | 1 | pasted the three printed rails | 0, right |
| daylight | 2 | sized both arch walls to the numbers | 0, right |
| plate-grey | 1 (5 parts) | chrome to plate on all | 0, wrong for a lens |
| nose-flat | 1 | gave one rail of thirteen its new points | 1 |
| part-faceted | 21 | nothing | 25 |

26 findings at the start and 26 at the end. It reported 25 and four chrome
parts; its own files show 26 and five.

A judge who was not told which was which scored two views of each: before, 13
pass, 2 fail, 10 not seen; after, 12 pass, 3 fail, 10 not seen. The car did not
get better. What it got wrong:

- The nose came out dented and rippled round the lamp units. nose-flat named
  one rail's numbers and said to do the others likewise; it did the one.
- The lamp lenses went dark: plate-grey named a clear lens, and it obeyed.
- It could not act on part-faceted: the advice was for the code, and a recipe
  has no key for it. The count rose from 21 to 25.
- Width printed 2.03 m against a published 1.840 and was not a finding. It
  guessed the mirrors and left it.
- Faults assess never mentioned stayed: lamps as deep sockets, mirrors as
  drums on rods, wing ends lying on the haunches, no sill, windows with
  corners.

What it shows: a finding that prints the thing to paste, or the numbers for a
box, is done rightly the first time. A finding that says to do the rest the
same way is not done. Noise hides the true ones. The words for plate-grey and
part-faceted were mended afterwards; the exam was not taken again.

## Feedback

Worst first.

1. The wing laid on top. A thin foil was put across haunches that lay level at
   y 0.89 and fell to 0.862 under it. Its ends, 0.862 out, hung past the car:
   a plank on a shelf. A rails body in a hoop mended the shape: level at 1.01
   out to x 0.45, turning down through [out 0.62, up 0.987] and [0.735, 0.945]
   to a foot at [0.755, 0.825] under the skin, with the haunch crest raised to
   meet it. Found by eye. Assess passed it.
2. The join and the slot. The legs ended in flat faces, then in notches, then
   in slivers, folds and tongues, through four rounds.

   What mended it: legs
   buried 5 mm or more under the haunch so that nothing of the wing is outside
   x 0.79; end stations where the whole hoop is a thin blade with its legs
   drawn up, so the legs have no ends; a slot that closes in a smooth curve.
   If a sliver stays, move the leg deeper, not nearer. Mostly mended: thin
   streaks and horns beside the ends remained. Eye only.
3. The haunch height, wrong three times. Too low (0.89), and the wing was a
   separate plank. Too high and level (0.965), and the loop vanished into a
   hump with a knob; the tail went boxy. Let down (0.92), and the wing was a
   block on a level tail.

   It has to sweep up: about .90 at z 1.40, .912 at
   1.55, .935 at 1.70, .962 at 1.85, .98 at 1.98, then round and down, leaving
   the wing's top near 1.01. Eye only. No check can tell: the R32's spoiler,
   which is right, meets its body at the same 22 to 28 degrees.
4. Lamps as leaves. A round outline seen from in front was dropped on a wing
   top sloping 26 degrees and smeared to 0.40 m long. The fault was in the
   surface, not the outline. Make the crest stay high and then fall, so that
   the lamp's patch is flat across and laid back about 45 degrees. Mended.
   Eye, then measured on the rail. Assess passed it.
5. Lamps as eyes and sockets. First a bowl 45 mm in, a ring at 36 mm and a
   10 mm bright bezel: portholes. Then a chrome bowl that mirrored the sky: a
   white egg. What made lamps: metal bowl 22 mm in (out -0.022), a ribbed lens
   12 mm in, a clear cover flush (out 0.0005), a dark line 3 mm wide where the
   bezel was. Mended. Eye. Assess passed it.
6. The nose a slab. Bonnet and wing ran out nearly straight and then dropped.
   Over the last half metre each needs four or five points, each step down
   steeper than the one before, upright only at the foremost point (z -2.066,
   y 0.43), with no hollow under the lamp. Mended in round 6. Eye.

   Assess
   passed it, and rightly by its rules: the R32 and R35 have upright noses.
   A pocket in the side outline was tried as a measure: 15 cm on the R35,
   which is right, and 2 cm here, which was wrong.
7. Mirrors. Capsules on bare tubes, then brick and egg, then bulb on a long
   neck, then lozenge on a bar. One body from the door outward mended it:
   placed at [0.665, 0.985, -0.45], turned 90 degrees, a foot 5 cm deep
   swelling to 11 by 14 cm and closing round at 28 cm. It still cast grey
   patches on the door and wing. Eye. Assess caught only the floating.
8. Wheels. Loose paddles over a thin-spoked warp-wheel (five gaps wider than
   the spokes); then a flat plate 0.486 across over a 0.432 rim with small
   trapezoid holes (a hubcap, and the tyre wall looked thin). Better: a dished
   face about 0.486 with five large openings from radius 0.08 to 0.195, spokes
   and holes about equal, a lip line at 0.227, the warp-wheel behind with
   count 1. A faint beaded ring stayed where the rim tube showed. Eye.
9. Windows cut with scissors. 6 points and round 0.025 for the door glass, 5
   for the quarter. 15 points for the door and 12 for the quarter, 6 to 9 cm
   apart where it bends, with round 0.2, made windows. The good ones do not use
   curve: true, which with round could fold on itself and be refused. Eye.
10. Hard corners. A rail marked edge: true on paint folded the skin 80 degrees
    and left sharp points and fins at all four lower corners. Now corner-hard
    prints two rails that round it to about 3 cm. Then the floor sagged: after
    a softened corner a wide flat needs a third rail about 5% of the way to
    the middle. Found by eye; both are checks now.
11. Lettering. Ruby on a ruby band could not be read; dark on red is only a
    contrast of 1.17. Trim colour, strokes 6 mm, letters 32 mm, the word about
    0.40 wide. Found by eye; mark-faint now.
12. A pillar and fastback. The door glass front edge lay at 33 degrees; about
    45 reads as this car. A shelf with a slight hollow aft of the rear window
    broke the roof arc: keep y about 1.15 at z 0.75, 1.02 at 1.14, 0.93 at
    1.45, 0.875 at 1.75, never bending back. Mended. Eye.
13. The knob and the dented bonnet. One rail point out of step with its
    neighbours makes a ripple or a knob. Compare second differences along the
    rail and across to the next. A valley beside a bonnet must be a soft
    trough 12 cm wide or more, with neighbours differing in slope across the
    car by no more than about 12 degrees. Mostly mended. Eye.
14. Rings in the paint. The paint sees itself in the hollows and the renderer
    follows a reflection once, so the edge is hard. Drawn without the wing they
    stayed. Not mended. No check: every good car has such hollows (the R32 has
    forty). A shallower, wider valley shows it less.
15. Stuck-on parts. A chin strip as a separate roll, a single 0.6 m black bar
    across the roof, a handle as a bright stick 19 mm proud, vents as pale
    rods over flat holes, exhaust tubes far past the valance. Each was mended
    by making it part of the skin or setting it in: tips no more than 3 cm
    past the valance, strakes body colour, flush, angled with the arch. Eye.
16. The sill. A scribed line, then a skirt the length of the car, then a
    running board, then thin. It wants about 3 cm proud between the arches
    only, turning over 3 cm, tucked under 3 cm, none ahead of or behind the
    arches. Still thin at the end. Eye.

### Where the code stopped an author

Kept for whoever meets the same refusal. Most were mended during the rounds.

- A trace deeper than about 25 mm on a tight turn failed with two faces
  running one edge. Keep deep under 2 cm and put a flat box behind a mouth.
- Two traces of one finish that touched failed the same way (mended).
- A line trace on a part placed with at and turn-deg was refused (mended), and
  a warp-tube ring used instead drew beaded.
- On a rear or front trace, beyond limits |x| and not z.
- A rails body has no cap control: a hoop's end was fanned from its middle and
  filled the slot (mended).
- No ring repeat: spokes and ribs are written out one by one.
- A NAME:WIDE camera zooms only on the car's middle; wing ends need their own
  camera. A camera may not look straight down.

## In what order to build it next time

1. Set the published numbers first: length, width, height, wheelbase, tracks,
   tyres. These were never the trouble.
2. Draw the top rail from the side and the waist from the plan. Waist the doors
   to 0.812, hips 0.92, nose 0.71 half-width at z -1.95.
3. Before anything is fixed to it, shape the nose in side view: one curve,
   steepening, over the last half metre, and the wing crown staying high enough
   through the lamp that its patch lies back about 45 degrees.
4. Sweep the haunch up into where the wing will be (.908 at 1.45 to .978 at
   1.98). Let the tail face lean.
5. Give the lower edge rounded corners from the start: two rails 2 to 3 cm
   apart at each, a third 5% on before the flat floor. No edge: true on paint.
6. Cut arches and openings, and put the dark walls behind the arches at once,
   sized to the hole and no higher than the skin.
7. Make the wing as one hoop body: thin blade stations at both ends with the
   legs drawn up, legs under the haunch skin, nothing outside x 0.79, top 1.01,
   underside level at 0.96, 45 to 50 mm thick.
8. Glass with many closely spaced points and round 0.2. Door front edge about
   45 degrees. Belt 0.915. One unbroken roof arc to the wing.
9. Lamps: bowl 22 mm in, lens 12 mm in, cover flush, dark 3 mm line.
10. Mirrors as one turned body each, short, from the glass corner out.
11. Wheels: warp-wheel with count 1 behind a dished face with five big holes.
12. Vents as openings or deep traces with body-colour strakes flush with the
    skin. Sill 3 cm, soft, between the arches only.
13. Shut lines as closed loops or running into glass. Lettering dark on red,
    large. Lamp band lenses 3 mm apart in one dark surround.
14. Look from rear-quarter close and rear close at the wing ends, and from
    front-quarter close at the lamps, after every change to either.

## Checks assess does not have yet

Each is for a fault only an eye found. None of these is written.

- Smeared outline: for each traced or cut lamp, its longest against its
  shortest span measured on the skin, against the same in the view drawn.
  A round that comes out 0.40 by 0.14 should name the slope under it.
- Deep socket: how far the brightest part of a lamp sits behind the paint,
  against the lamp's width; and a bright ring wider than 5 mm round it.
- Legs that end in air or in faces: for a painted part that declares it grows
  from the body, every end station must lie under the host's skin by 5 mm.
  It needs a key to declare it; angle alone cannot tell (the R32).
- Sliver at a slot: two painted skins crossing at a shallow angle, so that a
  thin wedge of one shows past the other.
- Glass with corners: the turn at each vertex of a glass outline against its
  round radius; more than about 20 degrees at a short radius reads as cut.
- Loose shut line: a line's end that lies on open paint, on no other line,
  glass, opening or edge.
- Mirror on a neck: bare stalk longer than about a third of the shell.
- Hubcap wheel: the face's radius against the rim's, and the area of the holes
  against the area of the spokes.
- Long pipe: a pipe standing more than 3 cm past the skin it leaves.
- Showing under: a dark box or pipe end seen below the lowest painted rail
  from the front or rear.
- Flat tail: the measure nose-flat takes, taken at the tail.

The shape of nose and tail cannot be checked from the model alone. It needs
the car's own outline to compare with.
