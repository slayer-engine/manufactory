A room aboard a vessel, for somebody who writes it and cannot see it.

A wall that meets a round hull is one part, `shape: bulkhead`, and not strips
laid up in steps. Size is its width, height and thickness. `under` says where
the hull's middle is from the wall's own middle, and the hull's inside radius:

    - {name: fore/high, shape: bulkhead, finish: painted-boards, at: [2.75,1.615,-2.70],
       size: [9.2,1.15,0.05], under: {middle: [0,-3.575], radius: 5.295}}

A gas tube that follows a rib is bent to it: give it `radius:`, the radius of
the rib's face, and set it round the hull with `around:`. A straight one touches
its rib in the middle and stands off at both ends.

Glass in a hull is `panes:` on its `plated-hull`. With a `crown:` there is glass
down each side and plate over the top. With `open: true` and a crown there is a
hole and no glass, for a room that goes up into a sail. Write the same panes on
the ship's hull and on the room's, or one looks out at the back of a plate.

The inside of a sail is four parts of `shape: sail-lining` with one `lining:`
between them, whose `part:` is side, fore, aft or deck. Its sections are the
sail's own; the walls follow them. Four parts, or there is a hole in it.
The sail itself wants `let-in: {middle: [x,y], radius: r}`, r in the thickness of
the hull's plate, or its flat foot closes the opening and hangs in the room.

For a hatch in a sail's top give the same `let-in` a `way: [x, z, half]`: a square
way straight down through it. A ring wider than the square's corners hides them.

An open bridge is bent to one round, so that everything on it meets. Pick the
round's middle and nought there. Then the boards inside, the plate outside and the
cap rail over both are each one radius: `turned` parts with `arc: [-180,0]` for the
bow, boxes along each side, and one `limb` with `up: [0,1,0]` for the cap rail, all
the way round. Boards are one box, `around:` the middle, with a dark part behind.

A bridge's cap rail is 1.05 to 1.10 m up. Whoever stands there has half a metre
clear round his middle and the rail within 0.7 m; ask that of the file, from his
ankles to over his cap.

A canopy is frames and flat panes that stand on a rail: a `raised-panel` in
watch-glass, `around:` the vault's axis and repeated along it. In clear-glass what is
dark behind two panes goes to brown mist. Never a closed `body` of glass on a deck:
its belly lies in the deck, and comes through it in rags.

A rib stops at the edge of an opening. A turned part with `arc: [-74,-18]` is a
rib from the floor up to 74 degrees, to starboard, on a hull turned by
`turn-deg: [90,0,0]`; `arc: [-162,-106]` is the one to port.

A ring round a hull is `turned`, never a `duct`: a duct is an engine's, and has a
black disc in its after end, which is a wall across the ship.

A spiral stair is one part, `shape: spiral-stair`, with `spiral:` {rise, risers,
radius, newel, from-deg, step-deg, thick, rail}. There is one tread fewer than
risers. `landing:` is a tread one steps off at, where the rail is open, and
`under:` the deck it goes up to a hatch in. A riser is 0.17 to 0.22 m, and there
is 1.95 m over every tread or it is refused.

Small dogs do not climb a spiral stair. Where they live, a guard has no gap over
45 mm below 0.45 m, and the stair a gate that high at its head and foot. A
gallery they can walk has the same, by thin rods along it under the wires.

A deck in a round hull stops short of it, and the glass leans away from its edge.
That gap is a drop. Fill it with bars no more than 45 mm apart, on bearers, and
the light still comes up. A rail with a post every 0.30 m is a guard for people
and none for a small dog: put low bars all round, and across every gate.

A passage is 1.1 m wide or more between its panels, and nothing hangs below 2.0 m
down its middle. A doorway 0.8 by 1.97 cuts the wall in three: a piece each side
and one over it, in the room's file and in the passage's, at the same place. The
rooms' cross walls stop at the passage's wall. Put its row in the ship's ways.

Look at every room once from 0.3 m off the floor, which is where a dog is. Panelling
wants a skirting there, or its lowest bevels are a row of black slots; a long dark
floor wants a low lamp or two in the skirting; and the back of a settee is a view.

A walk over a machine hangs on rods from the crown, clear of her by a hand where it
can be. Look at what is over it too: a thing let into the hull from outside may come
through, and nobody sees that until somebody walks there.

Before a deck is made wider, work out what of it shows from the door below, and
widen the side that does not. Leave 2.1 m under the lowest knee.

What stands in a room three times is a file of its own, placed three times. It is
then one mesh; three copies in the room's own file are three.

A Persian rug is `shape: rug` with `medallion: {size, corner, kilim, worn}` in its
`rug:`. Eight colours: field, border, line, medallion, corners, rose, gold, stem.
Pile is 0.012 to 0.015 m for bare feet, and a border a sixth of the rug's width.
`worn` is where one stands up and sits down, never the whole rug.

A dog's bed is `shape: dog-bed`, with `dog-bed:` {ring, front, pad, slept, cloth,
fleece}. Size it by the dog curled up: width less two rings is the room inside. The
front is a third of his height or less, to step over. Leave 0.6 m of way to it.

Soil in a tub is `shape: soil`, size [radius, depth, 0]. Its place is its top,
where the plant's own nought goes.

