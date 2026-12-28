# Changelog

All notable changes to `github.com/slayer-engine/manufactory` are recorded here.

## v0.2.4

- **Wings, foils, spoilers, lifting bodies and an open underfloor.** A foil's
  stations can give camber and incidence, seven numbers in place of five, and a
  foil of five is as it was. `doc/examples/aero` has a profile of each and says how
  to write one. They are shapes, and say nothing of lift or drag.
- Posing a coat of hair takes about half as long, and combing it less than that.
  Every hair is where it was.
- **Mounts, mates, joints and fits are in scrith now (`scene/assembly`).** What was
  `gadgets/assembly` here went down to it, so that anything may use it. Its
  `Node` is `Assembly` there, and its `Attachment` is `Mount`. The schema of a
  gadget assembly profile stays, in `gadgets/profile`, and no profile changes.

- Air bubbles use finer oblate meshes with rings spaced by latitude so
  reflected highlights track the curvature as each bubble rises.
- **Model detail for Slayer.** Seasonal leaves now twist through their
  thickness. Needle cuticles catch a narrower highlight than bark. Fish
  fins show tapered rays that fade at distance. Stone shows mineral grain
  and rugged slopes have winding drainage channels.
- Trucks gain grooved tyres, exposed hardware, cab trim and wipers. The can,
  telescope drums and lamp housings have turned edges and recesses. Revised
  finishes distinguish glass, metal, paint, feathers and wet skin. See the
  [model review](doc/model-audit.md) for coverage and limits.
- Scavenged clusters preserve a part’s local mesh when rotating and
  translating its vertices would merge edges. This lets the Apollo stack
  dock at low detail without losing its original topology.
- The shoebill and the turkey vulture can be drawn on the GPU. Their bills and the
  vulture's bare head had a roughness in their shine too small to see, which only the
  processor could draw.
- **Architeuthis's engine is aboard.** The watertight door aft opens on a gallery:
  teak, gas along the cornices, a railed opening in the floor under a grating, and
  seven low steps up to the engine's catwalk. Her shaft goes on through two
  bearings and a gland to the screw's.
- The rings round Architeuthis's hulls are open. They were `duct`s, whose black
  discs were four walls right across the inside of her.
- **Architeuthis's observation deck.** An open bridge on top of her sail, with a
  bulwark boarded inside and plated outside, a teak grating, a binnacle, a telegraph,
  two voice pipes, a chart shelf and a lantern on a crook; a canopy of flat bevelled
  panes behind it; and a railed platform aft. A ladder goes up to it from the
  library's stair. The bubble of glass that was there lay partly in its own deck.
- A part's `let-in` can have a `way`: a square hole straight down through it, for a
  hatch.
- The marker lamps of the shuttle moored beside Architeuthis shine a tenth as bright.
  Through the sea over them they were loose green dots on the waves.
- **The dogs' lift is a lift and no cage.** A mahogany car under a coffered ceiling,
  panelled to their shoulders with bevelled glass over that, a buttoned bench, a
  rug, two glass doors that slide, and a half-round dial over the way in. There is
  no upright bar in it. Its mounts `gate/...` are `door/...-after` and `-fore` now,
  and it has a pose `shut`. The ride and its times are as they were.
- Architeuthis seen from a dog's height: skirtings to the panelled walls of five of
  her rooms, with low lamps in some of them and under the owner's bed, books in the
  backs of the bow's settees, and a strip let in where the library's boards end.
- **Architeuthis's upper passage.** An arch through the library's books opens on
  it. The cabin, the sick bay, the workshop and the wireless room have their doors
  there; there is a settle with two dogs' beds under it, a machine that tells the
  tides, and five new pictures. Aft of it a gangway hung from the hull goes over
  the engine to the garage's stair. No room aboard is shut in any more.
- **Pictures are hung from a list.** `hangings/architeuthis.yaml` has a row for
  each: canvas, room, wall, place, width, frame and light. A room that says
  `pictures: architeuthis` takes its own. Thirty new canvases hang aboard. A
  list and its canvases may come beside a vehicle's file, as in a .yaz:
  `ReadVehicleProfileBeside`.
- An assembly's part can say `aboard`: false for a wall the machine is shown in
  alone, true for what joins it to its ship. The component `aboard` has the one
  and not the other; every other view is as it was.
- Gaslight along the ribs and under the rails of the bow lights both its decks.
- For small dogs: bars over the slot by the command deck's glass, wires over the
  engine's open hatch, and a low grille on the curb of the reactor's well.
- A bottle of something cloudy can lie down.
- **Doors that lead somewhere.** Assess goes through every door of a vessel from
  a table of her spaces and her ways: `way-nowhere`, `way-walled`, `way-step` and
  `room-shut-in`. Architeuthis's passage opens on her command deck, where a sea
  was painted behind a pane, and the walls behind the captain's door, the chart
  room's, the saloon's way forward and the lock are cut through.
- Architeuthis's after passage: the saloon's iron door opens on it, the dive
  room and the bath have their doors there, and a watertight door shuts its end.
- **A house on a round hull** (`shape: deckhouse`): upright sides, a round
  shoulder and a flat top, with its foot cut to the plate all the way along, an
  opening in its roof and a door in its end. Two that meet with one section are
  flush. With a `flare` its sides turn out in a curve and run into the plate, as
  the sides of Architeuthis's garage do.
