# manufacture/animals/vertebrates/reptiles/pterosaurs

rg search terms: pterosaur, hatzegopteryx, azhdarchid, Lofted, Build, wingbeat, membrane, gape, cage, wing rig, NewCage, NewComposite, NewDensity, NewSoaring, CageDeform, density study, soaring

**What it is.** Every pterosaur slayer makes, in two lines of work.
`Lofted` is the made-of-parts kind: skull and hinged jaw, a lofted trunk
and neck, bones and joints along the wing chain, hind limbs and pleating
membrane; `Lofted.Build` gives it as `thing.Thing` parts at a phase of
the wingbeat, standing or flying, with a gape. Its proportions are
authored hypotheses, marked in `proportions.go`. The earlier
cage-and-wing studies sit beside it: `NewCage` builds the cage body,
legs, wings and membrane at a fold and time, and `NewComposite`,
`NewDensity` and `NewSoaring` return other posed studies. The studies
take their numbers from `reptiles.Profile`.

**Where it sits.** Imported by `manufacture` (`reptile_profiles.go`,
`hatz_density_study.go`). It leans on `reptiles`,
`manufacture/geometry`, `maths`, `mesh`, `scene/shape`,
`scene/texture` and `scene/thing`.

**Start reading at.** `kind.go` for `Lofted`; `wing.go` and
`membrane.go` for the wing; `cage.go` for the studies' rig.

**Notes.** The design of the lofted kind is in
`doc/bioforms/hatz-next/02-plan.md`.
