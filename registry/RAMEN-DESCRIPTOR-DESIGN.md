# Registry control discovery

Manufactory's registry owns names, kind paths and selected facts. Its Options
struct collects constructor inputs, while the animal and plant books make the
family-specific decisions. Slayer's set constructor describes separate
placement inputs.

Ramen currently maintains a second family-to-options table,
including defaults and value lists. It cannot establish that internal geometry
and material parameters are all exposed, nor that its per-family lists remain
correct when a book changes.

An upstream seam should attach a read-only descriptor to each registry Entry.
Each control needs a stable key, type, description, unit and availability.
Optional bounds, choices and defaults must distinguish unknown from zero and
empty. A structured value should preserve authored or measured provenance.

Constructor validation remains with the existing maker. Descriptor values
must come from the same family book or declaration used by that maker.
Placement inputs stay in the scene layer. A composed assembly can publish its
own controls without claiming that its underlying display has the same ones.

Introduce this family by family, beginning with whale controls. First extract
the existing accepted poses and representations and their constraints from
the whale book and maker.

Return immutable copies and add independent tests
that compare advertised values to actual construction and reject unsupported
combinations. Add an explicit incomplete status for unreported parameters.

Then move Ramen's corresponding projection to these descriptors, preserving
the JSON interface. Expand coverage to other families, version the contract,
and independently audit profile fields, material settings and generated
geometry parameters. A coverage inventory must record fields that are fixed,
derived, unsupported or configurable rather than assuming every struct
field is a valid artistic control.

The descriptor's exact public types and ownership of composed assets need the
supervisor's decision. Implementing a generic registry contract before
checking each book would create a second source of truth. No such contract is
introduced by this design.