- Architeuthis's garage is part of her. A casing runs aft from the tail of the
  sail, under the sensor bay, and is the garage's sides, and those run on into a
  landing abaft it; the joints are strapped, riveted and gasketed. The roof parts
  and the stern door falls to a ramp (`pose: garage-open`), and a stair comes up
  into it from the turbine hall.
- Her four cars are in it, on their wheels, chocked and strapped down; `Cars` of
  her package says where. Assess says when something stowed goes into what is
  round it (`stowed-into`).
- Architeuthis has four outside lamps, in brass housings bolted to her, in place
  of four pods that no beam came from; `Beams` of her package is what they throw.
  Assess says when a beam begins at no lamp (`beam-adrift`), or runs into
  something as it leaves one (`beam-blocked`).
- **A larder.** What a vessel holds is rows of pieces with a kind and a way to
  lie: fruit whole, halved, sliced and settled on itself, peel, folded napa
  leaves under red paste, fillets, tuna belly, rollmops, smoked eel, sardines.
  Light comes through what is thin.
- `shape: ware` is a printed tin with a key or a ring, a stoneware crock, a
  keg, a canister or a lacquer box. `shape: rope` is laid rope, coiled down or
  along points. `shape: cradle` holds a lying bottle in two chocks, and `shape:
  stay-bar` is the bar before a row.
- **Provisions.** `shape: ware` is also a sack, lying sewn or open with a heap in
  it, a nailed case, a slatted crate, a bin, a rack of eggs, a meat hook, a net of
  onions, a cargo net, a firkin or an open stores book. What they hold is rows of
  `larder/provisions.yaml`. Sacks and cases are stencilled.
- **Cloth with nobody in it.** `shape: hung-cloth` is a towel or a jersey over a
  rail, and `slack` lets a `limb` fall in, as an empty sleeve does. The `cloth`
  guide teaches both. A ware can be a `dial` or a `slate` with print on it.
- **Every label says something.** `label:` takes an `art`, `words` and a
  `picture`; `colour` is gone, and a label with no art is refused.
- `rows` repeats a repeat another way, and `stowed` turns, pushes back, half
  empties and leaves out copies in a row. Rows of the same thing share their
  skins, each jar's filling turned its own way round.
- Glass, liquid and fruit are shaded round. They had been flat, which striped
  the bottles.
- The `larder` guide teaches all of it.
- **Dogs that go somewhere.** A row of a canid book with `of` is one dog of a
  breed, and `walks` says where it goes and what it does: a path, or legs, or
  `after` another dog, over `sills`, with the acts `look`, `listen`, `shake`, `wag`,
  `blink` and its breed's postures, `sit`, `lie`, `sniff`, `bow` and `skid`. The speed picks
  the gait: walk, trot, scamper or run. A foot that is down stays where it landed.
- `collar` in a dog's row is a strap that lies on the coat, with a buckle, a blank
  nameplate and a little vial on a ring that swings by itself.
- `CanidWay` gives every moment a walking dog can be heard: claws, feet that
  slide, and the vial.
- Assess says when a dog's foot slides or floats, when a corner is too tight, and
  when two dogs are in step or in one another. The `walks` guide teaches it.
- **A dog can be made once and moved.** `canids.Specimen.Living` makes one skin,
  one set of hairs and her stiff parts, and `Living.In` gives her in any pose. Her
  hairs are the same hairs in every frame. A frame of one near dog was 114 seconds
  of processor time and is 7. `muscle.Body.Hide` is what moves the skin.
- A skin cut from a field asks only near the surface, and hair is built by several
  hands at once. Both make the same mesh as before, corner for corner.
- A moved dog's skin no longer opens at the armpit and the flank when he stoops or
  runs: joined bones share the skin about their joint, and a muscle that slides
  over skin is known to it.
- A coat may have `guard` hairs: a small share that stand longer and higher than
  the rest. A dog's row says how uneven its colours are, `mottle`, in clouds, in
  tufts and hair by hair; every species row must have it.
- **A lift for small dogs** (`architeuthis-dog-lift`), from Architeuthis' command
  deck to the deck over it. It has nothing to push: it goes when they have stood
  still for four seconds. Poses `down`, `up`, `supper`, and `going-up` and
  `going-down`, which move the cage, its weight, the gates and the dial; `ride` is
  the whole of it, open for two dogs to come in and open for them to trot out.
- The `animal-ways` guide says how high a step, how wide a gap and how fine a
  grating may be for a small animal, and how a lift for one is written.
- `assess.AnimalWays` looks over a floor for a small animal and says where it
  could go through (`way-through`), what would take its paw (`paw-hole`), and
  what it cannot climb (`step-too-high`, `open-behind`). `WaysNet` is the same a
  part at a time, for rooms too big to be held at once.
- Architeuthis' engine room is a recipe here, by file, with a low fence of wires
  along both sides of its catwalk and across the end of its floor.
- **A dog can go up a step, over a coaming and in a lift.** `steps` in a walk are
  edges and slopes, `rides` are floors that carry it, and the act `careful` takes
  one foot off the ground at a time. A way with none of them is as it was.
- **Comanche** (`comanche-100`), the hundred foot ocean racer of 2014, by her
  published sizes: 30.48 by 7.85 by 6.80 metres under a 46 metre mast. She lies
  `upright`, `reaching` or at `full-send`, heeled on her own flotation with her
  keel swung to windward; `bare-poles`, `under-sail` or `under-spinnaker`.
- **Sails** (`shape: sail`): cloth held at its corners and filled with wind. It
  is written by its tack, clew and head, how full it is and how it twists, and
  comes with its cloths, seams, patches, battens, slides and sewn-on letters.
  Cut across, mitred, or moulded with its fibres showing. The `sail` guide
  teaches it.
