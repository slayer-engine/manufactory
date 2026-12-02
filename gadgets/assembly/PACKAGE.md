# gadgets/assembly

rg search terms: mechanism, solved mechanism, rigid, attachment, pin,
cylinder role, fit report, FitIssue, local frame, pose, assembly check

**What it is.** Verifies solved mechanisms in their local frame. It
holds the types for attachments, cylinders (with a role such as `Pin`),
a `FitReport` made of `FitIssue`s, and `Rigid`, which tests that a frame
is rigid. It checks fit; it does not make geometry.

**Where it sits.** Used by `manufacture` and `vaults/gadget`. It leans
only on `maths`. Not to be confused with `manufacture`, which builds the
parts it checks.

**Start reading at.** `assembly.go` for the types; `fit.go` for fit
checks; `pose.go`.

**Lamps.** A part with a `solid` may carry `lamp: {kelvin, watts}`: a
black body at that heat giving that power every way from the part's
middle, one light for each repeat. The part wears glowing glass in place
of its finish; a lamp on or under a joint is refused.

```yaml
- {id: bulb, at: [0.4, 2.06, 0], rotate-deg: [-90, 0, 0],
   repeat: {count: 6, step: [0.4, 0, 0]}, lamp: {kelvin: 2200, watts: 40},
   solid: {kind: bulb, finish: brass, radius: 0.032, length: 0.14}}
```

`bulb {radius, length}` is a glass globe drawn out to its neck along
local z, the tip at nought: an Edison bulb's shape.
