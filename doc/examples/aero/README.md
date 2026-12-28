# Lifting surfaces and underfloors

Each file is a complete vehicle profile. Pass its path and bytes to
`manufacture.ReadVehicleProfile`, then build it with `manufacture.Make`.
To fit the part to a vehicle, copy its entry into the vehicle's `parts`
and use the usual mount, placement and finish fields.

## Draw a section

A five-number `foil` keeps its rounded section. To use the turbine
blade's bowed section instead, give every station seven numbers.

```yaml
shape: foil
sections:
  - [0, 0, -0.25, 1, 0.12, 0.04, 4]
  - [2, 0.2, 0.3, 0.5, 0.05, 0.01, -1]
```

| Position | Meaning |
| --- | --- |
| 1 | Spanwise location along local x in metres, strictly increasing |
| 2 | Height along y before rotation, in metres |
| 3 | Leading edge along z before rotation, in metres |
| 4 | Chord in metres from the nose towards positive z |
| 5 | Thickness in metres, positive and no greater than chord |
| 6 | Signed peak camber divided by chord, from −0.2 to 0.2 |
| 7 | Incidence in degrees about the quarter chord, from −90 to 90 |

Positive camber bows the centre line up. Positive incidence lifts the nose.
The example starts with a 40 mm bow and turns five degrees towards the tip.
Use 2 to 48 rows. The seven-number form has a closed trailing edge and
does not take `panels`. Set `faceted: true` for straight spans between rows.

## Choose a profile

- [Wing](wing.yaml) mirrors one tapered half with sweep, dihedral and washout.
- [Hydrofoil](hydrofoil.yaml) joins a submerged foil and an upright strut.
- [Lifting body](lifting-body.yaml) carries a thick middle across the centreline.
- [Spoiler](spoiler.yaml) uses negative camber and incidence above two pedestals.
- [Venturi](venturi.yaml) uses a Warp Coons shell above the road at y = 0.
  The 700 mm wide passage narrows from 160 mm to 70 mm high, stays level
  for a metre, then opens to 210 mm. Each fence ends 20 mm above the road.

The tunnel has no built-in road. Keep the ground plane separate when changing
ride height. The roof is the passage boundary. Its 12 mm of material grows
away from the road. A closed pipe or intake can use `duct-loft` instead.

These profiles specify geometry. They do not predict forces, pressure or
stall. Glasspack's straight duct solver requires a constant section.
Scrith's periodic flow grid has no vehicle or moving road boundary here.