- **Spinnakers.** `flown` on a sail makes it one, symmetric or asymmetric.
  Three corners and an area are enough: it works out its shoulders, its width
  and its depth, says what it chose in the vehicle's table, and refuses an area
  its corners cannot hold. Cross cut or radial, with a crown and holes.
- Assess says when something goes through a sail (`sail-through`), and when a
  spinnaker is too flat or too full to fly (`sail-full`). The `spinnaker` guide
  teaches it.
- **A yacht's deck and her painted bottom.** `shape: laid-deck` lays planks on
  a hull with tarred seams, a covering board, a king plank and a toe rail.
  `coats` on a body are paint below a line, cut exactly on it. The `yacht`
  guide teaches both, with the hull under them.
- Endeavour, the J-class cutter of 1934, is in the library: close hauled,
  upright, and under her spinnaker.
- **A boat can go about.** `tacks` at the top of a vehicle file says which side
  the wind is over as it is written, and what goes across on the other. `tack`
  there, or in a pose, puts her on it: she leans the other way, her sails and
  sheets cross, and her hull and her letters stay. Endeavour has a `port-tack`,
  and `tack: port` under `sailboat` does it for any boat made from her numbers.
- The sampan, the fishing boat and the ferry have a bow. A half worked out in
  whole numbers was nought, and cut them off square.
- **A whole yacht from a few numbers.** `sailboat: {class: j}` in a vehicle file
  is a J-class cutter, with her deck, keel, rudder, wheel, rig and sails. Length,
  waterline, beam, draft, displacement, freeboard, sheer, bow, stern, overhang,
  bilge and heel may each be said. The rest is the class's, and everything on her
  moves with her hull. Any part may be dropped, replaced or added by name.
- The depth of her hull is found, so that she floats what she weighs. Her table
  says what it came to and what she rates by the Universal Rule. A number that
  cannot be is refused, with one that would do.
- **Wing sails.** `wings` at the top of any vehicle file, or `rig: {kind: wing}`
  on a sailboat: two elements with a slot between, each on its own joint, in
  sections, with ribs that are seen through a clear skin.
- `finish: carbon` is woven cloth under a clear coat. The weave is seen close up.
- A laid deck may be `plain`, one skin in place of planks, and a body made of
  rails may have a `rake`, which leans its after end.
- `class` at the top of a vehicle file is the racing class a vessel is built to.
  `registry.OfClass` finds every boat of one. A vehicle with no row in the
  registry is refused with the row to write.
- `black-j`: a J of bare carbon with a wing. The `sailboat` and `wing` guides
  teach both constructors, and the coach walks the author of a sailboat too.
- A pose or a variant may `drop` parts by name.
- **Dolphins, and a rig that swims them.** `common-dolphin` and
  `bottlenose-dolphin` are rows in the book of whales. A row with `of` is one
  animal of a species, with its own length, fin, nicks, scars and shade.
- `swims` in a whale's row says where it goes and what it does: a path or legs,
  and the acts `breathe`, `leap`, `ride`, `roll`, `dive` and `gape`. The rig beats
  the tail to fit the speed, bends the body along its way and lets a leap fall.
  An orca may be given it too; without it she is made as she was.
- Assess says when a swim bends a back too far, hangs in the air, beats unlike its
  speed, goes too fast, or goes through another animal or a named solid. The
  `swims` guide teaches it.
- `bioforms/way` holds what both rigs share: a smooth line through timed places,
  easing, wandering by a seed, blinks, and the watch that gathers a fault.
- `WhaleWay` gives a swimming animal's skin, place, speed and breath at any time.
- **An ornithopter**, half scarab and half wasp, with wings of leaded glass. It
  parks, boards, takes off, flies and carries a car. Its shapes are for any
  vehicle: `leaded-wing` is long veins and the glass between them, `carapace`
  half a beetle's domed back, and `dial` one round gauge with a word on it.
- `ember` lights a body from inside, hottest at chosen places and brightest low.
  The guides `leaded-wing`, `carapace`, `ember` and `dial` teach the four.
- A `limb` may say which way is `up`, so that one that bends along z is not wrung.
- **Cut crystal, and a drink in it.** `cut-glass` is a glass or a decanter whose
  diamonds and flutes are facets of its shape, with a drink that light goes
  through. `ice` is one clear cube or a heap of them, melted a little, with cracks.
  The guide `cut-glass` teaches both.
- **Cloth that lies on things.** A cushion may have `straps`, webbing that rests
  on its puffs, dips to its buttons and turns over its edge. A `throw` is a
  blanket over an arm, folding as it hangs, and a stripe follows its folds. The
  guide `throw` teaches both.
- A `trace` may be a `rod` bent along its line, for a frame that goes round where
  the skin turns edge on and a strip would tear.
- New finishes: `burr-walnut`; `hide`; `worn-brass`, which hands have rubbed; `watch-glass`,
  which shows a lamp in it; and `screen-glass`, to see out through at night.
- A `dial` may be `bare`, for a hand on a joint, so that a clip can move it.
- **A vehicle can move.** A mount may hang on another with `on`, be on both sides
  with `mirror`, and be a `joint` that turns about an axis or slides along one,
  between a least and a most. A pose sets joints with `turns` and `slides`.
