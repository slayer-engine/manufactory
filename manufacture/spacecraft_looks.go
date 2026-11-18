package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// spacecraftLooks uses authored display colours, not optical constants.
// Webb's mirrors and sunshield are then made over from its surfaces file,
// which names real metals; see webbSurfaces.
func spacecraftLooks(design string) looks {
	mirror := maths.Grey(spacecraftValue("white"))
	if design == "webb" {
		mirror = maths.RGB(spacecraftValue("gold-red"),
			spacecraftValue("gold-green"),
			spacecraftValue("gold-blue"))
	}
	white := maths.Grey(spacecraftValue("white"))
	solar := maths.RGB(spacecraftValue("solar-red"),
		spacecraftValue("solar-green"), spacecraftValue("solar-blue"))
	structure := maths.Grey(spacecraftValue("structure"))
	foil := maths.Grey(spacecraftValue("foil"))
	if design == "roman" {
		white = maths.RGB(spacecraftValue("roman-housing-red"),
			spacecraftValue("roman-housing-green"),
			spacecraftValue("roman-housing-blue"))
		solar = maths.RGB(spacecraftValue("roman-solar-red"),
			spacecraftValue("roman-solar-green"),
			spacecraftValue("roman-solar-blue"))
		structure = maths.Grey(spacecraftValue("roman-structure-reflectance"))
		foil = maths.RGB(spacecraftValue("roman-foil-red"),
			spacecraftValue("roman-foil-green"),
			spacecraftValue("roman-foil-blue"))
	}
	made := looks{
		body: thing.Polished("telescope housing",
			white, spacecraftValue("gloss"),
			spacecraftValue("index")),
		leaf: thing.Diffuse("solar array",
			solar),
		spaceMirror: thing.Polished("primary mirror", mirror,
			spacecraftValue("gloss"), spacecraftValue("index")),
		spaceSecondary: thing.Polished("secondary mirror", mirror,
			spacecraftValue("gloss"), spacecraftValue("index")),
		spaceStructure: thing.Diffuse("spacecraft structure",
			structure),
		spaceFoil: thing.Polished("thermal shield",
			foil, spacecraftValue("gloss"),
			spacecraftValue("index")),
	}
	if design == "roman" {
		made[romanShade] = thing.Polished("black aperture shade fabric",
			maths.RGB(.024, .023, .028), .22, 1.55)
		made[romanSolarString] = thing.Diffuse("second solar cell string",
			solar.Scale(.93))
		made[romanSilverBlanket] = &thing.Material{Name: "silver thermal blanket",
			Colour: maths.Grey(.65), Gloss: .43, Metal: thing.Aluminium()}
		made[romanGoldBlanket] = &thing.Material{Name: "gold thermal blanket",
			Colour: maths.RGB(.77, .51, .12), Gloss: .58, Metal: thing.Gold()}
	}
	return made
}
