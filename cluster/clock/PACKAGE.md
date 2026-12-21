# cluster/clock

rg search terms: clock, hands, hours, minutes, seconds, digital, day,
weekday, month, timer, stopwatch, scene time

**What it is.** A clock as signals. A `Clock` starts at a given moment
and runs at a rate against the scene's time. Its hands, digits, date
and stopwatch are each a signal.

**Where it sits.** Used with `cluster/joint` for hands and with
ninjafilm's displays for digits. It leans on `cluster/signal`. Not to
be confused with the world's clock, which nothing here reads.

**Start reading at.** `clock.go`, the only source file.