- A pose may play a clip: `keys`, in the words of a bioform's pose clip, and
  `beats`, with a rate, a sweep, a lead of one joint on another, and a twist that
  knows the way up from the way down. What cannot be is refused by the joint's
  name and range. What no clip moves is made as it was.
- **A vehicle can breathe, and its dials can turn.** `readings` are numbers with
  names, each with a least, a most and a rest. A clip's keys and beats move them
  as they move joints. A lamp or an ember that `follows` one is that many times as
  bright, and a dial `reads` one, so a film of all this is staged once.
- `root` at the top of a vehicle file names the mount that all else hangs on, so
  that a yacht heels, or a machine banks, whole.
- Assess steps through a clip: `swept-through` is a part carried through another,
  with the moment, the place, and the last angle that was clear. The `joints`
  guide teaches it.
- A lamp may hang on a `mount`, and goes with it: its light moves with what a clip
  moves, on a joint or under a root. `PlaceLightsAt` places lights at a time.
- **A head to be seen close.** Package `bioforms/visage` makes a human head as
  one closed skin, the inside of the mouth and the nostrils in it, out of some
  ninety numbers with usual values for women and men. `Draw` makes somebody up.
  It has teeth, gums and a tongue, and lids that ride on the eyes.
- **Mouths that follow a voice.** Package `bioforms/speech` takes the timed words
  and sounds of a person's recording, as `slayer stem-performance` writes them,
  and moves the mouth of any creature that has said its own small table; it makes
  no sound. A jaw is the least a table needs. Lips shut for every M, lie on the
  teeth for an F, and are round before an OO begins; fast sounds fall short, long
  and loud vowels open farther, and a breath is taken before a phrase.
- `visage.Speech` is the human table, `primates.SpokenKeys` makes a take into a
  pose clip, and `manufacture.MosasaurSpeech` is a table with no lips. A face has
  three new actions, `lip-bite`, `tongue-up` and `tongue-out`. The suite and the
  guide `speech` in assess find lips that never close, a mouth that flutters or
  is never quiet, a jaw past its range and a face that is dead.
- Lips that are pursed no longer leave a lump behind the corner of the mouth.
- **Faces that move.** `visage.Expression` does twenty-four things a face does,
  by the units of the Facial Action Coding System. The skin slides over the
  bone and folds, and keeps its points from frame to frame.
- **The head on a body.** `HumanSpec.WithVisage`, or `head:` in `people.yaml`,
  gives an adult such a head. The paint chart lies on it as on the old one, so
  hair, beard, brows and weather go over. `face:` is what it does, and in a set
  a pose clip turns the bones `face-smile` and the like. The captain has one.
  An adult who asks for none is made as before.
- **Haircuts.** Package `bioforms/barber` cuts a head's hair by its words:
  `hair: {cut: wolf, worn: tousled, colour: copper}` in `people.yaml`. There are
  eight cuts, six ways to wear any of them, four textures, and colourways with
  roots, ends, panels and streaks. Each is a row of data, and a new one needs no
  Go. The guide `hair` teaches them, and `Wear.Read` measures one for an author
  who cannot see it, and names its faults.
- The hairline of a head of one's own comes down over the temple in a curve and
  thins there, and hair grows right up to the ear. A crew cut stands up in
  front, crop no longer clumps, and a parting is a line and not a stripe. A cut
  has `rim`, the hair left long along the hairline: a chelsea's fringe runs on
  into the pieces beside the ears. `Read` measures all of these.
- **Curls.** The texture `curly` is real curls and not a tight wave: each lock is
  a spiral with a hand, a size and a lean of its own, springing off the head,
  open at the ends and closer at the nape. A lock is round and not a ribbon, its
  hairs cross, and a few lie beside it. Long hair pulls its curls out. The cut
  `curls` is short and thick and made of them, and `loose-curls` are bigger and
  softer.
- `hair.Layer` has `Tones`, so that a strand may change colour along itself, and
  `Surface.Along` grows a strand along places that are given. A `LashLine` has
  `Laid`, how far its lashes lean from the lid's edge.
- On a head, `tip-turn` over 0 turns the end of the nose about its foot, where
  it slid up and folded; `above-tip` is how full the ridge is just over the tip.
  `visage.Draw` draws by the numbers' names, so that a new number gives nobody
  another face. This once, whoever was made up from a seed is somebody else.
- The cheek of every such head is one smooth sheet from the wing of the nose to
  the ear, without the small folds beside the mouth, the band under the
  cheekbone and the crease below the ear. The captain's moves by up to two
  millimetres.
- An adult's head may say `pupils` and `eye-depth`, on both sides or on one. The
  living eyes, their water, the lids and the gaze go with them.
- Such a head no longer frowns at rest: the hollow on either side between the
  brows is filled, and the side of the nose runs into the socket in one curve.
  A deep eye leaves the brow where it was. The captain's moves by under a
  millimetre.
- `ear-top-out` is how far the ear's top stands out by itself. The furrow under
  the rim is shallower at its front, where what is behind the ear showed
  through it.
- Brows go up as far as people's do: `brow-inner-up` and `brow-outer-up`
  together lift them eight or nine millimetres, where it was six, and take the
  forehead with them. It creases in lines as they go, deeper with `age-brow`,
  and is smooth again at rest.
- A smile folds the cheek. A line comes from the wing of the nose round the
  mouth's corner as the corner goes up, a second one outside it in the widest
  smile, and neither is there at rest. `cheeks-up` fills the cheek under the eye
  and pushes the lower lid into an arch. The upper lip draws thin, its groove
  lies flat, and the skin of the chin goes tight.
