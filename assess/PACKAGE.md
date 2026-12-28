# assess

Assess is the tale of what went wrong, as instructions for another author.

Package `assess` provides reusable family acceptance suites built directly on
the shared `github.com/slayer-engine/scrith/assess` primitives.

All Manufactory object families — vehicles (`VehicleCoachworkSuite`),
turbomachinery (`TurbomachinerySuite`), rigs (`RigSuite`, consumed by
`assets/rigs`), and general mechanical, propulsion, aircraft, and bioform
assemblies (`MechanicalSuite`) — emit `scrith/assess.Report` and `Finding`.

Mechanical fit checks from `scrith/scene/assembly` (`FitReport`) and print
readiness checks from `scrith/printcheck` compose into the same suites with
zero parallel reporting types.

## Roundness

`RoundnessCriterion`, part of the vehicle coachwork and seaworn suites,
reads a part's triangles and finds turns that go on, one after another, the
same way: a curve cut coarsely. One lone turn is a crease. Turns of 45
degrees and more are meant, and 30 to 45 are asked about. Smooth shading is
read from the corner normals, leaving out a corner a cap or crease also
meets.

Under that the part is supposed to be round, and it is a finding when the
flats can be seen: faces shaded flat that turn past about 4 degrees, or an
outline missing the curve by more than 1/500 of the part's size. The hint
names the sides or sections to use, or `faceted: true`. The `round` guide
says the keys.

## Parts that show

`BuriedCriterion` and `FloatingCriterion` (both together:
`ShowingCriterion`, part of the vehicle coachwork suite) read parts whose
`Value` is a `SolidPart`: closed triangles, or a shape with a distance.

A part is buried when under a tenth of its skin is outside every other
part. It is floating when it, with all it touches, stands off the biggest
group by more than 1/500 of the model's length, and more than 1 cm. Copies
of one name with one trouble are one finding.

`TwiceCriterion`, which is part of `ShowingCriterion`, names a part whose whole
skin lies on another's to within 0.1 mm: the same thing drawn twice.

Not complained about, each for a reason:

- what is behind glass, and glass itself hides nothing;
- what is made to be inside (`Meant`: power units and bay guests);
- an open tub, and what stands in it, on mounts that are not drawn;
- what is seen into through an opening (`Open`, a body's `fit-opening`);
- what is clear in a ring's hollow, or sits on its axis (`Filled`): a fan,
  a spike or a recess is looked at down the duct.

## Ways through

`WaysThrough` takes a vessel's spaces, the doors and stairs between them, and
her rooms' parts where they stand. A door must have the space it names behind
it (`way-nowhere`), nothing solid may stand in it but its own leaf
(`way-walled`), it is on the sole (`way-step`), and every room that is built
can be walked to (`room-shut-in`).

A vessel is many files, so no check of one file can say this. The table is
written by hand; `submarines/architeuthis/ways.yaml` is the example.

## Stowage

`StowedInto` asks whether a whole model set down in another goes through any of
its parts (`stowed-into`): a car in a garage, by its straps, its tray and the
columns. A thing touches the deck it stands on and is not in it.

## Beams

`BeamsBegin` takes beams of light, the lenses, and what is round them. A beam
begins at a lens (`beam-adrift`) and gets away from its housing
(`beam-blocked`). The sea scatters a scene's own spots only, so a ship's beams are
a table beside her, `submarines/architeuthis/beams.yaml`, copied to the scene.

## Stations

`Stations` measures any such subject into a `StationTable`: length, width,
height, and for each large part and every foil where it starts and ends
from the nose, how high it stands, and both edges of a foil.
`manufacture.VehicleStations` gives it for a vehicle. The `facts` guide
says to write those facts first and read the table after.

## Families

The criteria are not about vehicles, and any family may give `SolidPart`s.
Today `manufacture.AssessVehicle` does, for vehicle files; boats made in
code have matters and no parts, so they are not checked (the table still
reads them). Engines and buildings are not given to it: an engine's parts
are mostly meant to be inside and none is marked so, and a building's
components have no names to report.

## Instrument suite

`InstrumentSubject` makes a `cluster.Instrument` into a subject: its parts are
named `case`, `face-0`, and each needle, card, tape, counter, board, horizon
and readout by its name, with an inset's parts under `cluster.PartID`, and
their bounds are the boxes they cover on the face, in metres. It is an
`ErrInstrument` when the instrument does not validate.

`InstrumentSuite` (family `instrument`) runs nine criteria over such a
subject: numerals, ticks, strokes, the dial's reach, needles' lengths,
needles' travel, parts' places, readouts and contrast.

Each finding carries a
code (`CodeNumeralSmall` and the others), a severity, the part's path, a
measurement worked in millimetres against its limit, a message and a hint
naming the field to change. `InstrumentOptions` sets the limits, and the span
of time and the `cluster.Bound` that the travel and readout criteria look
across. Assessment is help and not a gate: a finding is not a failure.

`doc/instrument-prompts.md` is the prompt for an agent that makes gauges.
