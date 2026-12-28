// Package groom grows things on a surface: barnacles, mussels and weed.
//
// A groom is asked for any skin of triangles. It throws places over the skin
// by area, keeps those inside a colony, and leaves room round each one kept,
// so growth crowds some places and leaves others bare.
package groom

import (
	"errors"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// The things that can be grown.
const (
	Barnacle = "barnacle"
	Mussel   = "mussel"
	Weed     = "weed"
)

// Growths names everything that can be grown.
func Growths() []string { return []string{Barnacle, Mussel, Weed} }

// Coat is one growth over a skin.
type Coat struct {
	Grow   string  `yaml:"grow"`
	Per    float64 `yaml:"per-square-metre"` // how many are tried for
	Least  float64 `yaml:"least"`            // the smallest, in metres across
	Most   float64 `yaml:"most"`             // the largest
	Patch  float64 `yaml:"patch"`            // a colony's size, in metres
	Cover  float64 `yaml:"cover"`            // the share of the skin colonies take
	Under  float64 `yaml:"under"`            // how much it keeps to undersides
	Fore   float64 `yaml:"fore"`             // how much it keeps to what meets the water
	Seed   uint64  `yaml:"seed"`
	Bodies int     `yaml:"-"` // the most to grow; nought is the package's own
}

// Skin is a surface to grow on, its faces wound to face outward.
type Skin struct {
	Points []maths.Vec
	Faces  [][3]int
}

// Root is a place something grows from: where, which way is out, how far it is
// turned about that way, how big it is across, and a number of its own.
type Root struct {
	At, Out          maths.Vec
	Turn, Size, Draw float64
}

const (
	bodies = 60_000 // the most one coat grows
	room   = .74    // how near two may stand, of their two radii together
)

// ErrCoat is a coat that cannot be grown.
var ErrCoat = errors.New("groom: a coat needs a known growth, 0 to 400 to " +
	"the square metre, sizes over nought with the least not over the most, " +
	"a patch over nought, and a cover, under and fore of 0 to 1")

// Validate says whether the coat can be grown.
func (coat Coat) Validate() error {
	share := func(v float64) bool { return v >= 0 && v <= 1 }
	if !slices.Contains(Growths(), coat.Grow) || !(coat.Per > 0) || coat.Per > 400 ||
		!(coat.Least > 0) || !(coat.Most >= coat.Least) || coat.Most > 20 ||
		!(coat.Patch > 0) || math.IsInf(coat.Patch, 0) ||
		!share(coat.Cover) || !share(coat.Under) || !share(coat.Fore) {
		return ErrCoat
	}
	return nil
}

// Roots is where the coat grows on a skin. up and fore are the ways up and
// forward in the skin's own space.
func (coat Coat) Roots(skin Skin, up, fore maths.Vec) ([]Root, error) {
	if err := coat.Validate(); err != nil {
		return nil, err
	}
	sums, total := make([]float64, len(skin.Faces)), 0.0
	for i, face := range skin.Faces {
		a, b, c := skin.Points[face[0]], skin.Points[face[1]], skin.Points[face[2]]
		total += b.Sub(a).Cross(c.Sub(a)).Len() / 2
		sums[i] = total
	}
	if total == 0 || coat.Cover == 0 {
		return nil, nil
	}
	rng := rand.New(rand.NewPCG(coat.Seed, noise.Golden))
	throw := func() (maths.Vec, maths.Vec) {
		i, _ := slices.BinarySearch(sums, rng.Float64()*total)
		face := skin.Faces[min(i, len(sums)-1)]
		a, b, c := skin.Points[face[0]], skin.Points[face[1]], skin.Points[face[2]]
		u, v := rng.Float64(), rng.Float64()
		if u+v > 1 {
			u, v = 1-u, 1-v
		}
		ab, ac := b.Sub(a), c.Sub(a)
		return a.Add(ab.Scale(u)).Add(ac.Scale(v)), ab.Cross(ac).Unit()
	}
	colony := func(at maths.Vec) float64 {
		return noise.Fractal(coat.Seed, at.X/coat.Patch, at.Y/coat.Patch, at.Z/coat.Patch, 2)
	}
	// where a colony stops is found from this skin, so its cover is as asked
	levels := make([]float64, 2048)
	for i := range levels {
		at, _ := throw()
		levels[i] = colony(at)
	}
	slices.Sort(levels)
	stop := levels[min(int(float64(len(levels))*(1-coat.Cover)), len(levels)-1)]

	most := coat.Bodies
	if most == 0 {
		most = bodies
	}
	var roots []Root
	taken := map[[3]int][]int{}
	cellOf := func(at maths.Vec) [3]int {
		return [3]int{int(math.Floor(at.X / coat.Most)), int(math.Floor(at.Y / coat.Most)),
			int(math.Floor(at.Z / coat.Most))}
	}
	for range int(math.Min(total*coat.Per, 4e6)) {
		at, out := throw()
		keep, turn, size, draw := rng.Float64(), rng.Float64(), rng.Float64(), rng.Float64()
		deep := (colony(at) - stop) / .16
		if coat.Cover < 1 && deep < 0 {
			continue
		}
		like := (1 - coat.Under*(.5+.5*out.Dot(up))) * (1 - coat.Fore*(.5-.5*out.Dot(fore)))
		if keep > like {
			continue
		}
		// the oldest and biggest stand in the middle of a colony
		grown := size * size * (.35 + .65*min(deep, 1))
		if coat.Cover == 1 {
			grown = size * size
		}
		one := Root{At: at, Out: out, Turn: turn * 2 * math.Pi, Draw: draw,
			Size: coat.Least + (coat.Most-coat.Least)*grown}
		here, crowded := cellOf(at), false
		for n := 0; n < 27 && !crowded; n++ {
			for _, i := range taken[[3]int{here[0] + n%3 - 1, here[1] + n/3%3 - 1, here[2] + n/9 - 1}] {
				if roots[i].At.Sub(at).Len() < room*(roots[i].Size+one.Size)/2 {
					crowded = true
					break
				}
			}
		}
		if crowded {
			continue
		}
		taken[here] = append(taken[here], len(roots))
		roots = append(roots, one)
		if len(roots) == most {
			break
		}
	}
	return roots, nil
}
