# Skyline GT-R (BNR32): how it was built, and what went wrong

The 1989 Nissan Skyline GT-R two-door, in gunmetal on five-spoke wheels. It
was taken as far as a coupe with glass, wheels, lamps, wing and shut lines,
and was never accepted: the work was stopped with the car in bad shape. There
were 20 passes, in a generated scene, a Go study and then a YAML recipe.

There is no recipe beside this page. The one that came out of the study is
`doc/examples/bnr32-rear-quarter.yaml`, drawn with
`doc/examples/bnr32-rear-quarter-studio.yaml`. Do not copy its body.

What is wrong with the best Go car, in plain sight: it reads as a smooth
coupe of its decade and not as an R32. The wheel blisters barely show. The
nose is a low wedge with white blocks for lamps. The tail lamps hang past the
rounded rear corners. The wing is a small thin stub close to the deck. The
glass is opaque and looks pasted on. The recipe's car is worse in full view:
a slab tail, pillars like a tube frame, a sill rod hanging under the doors.

## The numbers

Metres. X across the car, Y up, minus Z forward. Ground is Y = 0. Z = 0 is
midway between the axles, not the middle of the length.

Published (Nissan Heritage Collection and the brief):

| What | Value |
|---|---|
| Length, width, height (no mirrors) | 4.545, 1.755, 1.340 |
| Wheelbase, axles at Z | 2.615, at -1.3075 and +1.3075 |
| Track front and rear, hubs at X | 1.480, at +/-0.740 |
| Tyres | 225/50R16, 0.225 wide |
| Tyre radius (worked from the size) | 0.3157 |
| Engine | RB26DETT |

Guessed or measured off photographs:

| What | Value |
|---|---|
| Front overhang | 0.918 (124 of 614 body pixels, side photo) |
| Rear overhang | 1.012 (the rest) |
| Nose and tail Z | -2.2254 and +2.3196 |
| Half-width at the doors | 0.815, leaving 0.0625 for each blister |
| Arch radius | tyre radius plus 0.045 |
| Door front and rear edges | 0.336 and 0.62 of length from the nose |
| Windscreen, along | 0.337 to 0.458 of length |
| Rear glass, along | 0.689 to 0.823 of length |
| Tail lamp centres | X +/-0.461 and +/-0.669, Y 0.687 |
| Lamp: bezel, red ring outer and inner | 0.090, 0.075, 0.033 radius |
| Wing blade | Y 1.071, Z +2.11, half-span 0.754, chord 0.246 |
| Wing blade shape | 0.056 thick, middle 0.021 above the tips |
| Mirror centre | X +/-0.889, Y 0.95, Z -0.44 |
| Headlamp centre | X +/-0.50, Y 0.58, about Z -2.18 |

The front overhang was guessed as 0.895, then 0.850, then 0.918. The recipe
disagrees with the study: hubs at X +/-0.745, wheel radius 0.325, roof about
1.31. The published track and tyre size give 0.740 and 0.3157.

The body sections of the final study. Along is a share of length from the
nose. Sill, shoulder and crown are shares of the 1.340 height. Plan scales the
half-width. Roof is the roof half-width in metres. Join them with a cubic that
goes level at each high and low.

| Along | Sill | Shoulder | Crown | Plan | Roof |
|---|---|---|---|---|---|
| 0 | .140 | .439 | .479 | .79 | .58 |
| .024 | .106 | .460 | .520 | .946 | .58 |
| .087 | .121 | .488 | .549 | .987 | .58 |
| .202 | .139 | .537 | .603 | 1 | .59 |
| .304 | .148 | .560 | .666 | 1 | .60 |
| .352 | .150 | .568 | .760 | 1 | .604 |
| .448 | .150 | .580 | .955 | 1 | .606 |
| .503 | .150 | .584 | .994 | 1 | .605 |
| .585 | .150 | .590 | 1 | 1 | .60 |
| .658 | .150 | .600 | .986 | 1 | .596 |
| .717 | .150 | .610 | .903 | 1 | .59 |
| .832 | .160 | .615 | .733 | 1 | .58 |
| .865 | .165 | .614 | .714 | 1 | .58 |
| .945 | .178 | .609 | .710 | .988 | .58 |
| .982 | .196 | .593 | .695 | .954 | .58 |
| 1 | .235 | .558 | .633 | .809 | .58 |