- A lid keeps its form however far it goes: each place of its edge moves by how
  far it stands from the line between the corners, where the middle went up all
  alike and the edge rippled.
- The upper teeth are nearly a millimetre taller and stand closer and straighter.
  The gum lies on the necks of leaning teeth, in both jaws, where it hung in front
  of them and left dark gaps.
- **Freckles.** `freckles: {seed: 4, many: 0.5, dark: 0.6, spread: 0.5}` in
  `people.yaml`, or `HumanSpec.WithFreckles`, puts them in any adult's skin, with
  no years and no weather. They are the skin's own colour, warmer and deeper, in
  clusters over the nose and the upper cheeks, no two alike, and skin seen from
  far keeps the tone they give it. The guide `freckles` teaches them.
- The guides `head` and `face` teach both to an author who cannot see.
- Package `manufacture/geometry/cage` divides a net of points into a smooth
  skin, and says where on it a point of the net comes to lie.
- **Eyes to be seen close.** `primates.LivingEyes` gives any adult a clear
  cornea over a sunken iris, a white with veins and age in it, tears along the
  lids, the pink of the inner corner, and lids with a thickness that go with the
  gaze. `Human.LookAt` aims both at a point. The guide `living-eyes` teaches it.
- **Skin that has had years.** `primates.Weathering` gives an adult with living
  eyes bags, folds, crow's feet and brow lines in relief, and colour that lies in
  the skin: ruddy, mottled, spotted, with broken veins and a brow a cap has kept
  pale. Oil is a clear film of its own with small hard lights. The guide
  `weathered-face` teaches it. `pigment.NewThreads` grows the veins.
- **Beards that nobody has combed.** `primates.Grooming` sets a beard's length,
  how unevenly its white came in, how its edge thins to stubble, how far the
  moustache is off the lips, the wind in it, and long wiry hairs in the brows.
  The guide `hair-and-beard` teaches it.
- **People are data.** `people.yaml`, in the human's folder, gives an adult
  numbers of their own; each is a kind, and has a row in the registry. The
  captain is the first. An adult who asks for nothing is made as before.
- A clothed adult takes a pose clip, the coat fitted again to each pose.
- **Assess walks an author through a car.** `manufacture.CoachVehicle` takes a
  file with anything in it, or nothing, and says where its author is and what to
  do next: the facts that fix a car, a bare body of its kind fitted to them, then
  at most three things at a time, each a tale and whole lines to write.
- A vehicle file may say its car's `facts` and what it is `known-by`, and is held
  to them: each part must be there and be seen, and a line of the body must do
  what it is said to do. `outline` holds it to points traced from the real car.
- `nose-flat` lets a wide upright nose be, when its edge is turned over.
- **A car body is made from its lines.** A `body` may take `rails`, the lines
  that run along it from nose to tail, in place of sections: one smooth skin
  goes through them all. `openings` are outlines cut out of a body, a wheel
  arch or an intake, with their edge turned in. The new shape `trace` is the
  skin inside an outline drawn on a flat view: a window, a lens, a shut line.
  The `coachwork` guide teaches all three.
- Finishes `plate` and `nickel` are metal, by measured numbers, and mirror what is
  round them. `chrome` stays the grey gloss it was, and assess says so.
- **A prompt for warp.** `doc/vehicle-assembly-prompts.md` is now short enough
  for a small model: which shape for what, how thin a part may be, how to make it
  touch, what each refusal means, and an example that draws.
- A key that a part's shape does not read is refused, with what to use, where it
  was dropped without a word: `subtract` on a body, `start-radius` on a sweep.
- The Porsche 959 is in the library.
- The Shelby Daytona coupe of 1964 is in the library.
- The Bentley "Old Number One" special of 1948 is in the library.
- Two checks of an open car. `rod-gaping` names a pipe or a ring made of
  straight beams whose joints open more than 2 mm, and `lining-through` a
  cockpit's tub that comes out through the skin round it.
- Assess names a part that lies exactly on another (`part-twice`): a copy that
  came back to the first, or a part on the middle line mirrored onto itself.
- `part-buried` lets off what stands in an open tub, as pedals do, and
  `daylight` a windscreen made of rails.
- `daylight` tells of one cause once, and prints the arch walls to paste. It
  says so when an arch was cut out through the top of the wing, and
  `body-swallowed` names a part that comes up through a body's top.
- `part-faceted` lets off the edge of a pane or a cut, under 6 mm thick
  between two corners, and the corners of a square part. A rail's strips and
  a wing's are named as before.
- Two checks of a car made from its lines. `daylight` names a hole that can
  be seen right through, as over a tyre in its arch, and `nose-flat` a nose
  that ends in a board. Each gives the numbers that mend it.
- The Wolseley Hornet Special of 1932 is in the library, with the Swallow
  two-seater body. The body's parts are apart from the chassis, engine and
  wheels, so that another body can go on. It has a three-piece screen and a
  locker in the tail; the variant `outside-spare` stands a fifth wheel there.
- The roundness check no longer asks whether a flat floor with tight corners
  was meant to be round.
- Two checks more on every vehicle. `part-askew` names a round part that
  leans across another on the same hub, and `opening-torn` a splinter left
  standing where openings were cut. Each says what to write instead.
- **Rockets have engines.** One rocket-engine shape (bell, cooling tubes,
  chamber, pump, ducts) is built into the Saturn V, Saturn IB, SLS, the
  Apollo and Soyuz service modules and the X-1 and X-15 exhibit engines.
  Each nozzle of a launcher is a thing named `nozzle <engine> <n>`.
