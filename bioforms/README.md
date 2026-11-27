# Bioform paint and tissue

CPU textures on a Slayer mesh can use rest-space coordinates that the
mesh interpolates at posed hits. Give each corner its corresponding rest
point with `mesh.NewWithRestPoints`, or supply a `bioforms/assembly.Part`
with `Rest` and optional `Paint` coordinates. Use the same chart for
paint created separately from the mesh. Metal currently refuses painted
meshes carrying rest points.

`pigment.NewPaint` takes an ordered list of layers in that chart.
`pigment.Spots` gives seeded freckles. `NewPatch` gives a shallow
ellipsoid for a blemish. `NewStroke` makes lines for scars and tattoo
outlines. Combine strokes for a design or supply a custom `Mask` for a
filled shape or an anatomy-specific region. Keep custom masks read-only
during rendering. Layer colours are linear RGB. Freckles and tattoos
filter reflectance, while scars and blemishes mix their own diffuse
reflectance into it. The marks change colour. Surface relief for scars
still needs geometry.

Apply the paint to an existing texture's colour using `Paint.At` and
forward the footprint if the texture implements `texture.Footprinted`.
`primates.Adult().WithPaint(paint)` connects the stack to the existing
native torso material, including its public manufacture path. An empty
stack preserves the unmarked texture. Strokes and patches soften under
a wider footprint. The seeded spot field is sampled at a point.

`diffusion.SurfaceDelta` accepts a posed indexed mesh and unit-albedo
diffuse lighting at each vertex. It computes the change from a truncated
RGB Gaussian on mesh edges, weighted by triangle area. The caller blends
that change back using local reflectance and the dermal share. The torso
study supplies its lighting and poses to this interface. Disconnected
mesh sheets cannot exchange light. Edge distance approximates surface
distance, so widths below local vertex spacing are under-resolved.
The profile is an approximation to lateral subsurface transport. It
does not include through-thickness transport, layered spectral transport
or a general lamp and sky integration in the main renderer.
