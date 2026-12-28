# cluster/signal

rg search terms: signal, value over time, ramp, table, lag, wobble,
attitude, pitch, roll, heading, damped needle

**What it is.** Numbers that change with time. `Signal` is asked what
it is at a time. `Const`, `Ramp`, `Table`, `Map`, `Sum`, `Wobble` and
`Lag` are the kinds, and `Attitude` is a craft's pitch, roll and
heading.

**Where it sits.** Used by `cluster/joint` and `cluster/clock`, and
able to drive ninjafilm's displays, whose `Value` it satisfies. It
leans on scrith's `maths/noise` for the wobble. Not to be confused with
`scrith/scene/assembly.Drive`, a clock that turns at a constant rate.

**Start reading at.** `signal.go`, the only source file.

**Notes.** Every signal answers from the time asked alone. A lag is
stepped afresh from its start each time, so no state is kept.
