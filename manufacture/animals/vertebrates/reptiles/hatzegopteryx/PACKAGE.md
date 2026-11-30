# manufacture/animals/vertebrates/reptiles/hatzegopteryx

rg search terms: hatzegopteryx, pterosaur, azhdarchid, cage, wing rig, membrane, NewCage, NewComposite, NewDensity, NewSoaring, CageDeform, density study, soaring

**What it is.** The articulated cage-and-wing study of Hatzegopteryx.
`NewCage` builds the cage body, legs, wings and membrane at a fold and
time; `NewComposite`, `NewDensity` (a density study) and `NewSoaring`
return other posed studies as `thing.Thing` parts. Profile numbers come
from `reptiles.Profile`.

**Where it sits.** Imported by `manufacture`. It leans
on `reptiles`, `manufacture/geometry`, `maths`, `mesh`, `scene/shape`
and `scene/thing`. Not to be confused with the `pterosaur_*` files in
`manufacture`, which hold a different, profile-driven pterosaur kind.

**Start reading at.** `cage.go` for the rig; `composite.go`;
`soaring.go`.

**Notes.** In `manufacture`, only `hatz_density_study.go` and
`reptile_profiles.go` import it; the other `hatz_*` files do not.
