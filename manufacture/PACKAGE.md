# manufacture

rg search terms: manufactory, kind, KindNames, KindNamed, Make, seed, ExtentOf, row of numbers, span, Complexities, Building, SpacecraftFrom, boats, observatory, city, pterosaur, maturity, embedded profile book

**What it is.** The manufactory: it makes objects from a kind and a
seed. A kind is a row of numbers with ranges; the seed picks every
number the row leaves open. `KindNames` lists the kinds, `Make` builds
one, `ExtentOf` boxes it without building. It holds hundreds of kinds:
boats, observatories, spacecraft, cities, retail, pterosaurs, owls,
plants, animals and more. Animals and plants delegate to the
subpackages below, which hold the profile books.

**Where it sits.** Called by `session` (44 files), `set` (28),
`cmd/catalogue`, `job`, `gpu` and `scene/named`. It leans on about 50
slayer packages: the `manufacture/*` subpackages, `bioforms/*`,
`materials`, `geom`, `maths` and `scene/*`. Not to be confused with
`set`, which reads the scene file and names a kind, or `session`.

**Start reading at.** `offered.go` for the public surface; `kinds.go`
for the row types and ranges; `maturity.go` for what each kind is made
of; `building.md` for the shared component vocabulary.

**Notes.** About 82,000 lines in 633 files (35,000 lines are tests)
in one package; the file-name prefix is the only grouping
(city, pterosaur, spacecraft, ground, boat, retail and others).
Several families are split across this package and a subpackage:
bird, kelp, coral, cactus, fish, seal, whale and conifer kinds are
here and their profile books are in subpackages. `kinds.go` says the
numbers in the rows are fiction unless a row says otherwise.
