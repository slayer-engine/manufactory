# bioforms/hair

rg search terms: hair, groom, follicle, strand, scalp, pelage, body hair, guide hairs, clumps, wisp field, tangent field, hairline, shaft taper, SurfaceGuides, PinSurface, AtLeast, Thinned, sparkle

**What it is.** Grows hair geometry from an indexed rest surface. Each
follicle stays on its triangle when the surface is posed, so `Groom.At`
returns hair parts for any posed copy of the skin.

A `Layer` says
material, candidate density and a profile of the skin (face groups or
rest-space landmarks to feather a hairline). Guides, waves, tails,
clumps and wisps shape the strands.

`Sleek` leans a strand's shading toward the
skin's, so that a tight coat shines as one surface and does not speckle; at
nought each strand is shaded as the thread it is.

`Surface.Along` takes a strand's places from whoever has worked them out, and
`Layer.Tones` with `Strand.Tint` changes its colour along it: each tone is a
thing of its own, in a plain material.

`Groom.AtLeast` is `At` with no hair thinner than a width: give it about the
width of a pixel at the hair. Thinner hairs slip between the rays and sparkle as
they move. Fewer are wide, the rest next to nothing, and they cover the same; each
goes by a number of its own, so none appears at once as the camera comes nearer.

Only the widths change, never which hairs there are, so the triangles are the same
in every frame. `Groom.Thinned` leaves out, once, the hairs that never show: give
it the least width of the whole shot.

**Where it sits.** Imported by `manufacture`, the primates package and
`bioforms/barber`, which knows haircuts; this package knows none.
It leans on `manufactory/manufacture/geometry`, `maths`, `scrith/maths/noise`, `mesh` and
`scrith/scene/thing`. Not to be confused with `scrith/materials/fibre`, which is the
light scattering of one shaft; this package makes the geometry.

**Start reading at.** `README.md` beside it for use; `groom.go` for
`New` and `Groom`; `guide.go` and `surface_guides.go` for guides.

**Notes.** The largest of the bioform packages (about 1,700 lines).
