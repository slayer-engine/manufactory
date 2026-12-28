# manufacture/animals/vertebrates/mammals/bovids

rg search terms: bovid, antelope, nilgai, hoof, horn, muscle, flesh, coat,
mane, profiles.yaml, Standing, Specimen, Embedded

**What it is.** Antelopes. A species is one row of `profiles.yaml`: bones,
the muscle laid on them, the coat's markings, hair, horns, ears and poses.
`Read` checks a book, `Book.New` picks a species and a pose, and
`Specimen.Build` makes it standing on the ground at nought.

**How it is made.** The skeleton is posed, each muscle is carried by its
bone, and the muscles melt into one field that is meshed into the skin.
Each corner of the skin keeps its place at rest, and the coat is painted
by that.

**Where it sits.** Imported by `manufacture` (`bovid_profiles.go`). It
leans on `bioforms/skeleton`, `manufacture/geometry` and `profilecheck`.

**Start reading at.** `profiles.yaml`, then `flesh.go`.

**Notes.** The coat is colour only; it has no short hair. `canids` has one, from
`bioforms/pelage`. Metal draws a coat painted by rest places.
