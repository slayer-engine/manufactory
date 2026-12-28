# manufacture/animals/vertebrates/dinosaurs/theropods/birds

rg search terms: bird, birds.yaml, plumage, feathers, covert, wing fold, Standing, Specimen, bird skeleton, bird poses, bird profile book, Embedded

**What it is.** Profile-driven birds built from a shared skeleton and
plumage. The embedded `birds.yaml` rows are named by common name
(black-faced, little grey, Pacific yellow-legged, white, great
white-tailed, turkey vulture, shoebill and others). A `Book` is read with `Read`; a `Specimen`
is built from a row and a pose (`Standing` and others), with body,
limbs, outline and feathers each in their own file.

**Dressed birds.** A row with a `contour` figure is drawn close. Its
feathers are laid one by one on the posed skin (`bird_hide.go`,
`bird_dress.go`), its folded wing is a shell of coverts (`bird_fold.go`),
and its head is one of three.

- The turkey vulture's is naked, with a hooked bill (`bird_bare_head.go`).
- The shoebill's is feathered, with a `shoe` bill and a lid that scowls
  (`bird_shoe_head.go`).
- A parrot's runs on from its back in one hide (`bird_parrot_skin.go`), with a
  `sickle` bill in a bare cere (`bird_parrot_head.go`).

A row without the figure is unchanged.

**Parrots.** A row whose plan is `parrot` is one (`bird_parrot.go`). It
has two toes behind (`bird_parrot_foot.go`), every feather edged and lined with
dark (`bird_vane_mark.go`), and a shut wing that is one hide with its flight
feathers laid on it (`bird_parrot_wing.go`). It alone takes the stances
`Curious` and `WingOpened`; the second shows what is under its wing. `kea` is an
old cock, `kea-young` a hen in her first year.

**Across a room.** `Specimen.Far` is a dressed bird of the same feathers in the
same places, each cut coarser: a kea is 275,000 triangles and not 1,140,000. A
bird without the figure is light already, and refuses.

A near relation of the kea, a kaka, is a new row: colours, the bill's length,
depth and turn, rims, bars and the size of its feathers. A macaw or a kakapo is
more than a row. These are still the kea's, and want moving to the row first:
the skull (`birdParrotSkull`), the smudge at the ear, the shut wing's outline
and its counts (`birdParrotShut`, `shutRows`), the short square tail, and the
bars under every flight feather (`parrotFlight`).

A new hide whose rings double back, or run the other way round, wants
`wound()`: `newBirdHide` alone takes the way out from each ring's middle, and is
kept so because the settled birds were laid by it.

**Where it sits.** Imported by `manufacture` (`bird_kind.go`,
`bird_profiles.go`). It leans on `manufactory/bioforms/skeleton`,
`manufactory/manufacture/branching`, `geometry`, `profilecheck`, `maths`, `mesh`
and `scrith/scene/thing`.

**Start reading at.** `bird_kind.go` for `Specimen`; `bird_profiles.go`
for `Book`; `bird_bones.go` for the skeleton.

**Notes.** Nested under `theropods` but does not import it. Its files
carry a `bird_` prefix that repeats the package name.