On those sections: the blister is extra width that peaks over each axle,
falls as a bell to about a third at 0.48 from it, and dies above the
shoulder. The lower third tucks in by 0.059. The ends are rounded in plan by
pulling them back 0.167 x (X / 0.815) to the fourth power.

## Steps

No run of assess on this car is recorded. The checks named below are the
study's own.

### Generated scene from a parameter script

1. First draft. A script emitted a lofted body in voxels, box fittings,
   wheels and an engine. A person saw a barrel-shaped lower body, a circular
   section, a steep glasshouse, a plank wing, and almost no difference
   between door and rear haunch. With the fittings taken off it was not a
   car of any kind. The inputs of this pass are lost; the pictures remain.
2. Same files, edited, at higher quality. The pictures were later written
   over, so what it looked like is not on record.
3. Revised loft. Body operations went from 20 to 24 on a 20 mm lattice.
   More lower volume and stronger lamps. A slab still ran through the lamps
   and the wing edges were bare and sharp. 14 of 20 exterior fittings were
   boxes. Higher sampling did nothing for it.
4. Control run: wheelbase 2.50, front track 1.52, height 1.39. Hubs and
   wheel openings followed. This showed that the frame drove the arches. It
   was not done again on any later body.

### Convex sections drawn from photographs

5. Belt raised, glass raked, bumper openings split, deck moved. The 19 mm
   lattice with edge refinement failed in staging: `triangle 22529 has no
   area to face a way by`. The other views were cancelled.
6. Retried at 19.2 mm with refinement off. It built. Two things changed at
   once, so the cause was never found. A person saw a better side outline,
   but broad flat faces, hard corners, a slab side with no shoulder, and
   white block headlamps standing proud of the nose. 10 of 21 fittings were
   still boxes.

### Tail rebuilt in solids and grafted on

7. The voxel body was cut off at Z 1.77 and a new bumper, lamp panel, deck
   and wing were made from rounded blanks, with bored lamp sockets. The
   recesses and the slot under the wing read well from straight behind.
8. Checked rerun with more sampling. From straight behind it looked right.
   From the quarter the blanks were stacked blocks, with a hard vertical
   join down the side where the new tail met the old quarter. Making a
   better tail on its own had broken the larger shape.

### One continuous body, four stages, six fixed cameras

9. Clay, first try. One field from the section table, arches cut, no parts.
10. Clay, second try. More bumper wrap and tighter fender swells. In side
    view it is very hard to tell from the first. No later change to the body
    shape is on record.
11. Openings, first try. The screen and side glass masks met and ate both
    front pillars. The roof edge was ragged.
12. Openings, second try. Paint was reserved between the panes and the side
    window top was lowered. Pillars came back.
13. Hardware, first try. Failed: `curve re-enters end trim zone at start
    mouth`, on a short tilted sweep. No pictures. Mended by hiding the start
    of the core 4 mm further back.
14. Hardware, second try. The stock wheel showed its brake face on one side,
    hiding the spokes. The wing stays came up through the blade.
15. Hardware, third try. Cosmetic spoke faces were laid over both sides, the
    stays trimmed, the tailpipe shortened.
16. Finish. Shut lines, gloss, gunmetal, glowing red rings, four samples a
    pixel. The study's checks passed: arch samples, an open front mouth, a
    door groove of the right depth, mirrored field, two cut lamp panels with
    four open sockets. A person saw thick dark lamp surrounds, a bare centre
    panel, flat graphic lenses, simple headlamps, opaque glass, harsh wheel
    faces and little lower trim, and the faults listed at the top.
17. Packaging view with the body taken off. Pipes ended short of the engine,
    cage feet stood on nothing, pipes led nowhere.

### The YAML recipe

No notes were kept for these three. What follows is from the files.