A house on the outside of a round hull is `shape: deckhouse`, never a box: a box
stands on its middle and hangs at its sides. Its foot is cut to the plate:

    - {name: garage/house, shape: deckhouse, finish: gunmetal, house: {
        sections: [[14.0,2.55,9.10,0.30],[20.1,2.55,9.10,0.30]],
        round: [[11.5,5.5],[14.5,5.44],[17.5,5.24],[20.5,4.9]],
        thick: 0.04, lap: 0.14, roof: [15.5,19.9,2.25], fore: {},
        aft: {door: [2.24,5.56,8.70]}}}

- a section is [z, half its width, its top, its shoulder's radius]. `round` is
  the hull's own [z, radius], copied from its sections.
- two that end at one z with one section are flush. Make a casing, a house and a
  fairing that way, and lay a thin one 12 mm proud over each joint for a strap.
- `lap` is how far the foot goes into the plate: more than her deepest dent.
- `flare: [[14.0,2.4],[20.1,2.2]]` turns the sides out in a curve as they come
  down, so that they run into her plate as one skin: [z, how wide the curve is],
  two metres or more. Without it a side meets the plate at a corner, like a shed
  on a barrel. Give two that meet the same flare there, and end the frames and
  the rivets where the upright ends, since the curve carries none.
- the last section of a fairing has its top just under the hull's, and it is gone.

What is stowed is set down by its own nought, and stands on its wheels or its
feet. `StowedInto` says `stowed-into` for a car with a strap or a column through
it. Leave 0.85 m between two cars, to stand in and open a door.

Pictures are hung from a list, one row to each, in `hangings/SHIP.yaml`. A room
called SHIP-ROOM says `pictures: SHIP` and takes its rows:

    - {picture: bowl-of-fruit, manner: cezanne, room: saloon, wall: aft,
       at: [-0.88,1.50], wide: 0.62, frame: walnut, light: hood}

`at` is how far along the wall, and how high, the picture's middle is; its height
follows from its canvas. The middle is at 1.50 m, where eyes are. The wall must be
flat and bare behind all of the frame. A frame that floats: the wall's own number
in `walls:` is not where the boards are.

`light: lamp` counts as one of the 64 points of light, and is for a big picture;
`hood` only glows. One big one where people stop, and small ones in a row where
they walk; a wall of equal pictures is a shop.

Light, by the faults it makes:
- a hard line, or an oval with an edge: a lamp that is a point, inside a shade.
  Give it `across:`, as wide as its flame and glass. It then counts as nine.
- speckles in the glass: more than 64 points of light in the scene. Add them up,
  nine for each lamp with a width.
- a colour from nowhere: a tinted lamp that no thing in the room explains. A
  picture may glow, but give it no lamp of a strong colour.
- a corner that is black: put a small shaded lamp there. Low, warm and shaded is
  dim; empty and black is unlit.
- a beam in the water that comes from nowhere: a spot in the scene that is at no
  lamp. Begin it at the mouth of a housing and aim it as the housing points.

Gas tubes along a rib are a mess when one sees glass, clips and ends. Make each rib
one tube the whole way over (`radius:` bends it), and lay it in a trough with its
open side to the rib. Then only the light on the rib shows. `wash: {over, wide,
colour}` in its `gas:` is that light: over from the tube to the rib's face, wide to
each side. Both ends go into something, and no tube passes in front of anything.

A tube lights nothing but its wash. Give the room its light with lamps of no width
along the tubes, one to every two metres, `arc: 150` and warm: many small ones that
cross make no hard shadow. Add up what falls on a book at every seat. A big room at
an exposure of 7.8 wants 0.15 or more; under that a person says it is dark.

A lamp under a shade is two: one that starts below the rim (`beyond:` more than the
shade is deep), and one of a hundredth of its strength inside, for the lining.

`turn-deg: [x, y, z]` turns about x first, then y, then z. A bent tube that lies
across its rib in a picture was turned in the wrong order.

A machine is often written with a wall round it, to be shown in alone. Do not cut
the wall out to put it in a ship. Say `aboard: false` on the wall and `aboard: true`
on what joins it to the ship, and ask for its component `aboard` there.

What a person does in it, by numbers:
- a way through is 0.6 m wide at the least, and 0.9 m from door to door.
- doors that face one another are in line, and no furniture is between them.
- a locker's top is 0.6 m high and 0.4 m deep, with a fiddle rail 4 cm high.
- a door has a room or a hatch behind it, on the far side of the same wall: the
  wall in the next room's file is cut there too. Never paint a view behind a pane.
  Write the door, and the two places it joins, in the vessel's table of ways.
  Assess says `way-nowhere` for a door with nothing behind it, `way-walled` for
  one with a wall there, and `room-shut-in` for a room with no door.
- a pane or a bulkhead is as tall as its own deck. A whole round of the hull shuts
  the deck below as well.
- every cupboard has a knob, and every door a lever at 1.06 m.
- no rug lies on another, and none under the edge of a door.
- wood wider than half a metre is several planks; the finish sees to it.

A quilt lies down. Loose is how much too much cloth there is, .08 for one slept
under; heft is its weight, .8 for an old one. Heft 0 with loose .17 is a raft.