- Stacks in `stacks.yaml` may wear fittings: fins, fairings, skirts, ribs,
  paint patterns, ducts, a tank cluster, an escape tower, thrusters, windows.
- New mechanism solids `bell` and `bell-jacket`.
The ship's company: two miniature pinschers and two kea.

- **Dogs** (`canid`): `miniature-pinscher-black` and `miniature-pinscher-red`,
  with a coat of real strands. They stand, watch, sit and step, and sleep
  (`curled`, `curled-left`, `dozing`) with their eyes shut. Another dog of a breed is a short
  row.
- **Kea** (`bird`): `kea`, an old cock, and `kea-young`. They also take the poses
  `curious` and `wing-open`, which shows what is under the wing.
- **`representation: far`** makes a dog or a kea light, for across a room.
- **Fur** (`bioforms/pelage`): a coat is numbers, brush strokes and whorls, and
  long hair is the same thing with other numbers. See `fur-swatch-short` and
  `fur-swatch-long`.
- **A bra** (`clothing`): `bra`, dropped on a floor, and `bra-on-side-table`, with
  a strap over the edge. Black silk with openwork lace.
- **Guides** `fur`, `canid` and `parrot` say how to write one.
- **Gas tubes** (`shape: gas-tube`): a long glass envelope whose gas gathers in
  bands, with an ember at the hot end and a wire wound round it. It lights
  nothing by itself; give the room lamps to carry its light.
- A gas tube may be bent the whole way over a room, and light the face it lies
  under (`wash`). The owner's cabin has one to a rib, hidden in a brass trough,
  with a transformer and a knife switch by the pillow.
- The owner's cabin has a flap in its door for a small dog.
- **Persian rugs**: a `rug` with a `medallion` has corners, a flowered field, a vine
  in its border, a woven band and tassels at its ends, and pile that is lower and
  paler where it is trodden.
- **Dogs' beds** (`shape: dog-bed`): a stuffed ring, low in front, round a cushion
  with a hollow in it, lined with fleece.
- Architeuthis' library is furnished: an oxblood lounger under a leaded lamp, a
  sofa round a corner, an ottoman that is a chest and a table, two rugs,
  and two beds for the dogs.
- A part can be cut off at the round of a hull it goes in through (`let-in`).
  Architeuthis' fin is, so that her library is open up into the sail.
- Thousands of books are a few hundred bindings, and a lemon tree's leaves some
  forty shapes, each held once. The library, with its furniture, is lighter for it.
- **Bent ply** (`shape: bent-ply`): a chair shell that shows every veneer at its
  edge, and a buttoned leather pad that follows its curve.
  `architeuthis-lounge-chair` is a lounger and its stool made of four, in black.
- **A lamp can have width**: `across`, in metres, on a lamp in a vehicle or a
  room. Its shadows go soft away from what casts them. The strength stays the
  whole lamp's.
- The sensor bay has 102,052 panels of four lights, bent-ply chairs, a brass shade
  over each, hooded lamps at the feet and gas light under the grating.
- **Ports** go through a plated hull (`ports`, on `shape: plated-hull`): a round
  hole in the plate, a doubler, a brass ring and a pane. Architeuthis has twelve,
  one for every port in her rooms, and `rooms.yaml` says where each room sits.
- **Glass over the top**: `glazed`, on a plated hull, makes a length of it glass from
  a sill on one side to the same on the other, with its bars. Architeuthis' bow glass
  now runs aft with no neck, over the command deck and the owner's cabin.
- **Glass down the sides**: `panes`, on a plated hull, are more lengths of it. One
  with a `crown` is glass down each side with plate over the top; one with `open`
  is a hole, for a room that goes up into a sail.
- **The inside of a sail** (`shape: sail-lining`): walls, ends and a deck with a
  hatch, that follow the sail's own sections.
- **Spiral stairs** (`shape: spiral-stair`): newel, treads, balusters and hand rail
  from a rise, a number of risers and a radius, with a landing half way and a hatch
  at the top. One that would hit a head is refused.
- Architeuthis' library is glass down both sides and goes up into the sail, with
  galleries, a ladder on a rail, 6,900 books and a spiral stair to a hatch.
- A turned part can be part of a turn (`arc`), and a trellis cage can have its top
  left off for some of its length (`open-top`).
- **Architeuthis' bow glass is furnished.** Below is the command deck: a desk of
  dials that light themselves, a wheel, nixie tubes, a reckoner and a chart
  table. Above is `architeuthis-forward-deck`, where one sits inside the sea:
  settees along the glass, a chair on a geared arm out past the rail, and two
  dogs' beds. The bare decks and the console are gone from both hulls. A room's
  `fittings` in `rooms.yaml` are the assemblies that go in it.
- **Dials** (`shape: dial`): one round gauge, with a word, a printed scale and a
  hand. **Rye** is a liquid a vessel can hold.
- `architeuthis-spiral-stair` joins her galley and her library, and
  `architeuthis-hold-water` is her fresh water, batteries and gas.
- The owner's cabin is the whole beam of her, under glass, with the bed in the middle. An open
  hallway leads aft to the library and a door forward to the command deck.
- Bent ply can have its grain up it: `upright`.
- The owner's cabin has a door: panelled, with a small port in it and a brass sill.
- **Quills** (`shape: porcupine-quills`): the outside of the sensor bay. Every panel
  within has a pair without: a great quill, and a lesser one that winds round it
  and lets go near the end. They carry the panel's own lamps, off its own table.