18. Rear quarter only, built of surface patches with bored sockets and
    grooved lines. Its close-up is the best tail of the whole effort: lamps
    seated, wing on two feet. The front half of the car did not exist. The
    lamp panel, bumper and quarter met as separate slabs.
19. Whole car, rewritten as round-cornered bars smooth-joined into one body,
    with a box glasshouse. In full view: slab tail, roof rails and pillars as
    a tube frame running past the roof corners, a floating sill rod, a wing
    like a bent hoop, a blunt stub of a nose.
20. Headlamps darkened. Nothing else changed.

## Feedback

Worst first.

**The car is nobody's car.** The author made the skin one smooth field, with
16 sections and soft blends everywhere. It looked like any coupe: no crisp
shoulder, no real blister, a soft roof. Wheelbase and size were right and it
did not help, because they allow many screens, pillars, fenders and bumpers.
Found by eye. The study's checks passed it. Not mended.

**The body as a heap of bars.** The recipe unions round-cornered tubes for
bumpers, roof cap, pillars, rails, sill and arches. Every bar stayed visible:
pillar ends stuck out, the sill floated, the tail was a box. A close-up of
the rear quarter had looked good the pass before. Found by eye. Not mended.
The `coachwork` guide now says to build a body from rails.

**Barrel and plank.** The first loft had circular sections and box fittings.
With fittings removed there was no car. Found by eye. Mended by sections with
a sill, belt, crown and tuck. The useful test is to draw the body bare.

**Fittings doing the body's job.** Most fittings were boxes, so every outline
they drew was a rectangle: wing, tail panel, lamps, handles. Found by eye.
Mended in the study by rounded solids and sweeps, never fully at the nose.

**The grafted tail.** A tail made separately read well from behind and showed
a hard vertical join from the quarter. Found by eye. Mended by putting deck
and fascia back into the one body field.

**Lamps off the corner.** The body's ends are rounded in plan, and the tail
lamps were set on one flat depth near the rear. The outer lamp shows past the
corner in the pure side view. Found by eye. The socket checks passed it.
Not mended.

**Eaten pillars.** The windscreen mask and the side glass mask were each
offset into the body and met at the corner. Both front pillars vanished.
Found by eye. Mended by reserving painted width. In front view the screen
surround still waves in and out.

**Wheels, handed and face-on.** One wheel design showed spokes on one side of
the car and the brake face on the other. Found by eye. Worked around with
extra faces that stand outside the tyre and hide the brake. Use a wheel that
knows its side.

**Stays through the wing.** Inclined round supports broke through the top of
the blade. Found by eye. Mended by intersecting each with a thinner shape and
looking from above.

**Sweeps that will not build.** A short tilted lamp core and a short pipe
clamp were refused for mouth clearance. Found by the build. Mended by hiding
the start 4 mm further in, or by making a straight sleeve and placing it with
the pipe's frame at a distance along it.

**Coordinate trap.** Early scripts centred the length and derived the axle
from the overhang; the final study centres the wheelbase. An old Z copied
across moves a feature. Found by eye, as wheel openings in the wrong place.
Mended by stating the datum. Align any two versions on the axle pair first.

**The contour that would not.** At 19 mm with refinement a triangle had no
area. Found by the engine. Avoided, not mended.

**Lines finer than the grid.** A 2.5 mm shut line on a 14 mm lattice, seen at
8 mm a pixel, is under half a pixel. Painted a 9 mm dark stripe instead.
Found by measurement.

**Loose plumbing.** Pipes and cage were drawn without ends to meet. Found by
eye, only once the body was removed. Not mended. Take pipe ends from engine
ports and chassis mounts.

**Too many aims.** The brief mixed a stock car, race nose slots, a roll cage
and another exhaust. Likeness could not be judged against one car. Pick one.

## In what order to build it next time

1. Write the published facts. Put Z = 0 midway between the axles, hubs at
   +/-1.3075, nose at -2.225, tail at +2.320.
2. Draw the body alone, as rails in one `body` part, from the section table.
   No glass, no parts, until side, front and top read as this car.
