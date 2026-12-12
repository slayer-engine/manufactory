# Human studies

[The manufactory's catalogue](README.md)

The human figures are not pictured in this edition: they are being rebuilt as voxel models, and their pictures will come with that work. What follows is what the figures are made from today.

A scene asks for a figure by kind and may adjust it through a recipe's `human` controls. Each control is a number in the range below; lengths are in metres, and the dimensionless ones scale the reference figure, where 1 is the reference.

```yaml
recipes:
  specimen:
    kind: adult-human-neutral
    human:
      stature: 1.70
      proportions: {shoulder-breadth: 1.03}
```

## The controls

- `stature`: 1.45 to 2.05
- `leg-length`: 0.9 to 1.1

**chest**

- `common`: the controls for each side, below
- `left`: the controls for each side, below
- `right`: the controls for each side, below

**ears**

- `asymmetry`: -0.035 to 0.035
- `back-tilt`: 0.14 to 0.32
- `height`: 0.058 to 0.071
- `projection`: 0.013 to 0.024
- `width`: 0.03 to 0.039

**pelvis**

- `asymmetry`: -0.25 to 0.25
- `inner-fullness`: 0.65 to 1.5
- `outer-fullness`: 0.72 to 1.32

**proportions**

- `arm-drop`: 0.88 to 1.12
- `arm-girth`: 0.88 to 1.16
- `cranial-breadth`: 0.93 to 1.1
- `hip-breadth`: 0.94 to 1.12
- `leg-girth`: 0.9 to 1.13
- `mandibular-breadth`: 0.9 to 1.12
- `nasal-breadth`: 0.88 to 1.15
- `nasal-projection`: 0.83 to 1.16
- `shoulder-breadth`: 0.91 to 1.1

**skin**

- `gold`: -1 to 1
- `melanin`: 0 to 1
- `olive`: -1 to 1
- `red`: -1 to 1
- `vascular`: 0 to 1

**torso**

- `age-years`: 20 to 80
- `compliance`: 0 to 1
- `depth`: 0.78 to 1.3
- `gravity`: 0 to 1
- `width`: 0.8 to 1.22

**chest, each side**

- `areola-outward`: -0.015 to 0.015
- `areola-radius`: 0.01 to 0.03
- `areola-up`: -0.035 to 0.035
- `height`: -0.02 to 0.02
- `lower-fullness`: -1 to 1
- `lower-pole-length`: -1 to 1
- `papilla-outward-tilt`: -0.44 to 0.44
- `papilla-projection`: 0.001 to 0.009
- `papilla-radius`: 0.002 to 0.008
- `papilla-up-tilt`: -0.44 to 0.44
- `projection`: 0 to 0.103
- `root-outward`: -0.024 to 0.024
- `upper-fullness`: -1 to 1
- `width`: 0.055 to 0.11
- `without-areola`

## The studies

- **adult-human-neutral**: A neutral standing adult human with a short scalp groom.
- **adult-human-reaching**: The standing reference reaching with its left arm.
- **adult-human-reach-clip**: The opening pose of a timed left-arm reach.
- **adult-human-male-study**: A standing adult reference with male external forms and cropped scalp fibres.
- **adult-human-details**: The neutral adult with an ungroomed scalp and procedural skin marks.
- **adult-human-cheek-scar**: The bare-scalp adult with healed scratches on the left cheek.
- **adult-human-thin-skin**: The ungroomed adult with a layered thin-tissue material.
- **adult-human-auricle**: The bare-scalp adult with folded outer ears.
- **adult-human-auricle-thin-skin**: The folded-ear study with layered thin-tissue transmission.
- **adult-human-wider-stance**: The ungroomed adult with both thighs turned outward.
- **adult-human-groom-fibre**: The adult reference with short individual scalp fibres.
- **adult-human-groom-medium**: The adult reference with a medium-length parted fibre groom.
- **adult-human-groom-medium-layered**: The medium fibre groom with extra lift at the crown.
- **adult-human-groom-medium-field**: The medium fibre groom guided by the scalp-surface direction field.
- **adult-human-groom-medium-field-wisps**: The medium scalp-field groom with shared wisp shapes.
- **adult-human-body-hair**: The bare-scalp adult with added arm and leg fibres.
- **adult-human-facial-hair**: The bare-scalp adult with individual eyebrow and eyelash fibres.
- **adult-human-vellus-study**: The bare-scalp adult with fine cheek, finger and toe hair.
- **adult-human-iris-brown**: The bare-scalp adult with procedurally patterned brown irises.
- **adult-human-iris-hazel**: The bare-scalp adult with procedurally patterned hazel irises.
- **adult-human-iris-blue**: The bare-scalp adult with procedurally patterned blue irises.
- **adult-chest-study-broad**: A neutral adult skin mesh with broader, shallower chest forms.
- **adult-chest-study-long**: A neutral adult skin mesh with longer lower chest contours.
- **adult-chest-study-asymmetric**: A neutral adult skin mesh with strongly asymmetric chest forms.
- **adult-chest-light-low-contrast**: Low local chest pigmentation contrast on the light skin tone.
- **adult-chest-light-high-contrast**: High local chest pigmentation contrast on the light skin tone.
- **adult-chest-light-high-chroma**: High local chest pigmentation contrast with altered chroma on the light skin tone.
- **adult-chest-medium-low-contrast**: Low local chest pigmentation contrast on the medium skin tone.
- **adult-chest-medium-high-contrast**: High local chest pigmentation contrast on the medium skin tone.
- **adult-chest-medium-high-chroma**: High local chest pigmentation contrast with altered chroma on the medium skin tone.
- **adult-chest-dark-low-contrast**: Low local chest pigmentation contrast on the dark skin tone.
- **adult-chest-dark-high-contrast**: High local chest pigmentation contrast on the dark skin tone.
- **adult-chest-dark-high-chroma**: High local chest pigmentation contrast with altered chroma on the dark skin tone.
