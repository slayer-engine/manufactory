# cluster/scale

rg search terms: scale, dial, ticks, numerals, band, red line, travel,
stops, wrapping hand, face artwork

**What it is.** How a gauge reads a number. A `Scale` puts a value at
an angle or a length, says which colour band it is in, lists its ticks,
and draws itself as artwork with `Face`.

**Where it sits.** Used by `cluster/joint`. It leans on ninjafilm's
`display/artwork` for marks. Not to be confused with `cluster/signal`,
which is the number; a scale knows nothing of time.

**Start reading at.** `scale.go` for the reading; `face.go` for the artwork.

**Notes.** A scale may run evenly, in straight pieces between stops, or
wrap for a hand that goes round and round.
