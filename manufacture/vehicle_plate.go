package manufacture

import (
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// chromiumMetal is chromium: n and k at 617, 549 and 471 nm, from P. B.
// Johnson and R. W. Christy, Phys. Rev. B 9, 5056 (1974), the rows 0.617,
// 0.549 and 0.471 of main/Cr/nk/Johnson.yml in the refractiveindex.info
// database.
func chromiumMetal() *thing.Metal {
	return &thing.Metal{N: [3]float64{3.17, 3.18, 2.51},
		K: [3]float64{3.30, 3.33, 3.24}}
}

// nickelMetal is nickel, a little yellower: the same paper and wavelengths,
// main/Ni/nk/Johnson.yml.
func nickelMetal() *thing.Metal {
	return &thing.Metal{N: [3]float64{1.99, 1.92, 1.78},
		K: [3]float64{4.02, 3.61, 3.09}}
}

// plateFinishes are bright plating that is metal, and mirrors what is round
// it. The metals' numbers are measured; the gloss and the satin of a buffed
// part are picked by eye. Plate in an empty grey room is grey.
func plateFinishes(into looks) {
	into[showcasePlate] = &thing.Material{Name: "chromium plate",
		Colour: maths.RGB(.55, .55, .57), Metal: chromiumMetal(), Gloss: 1,
		Satin: .05}
	into[showcaseNickel] = &thing.Material{Name: "nickel plate",
		Colour: maths.RGB(.67, .63, .57), Metal: nickelMetal(), Gloss: 1,
		Satin: .09}
}
