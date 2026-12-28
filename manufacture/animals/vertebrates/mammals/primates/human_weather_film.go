package primates

import (
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The oil and water on a face are a clear layer of their own over the skin. The
// skin under it stays soft and broad in its shine; the film has the small hard
// lights. One roughness for the whole face cannot do both.
const (
	// filmLift is how far the film stands off the skin, in metres. It is far
	// thicker than oil is, so that the tracer can tell the two apart, and one
	// thickness throughout: where it met the skin there would be a dark line.
	filmLift = .00003
	// filmLeast is how little oil still has a film, and filmPatches how many
	// turns of noise there are to the metre in what breaks its edge up.
	filmLeast, filmPatches = .34, 190
	filmIndex              = 1.42 // between water and skin's own oil
	filmSatin              = .32  // picked by eye: hard, and not a mirror
	// filmBeads and filmPores are how many turns of noise there are to the
	// metre in the roughness of the film's face, the broad and the fine.
	filmBeads, filmPores = 560, 1100
	// filmTilt is how far that roughness turns the film's normal. Much more,
	// and the light bent through it misses the skin and leaves dark specks.
	filmTilt = .11
)

// filmCuts is the wet layer in any pose: which corners of the skin it has, how far
// its own roughness turns the normal at each, and its faces between them.
type filmCuts struct {
	corners []int
	tilts   []maths.Vec
	faces   [][3]int
}

// filmed is the wet layer over a skin so cut: it is where there is enough oil.
func (cuts *skinCuts) filmed(human *Human) filmCuts {
	weather := human.spec.weather
	seed := weather.Seed + 71
	marks := human.face.weather.marks
	amounts := make([]float64, len(cuts.chart))
	for i, chart := range cuts.chart {
		if !cuts.set[i] {
			broken := 1 + .8*noiseAt(seed, chart.Scale(filmPatches))
			amounts[i] = weather.Oil * marks.oil(chart) * broken
		}
	}
	var film filmCuts
	number := make(map[int]int)
	corner := func(i int) int {
		if made, found := number[i]; found {
			return made
		}
		number[i] = len(film.corners)
		film.corners = append(film.corners, i)
		film.tilts = append(film.tilts, filmFace(seed, cuts.chart[i]))
		return number[i]
	}
	for _, face := range cuts.faces {
		if min(amounts[face[0]], amounts[face[1]], amounts[face[2]]) > filmLeast {
			film.faces = append(film.faces, [3]int{corner(face[0]), corner(face[1]), corner(face[2])})
		}
	}
	return film
}

// oilFilm is the wet layer over this skin, or nothing where there is too little
// oil for one anywhere.
func (skin *fineSkin) oilFilm(normals []maths.Vec) ([]thing.Thing, error) {
	film := skin.film
	if len(film.faces) == 0 {
		return nil, nil
	}
	points, turned := make([]maths.Vec, len(film.corners)), make([]maths.Vec, len(film.corners))
	for i, corner := range film.corners {
		normal := normals[corner].Unit()
		points[i] = skin.points[corner].Add(normal.Scale(filmLift))
		turned[i] = normal.Add(film.tilts[i]).Unit()
	}
	shape, err := mesh.New(points, film.faces, turned, true)
	return []thing.Thing{{Shape: shape, Material: &thing.Material{Name: "skin oil",
		Through: 1, Pane: true, Gloss: 1, Index: filmIndex, Satin: filmSatin}}}, err
}

// filmFace is how far the film's own roughness turns its normal at a chart
// point.
func filmFace(seed uint64, chart maths.Vec) maths.Vec {
	broad, fine := chart.Scale(filmBeads), chart.Scale(filmPores)
	return maths.V(noiseAt(seed+1, broad)+noiseAt(seed+4, fine),
		noiseAt(seed+2, broad)+noiseAt(seed+5, fine),
		noiseAt(seed+3, broad)+noiseAt(seed+6, fine)).Scale(filmTilt)
}