- **A thing lives where its kind path says.** The registry refuses one made from a
  file that is anywhere else under `manufacture`, and says where to move it. The
  files already out of place are in `registry/misplaced.list`, which only shrinks.
- **Paintings lie flat.** Paint on a `canvas` had piled up as deep as 118 mm and
  hid its own frame. It is now under 6 mm, with its ridges as they were.

## manufactory v0.2.4 22 dec 2026

The outside of Architeuthis, her command deck, and her captain.

- **Round things are round.** A `body`, `foil`, `tub` or `duct-loft` now
  curves through its sections without going past them, is cut so that no two
  faces turn more than about three degrees, and is shaded smooth, plates and
  all. A turn of 45 degrees, or a lone sharp one, stays an edge. Plate seams
  lie along the sides, and no longer catch the light in specks. Ducts, wheels,
  rotors and beams are shaded smooth, and tyres have rounded shoulders.
  - New keys: `faceted: true` on a part keeps its flats, `crease: [n]` keeps
    an edge at a section, and `as-authored: true` on a file builds it with
    straight lines as before (Architeuthis does).
  - `count:` on a body may now be 8 to 256.
- **Every vehicle and boat is checked for flats that show**
  (`manufacture.AssessVehicle`; `assess.RoundnessCriterion`, in the coachwork
  and seaworn suites). `SeawornOptions.Flat` and `Corner` are removed: the
  check measures against the part's own size.
- **A vehicle's parts are checked for showing.** `manufacture.AssessVehicle`
  and the coachwork suite name a part buried inside others, and a part or
  group attached to nothing (`assess.BuriedCriterion`,
  `assess.FloatingCriterion`, `assess.SolidPart`).
  - `manufacture.VehicleStations` gives a table of where each large part
    starts, ends and stands, and both edges of every foil.
  - The `facts` guide says to write those down before any coordinate.
- **Vehicles and boats are in the registry**, one entry each under
  `machines`, vehicles under `machines/vehicles` (the A-12 moved there from
  `machines/aircraft`), and each is one name with poses and variants
  (`Options.Pose`, `Options.Variant`, or `manufacture.PosedKind`). Engines
  now say which vehicles they power. A vehicle file may carry `poses:` and
  `variants:` overlays.
- **Where a vehicle departs from the real one on purpose, its file says so**:
  the stand-in engines and reactors, and what the real vessel had.
- **Removed kind names, with no aliases.** Write instead:
  - `b-1b`: `b-1`
  - `b-1r`: `b-1`, variant `r`, pose `swept` (the part
    `surfaces/swing-wing-swept` is now `surfaces/swing-wing`)
  - `f-14-swept`: `f-14`, pose `swept`
  - the vehicle `a-12`: the A-12 is one model, the display the registry
    files as `a-12` and scenes name as the jet display `a12-oxcart`
  - `alfa-hero`: `alfa`, variant `painted`; its water looks come from
    `BuoyantKind`, not `Floating`
  - `sampan-at-anchor`, `fishing-boat-at-anchor`, `ferry-at-anchor`: the
    boat, pose `at-anchor`
- **A part of a cluster or a roof can ask for a pose or variant** in its
  name: `alfa variant=painted`, `b-1 pose=swept variant=r`. `PartKind`
  reads such a name; a plain kind name is as before. The default cluster
  draw is unchanged.

- **Age and growth on any vehicle part.** `worn:` paints rust, verdigris,
  plates, rivets and the rings barnacles leave, or a planked timber deck;
  `groom:` grows barnacles, mussels and weed. New packages `weathering`,
  `groom` and `weldment`, which melts a cage of pipes into one welded skin.
- **New part shapes.** `screw`, a ship's propeller by pitch, area, skew and
  wear; `plated-hull`, a hull in sagging riveted plates that can carry a
  stapled scar.
- **Architeuthis** has her hull, cage, growth and screw, two Canadarms, and a
  command deck with a desk of gauges.
- **`lightrig`** gives lamps addresses and one table of how lit each is, so a
  porcupine wall can be driven by signals, by touch, or by another wall.
- **A captain.** `adult-human-male-captain` is grizzled and bearded, in a wool
  peacoat with anchor buttons and a scarf; `adult-human-male-grizzled` is the
  man without them, and `adult-human-male-peacoat` the coat on the male study.
- **`briar-pipe`**, a bent briar with two chased gold bands, half smoked.
- **`assess`** teaches all of these: `Guides` lists what each takes, and what
  is usual.

## manufactory v0.2.3 21 dec 2026

- **A nilgai bull (`bovids`).** `family: bovid, species: nilgai`, standing
  or watching, the first hoofed animal. A species is one row of
  `profiles.yaml`: its bones, the muscle on them, the markings of its coat,
  its hair, horns and ears, and its poses. The skin is meshed after the
  pose, and each point of it remembers where it rested, so the markings
  move with the animal.
- **`geometry.FieldMeshShared`** is `FieldMeshGrid` with the field sampled
  by several goroutines. The mesh is the same.

- **A shoebill (`birds`).** `species: shoebill`, standing, gliding, as
  bones or as an outline. It is drawn feather by feather, its head too. The
  bill is as deep as the head, keeled, and ends in a nail. It looks cross:
  the upper lids fall toward the bill and the mouth turns down.

- **A turkey vulture (`birds`).** `species: turkey-vulture`, standing,
  gliding, as bones or as an outline. It is the first bird drawn feather by
  feather: contour feathers follow the posed skin, shafts and barbs are
  painted, and the naked head has folds, a nostril and a hooked bill. The
  other birds are unchanged.

