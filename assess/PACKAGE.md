# assess

Package `assess` provides reusable family acceptance suites built directly on
the shared `github.com/slayer-engine/scrith/assess` primitives.

All Manufactory object families — vehicles (`VehicleCoachworkSuite`),
turbomachinery (`TurbomachinerySuite`), rigs (`RigSuite`, consumed by
`assets/rigs`), and general mechanical, propulsion, aircraft, and bioform
assemblies (`MechanicalSuite`) — emit `scrith/assess.Report` and `Finding`.

Mechanical fit checks from `gadgets/assembly` (`FitReport`) and print
readiness checks from `scrith/printcheck` compose into the same suites with
zero parallel reporting types.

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