3. Name what it is known by, and put each into the lines: blisters wider and
   taller than the doors, the flat shoulder, the thick rear pillar, the short
   upright tail. Compare the body with the car's outline before going on.
4. Cut the arches, 4.5 cm over the tyre. Look from the side.
5. Lay the glass as traces. Leave painted pillar between screen and side
   window. Look from the top and both front and rear quarters.
6. Make one tail lamp cluster: one axis for socket, bezel, lens and core,
   about 7 mm walls. Seat it on the local skin, which curves forward at the
   corner. Look from behind, from the side and close up. Then mirror it.
7. Add the deck lip and wing. Keep daylight under the blade, and check from
   above that the feet do not come through.
8. Nose next: headlamps as traces or shallow openings flush with the corner,
   narrow grille above, wide mouth and two ducts below.
9. Wheels that are handed, with the dish outward. Then mirrors, handles,
   exhaust starting under the car, shut lines.
10. Draw the whole car after every step. A good close-up of one corner is not
    a good car.

## Checks assess does not have yet

Compared with the criteria, tales and guides in `assess`. Already there, so
left out: floating, buried and hanging parts, parts past the car's width,
overall size and wheelbase, arches against tyres, wheels against the body's
side, outline against a traced one, shapes the car is known by, round things
cut coarsely, missing glass and lamps.

1. A lamp off the corner. For each lamp, measure how far its rim stands
   behind or ahead of the skin around it, along the lamp's own axis. Also
   flag a tail lamp that shows outside the body's outline from the side.
2. A part past the nose or tail. `part-outside` looks at width only. Compare
   every part's reach fore and aft with the published length, the tailpipe
   and wing included.
3. Overhang split. With the facts holding a front overhang, or an outline,
   compare nose-to-front-axle with rear-axle-to-tail. Length and wheelbase
   can both be right with the wheels in the wrong place.
4. Air under a wing. The gap between blade and deck as a share of height, and
   the blade's size in the side view, against a figure the author looked up.
5. A foot through a blade. Look from above for any support showing through
   the top of the part it holds.
6. Paint between panes. Where a screen and a side window meet, measure the
   narrowest painted pillar. Under about 5 cm, say so. (The figure is a
   suggestion; nothing in the study measured it.)
7. A wheel that is handed wrong. On both sides of the car the spoke face
   should be the outermost thing seen.
8. Pipes and tubes with loose ends. Each end of a pipe should be inside
   another part or be a declared mouth.

## A probe on the 288 GTO

A two-pass trial of the same method on the Ferrari 288 GTO: a Go harness, a
contoured field, lamps and louvres traced as solids.

- Numbers kept: 4.290 x 1.910 x 1.120, wheelbase 2.450, overhangs 0.920 each,
  tracks 1.559 and 1.562, tyres 225 and 255 wide with radii 0.327 and 0.331.
- The contour stopped at 1048576 triangles, at 12 mm bare and again at
  15.25 mm once cuts and three paints were added. It settled at 15.25 mm.
  Budget the lattice for the painted car, not the clay.
- One roof height per section filled the space over the engine cover. The
  cabin had to end at a near-upright plane, with the two rear buttresses as
  separate rail solids. That was the strongest result of the probe.
- A single convex section cannot make the side scallop. A depth mask did.
- Oblique gill slots 46 mm wide span about three cells and stair-step.
- Rejected: studio strip lights that cast shadows over the screen and hood;
  driving lamps too far forward; a dark arch liner mask that painted a black
  patch on the hood.
- The first headlamps stood proud of the sloping chin. Seat them against the
  local setback of the nose, not a flat plane. This is the same fault as the
  R32's tail lamps.
- The stock wheel's hub was wider than the tyre (1.02 times), so rims and
  spokes were replaced and only the tyres kept.
- Side outline, hubs aligned: nose within 2 mm and roof peak 20 mm aft of the
  photo. The tail ran 102 to 113 mm long at buttress and lip. It was left,
  because one perspective photo cannot settle the true overhang.
- Moving wheelbase, rear track, rear tyre width and roof height one at a time
  moved the dependent parts, and the probe's checks passed.