## manufactory v0.2.2 21 dec 2026

Instruments and their cluster, a submersible fleet, the Architeuthis hulls
and their sea life, afterburners by numbers, and tests that say what they
test. Built on scrith v0.2.3 and ninjafilm v0.2.2.

- **Instruments and the cluster (`cluster`, `manufacture`, `assess`).**
  - Added `cluster` with `signal`, `scale`, `joint`, `clock` and a scheme,
    then an instrument with its own lighting, openings and a chart (the lit
    strip of a map projector), `FluxCoupling`, `SightOptics` and `Interlock`
    with `ErrCluster` validation.
  - Gauges are written in a gadget profile: prints, a layout that sinks its
    parts behind a cut face plate, attitudes, and paints the profile mixes
    itself (titanium is a finish). A sunk solid that does not fit inside the
    case's well is refused.
  - Added a procedural gauge wall (habit, density, crowding) and a part
    colour override.
- **Assessment suites (`assess`).** Added the instrument suite with its
  prompt document, the hull suite (true chords and walls, looks by the
  pitch, knows a real hole), the openings criterion, and family suites.
- **Afterburners by numbers (`manufacture`).** Throttle, reach, cells and
  glow are numbers, and plumes move as gas.
- **Warp in recipes (`manufacture`).** Exposed Warp Slices 2 and 3, a handed
  warp wheel, Scrooge assemblies, YAML smooth-union, and a sculpted BNR32
  hero recipe.
- **Architeuthis and its sea (`manufacture`).**
  - Added `architeuthis-inner-hull` and `architeuthis-outer-hull` (a trellis
    exoskeleton, shrouded bow searchlight pods, a clear-glass finish), the
    `architeuthis-sensor-bay` interior and a porcupine-shell generator.
  - Added `porcupine-cell`, `porcupine-cell-exploded` and a 100k tessellated
    `porcupine-array` with a looping animation phase, on one shared builder.
  - Added a `pacific-herring` school, `seagrass-meadow`, reworked kelp
    (stipes, pneumatocysts, broad blades), barnacle colonies and an urchin
    reef.
- **Pure-YAML aircraft and silhouette pass (`manufacture/vehicles`).**
  - Added pure-YAML `a-12.yaml`, `d-21.yaml`, `b-1b.yaml`, `b-1r.yaml`, and
    `f-14-swept.yaml` (68° wing sweep).
  - Applied blind silhouette and mating fixes across the aircraft catalog,
    including `f-14` (trimmed pitot, removed fin-tip boxes/wingtip rails,
    widened canted twin fins, canted/raked intakes) and `b-1b`/`b-1r` (flush
    windscreen, slimmed SMCS vanes, taller fin, deeper nacelles, `f110`/`f119`
    power-unit bays).
  - The same pass reached `ah-1z` (nose TSS turret, chin 20mm cannon,
    stub-wing pylons/rocket pods/rails, IR exhausts), `747-8` (rounded
    radome, narrower airliner wing chord, unified tail colour), and
    `x-1`/`x-15` (reseated canopies).
- **Submersibles fleet and Warp-sculpted Triton (`manufacture/vehicles`).**
  - Added `akula.yaml` (Project 971), `typhoon.yaml` (Project 941 Akula,
    175 m × 23 m twin hull), `ohio.yaml`, `virginia.yaml`, `seawolf.yaml`,
    `oscar.yaml`, `skipjack.yaml`, `bowfin.yaml`, and `triton-36000-2.yaml`
    (*Limiting Factor* rebuilt from reference photos using a continuous
    `warp-profile` fairing and smooth CSG `subtract:` cuts).
- **Ducts, glass transmission, and shared plumes (`manufacture`).**
  - Extended `vehicle_duct.go` to support true elliptical/circular cross-sections
    and optional roll cant angles (`cantDeg`) mirrored across left/right.
  - Upgraded `showcaseGlass` in `vehicle_geometry.go` to transmissive acrylic
    dielectric (`Through: 0.92, Index: 1.49, Gloss: 0.95`).
  - Exported `AfterburnerPlume` in `jet_exhaust.go` for reuse across aircraft
    and engine displays.
- **Test hygiene, `-short` speedups, and `test-schema` v1 rollout.**
  - Replaced the fragile wall-clock child-process timeout in
    `a_00_bounded_assembly_contracts_test.go` with `assess.EvalAssemblyHealth`.
  - Refactored the top 20 slowest tests in `manufacture` with doc-headers,
    paired anti-tests, and synthetic/`-short` checks (cutting full package
    runtime under `-short` from `13m48s` to `6m13s`).
  - Rolled out `// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1`
    and `ft:*` metadata across **601 / 604** test files (**3,805 / 3,812**
    functions).
  - Moved the eight heaviest tests in `manufacture`, and the looks of the 47
    kinds that are heavy to make, behind the `slow` build tag; `game run
    check-slow-manufacture` runs them. The project's test limit is 30
    minutes (`timeout 30m`).
  - Brought tests level with the code they test: `showcaseBuild`'s field,
    ten fishes in the books, today's kelp figures, a family for
    `seagrass-meadow`, true bounds for the trellis cage and the exploded
    porcupine cell, and unpowered vessels that stage no installation.
  - Regenerated `registry/names_gen.go` from `names.list`.
- **Dependencies.** scrith v0.2.3 and ninjafilm v0.2.2.
