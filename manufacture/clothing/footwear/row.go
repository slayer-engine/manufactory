// Package footwear makes shoes: an upper on a last taken from the wearer's
// own foot, what is sewn over it, a sole, and laces, from a file.
//
// A file is in millimetres and is no size: how long and wide a shoe is comes
// from the foot. The wearer stands on the sole, so whoever puts them in a
// scene must stand them up by its thickness, which Shoe.High is.
package footwear

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// Row is a shoe as its file says it. Sizes are millimetres.
type Row struct {
	Name string `yaml:"-"`
	// Says is the shoe in a line.
	Says string `yaml:"says"`
	// Top is how high it is at the ankle, and Rise how much higher at the
	// heel and the tongue.
	Top  float64 `yaml:"top"`
	Rise float64 `yaml:"rise"`
	// Wall is from the foot to the outside of the upper, Room is past the
	// toes, and Toe the least height of the toe's box.
	Wall  float64 `yaml:"wall"`
	Room  float64 `yaml:"room"`
	Toe   float64 `yaml:"toe"`
	Upper Stuff   `yaml:"upper"`
	// Cap, Counter and Stay are sewn over the upper: at the toe, round the
	// heel, and down both sides of the laces.
	Cap     *Cap     `yaml:"cap"`
	Counter *Counter `yaml:"counter"`
	Stay    *Stuff   `yaml:"stay"`
	// Guard is over the cap round the toe's edge, Collar round the opening,
	// and Stitch is the thread the pieces are sewn with.
	Guard  *Guard  `yaml:"guard"`
	Collar *Collar `yaml:"collar"`
	Stitch *Stitch `yaml:"stitch"`
	// Throat is how much farther ahead the opening comes than the leg does,
	// for a shoe with no laces. Such a one has an Apron and a Strap.
	Throat float64 `yaml:"throat"`
	Apron  *Apron  `yaml:"apron"`
	Strap  *Strap  `yaml:"strap"`
	// Back is how high the opening is behind the heel, for a shoe that is
	// open there, and Band the strap round it. Panel is a plain piece on the
	// outer side.
	Back  float64 `yaml:"back"`
	Band  *Band   `yaml:"band"`
	Panel *Panel  `yaml:"panel"`
	// Open is holes right through the upper, and Charms are pressed in them.
	Open   *Open   `yaml:"open"`
	Charms []Charm `yaml:"charms"`
	// Thong is all there is over the foot of a flip-flop.
	Thong *Thong `yaml:"thong"`
	// Tongue is under the laces, Piping along every edge of a piece, Loop
	// at the heel to pull it on by, and Lining and Insole are its inside.
	Tongue *Tongue `yaml:"tongue"`
	Piping *Piping `yaml:"piping"`
	Loop   *Loop   `yaml:"loop"`
	Lining *Stuff  `yaml:"lining"`
	Insole *Stuff  `yaml:"insole"`
	Sole   Sole    `yaml:"sole"`
	Laces  Laces   `yaml:"laces"`
}

// Stuff is what a part is made of.
type Stuff struct {
	Colour [3]float64 `yaml:"colour"`
	Gloss  float64    `yaml:"gloss"`
	Satin  float64    `yaml:"satin"`
	// Index is how strongly a glossy one mirrors, where 1.5, leather's own
	// polish, is not enough: many coats of lacquer are 2.
	Index float64 `yaml:"index"`
	// Weave and Pitch are a cloth upper's, as a textile's face has them.
	Weave string  `yaml:"weave"`
	Pitch float64 `yaml:"pitch"`
	// Print is a textile's print, by name, and Cut where in it each shoe's
	// piece is cut from: no two are cut from one place, and none is turned
	// over to match the other.
	Print string `yaml:"print"`
	Cut   Cuts   `yaml:"cut"`
	// Metal is a hard thing's, by the name a garment's trim has for it.
	Metal string `yaml:"metal"`
	// Lustre is how much of each colour a foiled leather throws back face on.
	Lustre *[3]float64 `yaml:"lustre"`
	// Glitter is how wide the flakes on it are, each leaning its own way,
	// where its Lustre is what a flake throws back.
	Glitter float64 `yaml:"glitter"`
	// Right is the right shoe's own colour, for a pair that do not match, and
	// Fade is for one whose colour goes over to others.
	Right *[3]float64 `yaml:"right"`
	Fade  *Fade       `yaml:"fade"`
}

// Cuts are places in a print, in millimetres across it and up it.
type Cuts struct {
	Left  [2]float64 `yaml:"left"`
	Right [2]float64 `yaml:"right"`
}

// Tongue is a pad under the laces: so thick in the middle, and so much higher
// than the opening.
type Tongue struct {
	Stuff `yaml:",inline"`
	Pad   float64 `yaml:"pad"`
	High  float64 `yaml:"high"`
	// Open is the holes of a mesh one.
	Open *Open `yaml:"open"`
}

// Piping is a cord sewn in along the edges, so thick.
type Piping struct {
	Stuff `yaml:",inline"`
	Thick float64 `yaml:"thick"`
}

// Loop is a cord at the top of the heel's seam, so thick, its two legs so far
// apart and its top so high over the opening.
type Loop struct {
	Stuff `yaml:",inline"`
	Thick float64 `yaml:"thick"`
	Wide  float64 `yaml:"wide"`
	High  float64 `yaml:"high"`
}

// Studs are small hard things set all over a cap in rows that follow its
// edge: so far apart, so wide and so high. Low is how far over the sole they
// stop. Kind is nothing for cones, or Holes, or Spikes. Up is how much of the way out
// must be upward where one is set: nought is anywhere, and near 1 on top only.
type Studs struct {
	Stuff `yaml:",inline"`
	Kind  string  `yaml:"kind"`
	Apart float64 `yaml:"apart"`
	Wide  float64 `yaml:"wide"`
	High  float64 `yaml:"high"`
	Low   float64 `yaml:"low"`
	Up    float64 `yaml:"up"`
	// Rows is how many rows there are, and Across how long each is, where
	// they do not go all over it.
	Rows   int     `yaml:"rows"`
	Across float64 `yaml:"across"`
}

// The kinds of studs there are beside plain cones.
const (
	// Holes are small round holes punched in a cap.
	Holes = "holes"
	// Spikes are cones and pyramids by turns, in three heights.
	Spikes = "spikes"
)

// Guard is a piece over the cap, round the toe's edge along the sole: High at
// the tip, Climb higher at its back, which is at To, a share of the foot.
type Guard struct {
	Stuff `yaml:",inline"`
	High  float64 `yaml:"high"`
	Climb float64 `yaml:"climb"`
	To    float64 `yaml:"to"`
}

// Collar is a padded roll round the opening: so far down, and so fat.
type Collar struct {
	Stuff `yaml:",inline"`
	Deep  float64 `yaml:"deep"`
	Pad   float64 `yaml:"pad"`
}

// Stitch is thread along the edges of the guard, the stay and the counter: so
// many lines, so far apart, the first so far in. Each stitch is so long.
type Stitch struct {
	Stuff `yaml:",inline"`
	Long  float64 `yaml:"long"`
	Thick float64 `yaml:"thick"`
	In    float64 `yaml:"in"`
	Lines int     `yaml:"lines"`
	Apart float64 `yaml:"apart"`
}

// Apron is a piece down the middle of the foot, so wide, as far as To, a share
// of the foot. Seam is how thick the gathered seam round it is.
type Apron struct {
	Stuff `yaml:",inline"`
	Wide  float64 `yaml:"wide"`
	To    float64 `yaml:"to"`
	Seam  float64 `yaml:"seam"`
}

// Strap goes across the foot from the sole on one side to the sole on the
// other, so wide, with its middle at At, a share of the foot. Over is how far
// out it stands where that is more than the usual, to go over laces, and Tail
// how long an end hangs loose from its buckle.
type Strap struct {
	Stuff  `yaml:",inline"`
	At     float64 `yaml:"at"`
	Wide   float64 `yaml:"wide"`
	Over   float64 `yaml:"over"`
	Tail   float64 `yaml:"tail"`
	Buckle *Buckle `yaml:"buckle"`
}

// Buckle is an open frame at the outer side of a strap: so long down it, and
// so high across it.
type Buckle struct {
	Stuff `yaml:",inline"`
	Long  float64 `yaml:"long"`
	High  float64 `yaml:"high"`
}

// Plate is a small flat plate threaded on the lowest lace: so long across the
// shoe, so high along it, and so thick.
type Plate struct {
	Stuff `yaml:",inline"`
	Long  float64 `yaml:"long"`
	High  float64 `yaml:"high"`
	Thick float64 `yaml:"thick"`
}

// Cap is a second piece over the toe. At is where it begins, as a share of
// the foot from the heel. Wing is how much farther back it runs down the
// sides, and Punched is a brogue's holes along its edge.
type Cap struct {
	Stuff   `yaml:",inline"`
	At      float64 `yaml:"at"`
	Wing    float64 `yaml:"wing"`
	Punched bool    `yaml:"punched"`
	Studs   *Studs  `yaml:"studs"`
	// Paved is cut stones set close all over it, round any studs.
	Paved *Studs `yaml:"paved"`
}

// Counter is a second piece round the heel, as far as To, a share of the
// foot.
type Counter struct {
	Stuff `yaml:",inline"`
	To    float64 `yaml:"to"`
}

// Sole is what is under the foot.
type Sole struct {
	Stuff `yaml:",inline"`
	// High is how thick it is, Edge how far it stands out all round, and
	// Lip how far it comes up round the upper.
	High float64 `yaml:"high"`
	Edge float64 `yaml:"edge"`
	Lip  float64 `yaml:"lip"`
	// Waist is how much it is drawn in each side between the heel and the
	// ball, Arch how high it is cut away there, and Lugs how deep its tread
	// is.
	Waist float64 `yaml:"waist"`
	Arch  float64 `yaml:"arch"`
	Lugs  float64 `yaml:"lugs"`
	// Ridges run along its wall, so far from one to the next; nought is a
	// smooth one.
	Ridges float64 `yaml:"ridges"`
	// Flare is how far it is drawn out behind the heel to a point, Spring how
	// far its toe is off the ground, and Wedge how much thicker it is under
	// the heel than under the ball, dead flat beneath.
	Flare  float64 `yaml:"flare"`
	Spring float64 `yaml:"spring"`
	Wedge  float64 `yaml:"wedge"`
	// Under is a second layer at the bottom of it, and Thin how thick.
	Under *Stuff  `yaml:"under"`
	Thin  float64 `yaml:"thin"`
	// Welt is the stitched edge that joins it to the upper.
	Welt *Stuff `yaml:"welt"`
}

// Laces are so many rows of lace, how thick, and what they go through.
type Laces struct {
	Stuff `yaml:",inline"`
	Rows  int     `yaml:"rows"`
	Thick float64 `yaml:"thick"`
	// To is the share of the way up to the top that they are tied at.
	To float64 `yaml:"to"`
	// Flat is how wide a flat lace is; nought is a round one.
	Flat float64 `yaml:"flat"`
	// Eyes are what it goes through: thread, or rings where they are Metal.
	Eyes *Stuff `yaml:"eyes"`
	// Plate is threaded on the lowest lace.
	Plate *Plate `yaml:"plate"`
	// Dial winds them tight, and there is no bow.
	Dial *Dial `yaml:"dial"`
}

// Check refuses numbers no shoe has.
func (row Row) Check() error {
	within := func(name string, value, low, high float64) error {
		if value >= low && value <= high {
			return nil
		}
		return fmt.Errorf("%w: %s has %s %g, not from %g to %g", ErrFootwear, row.Name, name, value, low, high)
	}
	found := errors.Join(within("top", row.Top, 45, 200), within("rise", row.Rise, 0, 30),
		within("wall", row.Wall, 2, 9), within("room", row.Room, 4, 30), within("toe", row.Toe, 25, 55),
		within("sole high", row.Sole.High, 4, 50), within("sole edge", row.Sole.Edge, 0, 10),
		within("sole arch", row.Sole.Arch, 0, row.Sole.High), within("laces rows", float64(row.Laces.Rows), 0, 9))
	if row.Laces.Rows > 0 {
		found = errors.Join(found, within("laces to", row.Laces.To, .4, .95))
	}
	if row.Cap != nil {
		found = errors.Join(found, within("cap at", row.Cap.At, .55, .92))
		if studs := row.Cap.Studs; studs != nil {
			found = errors.Join(found, within("studs wide", studs.Wide, 1, 14), within("studs high", studs.High, .2, 20),
				within("studs apart", studs.Apart, studs.Wide, 30))
			if studs.Kind != "" && studs.Kind != Holes && studs.Kind != Spikes {
				found = errors.Join(found, fmt.Errorf("%w: %s has studs of a kind %q", ErrFootwear, row.Name, studs.Kind))
			}
		}
	}
	if row.Cap != nil && row.Cap.Paved != nil {
		// stones that touch are one stone with an edge too many
		found = errors.Join(found, within("paved wide", row.Cap.Paved.Wide, 1.5, 8),
			within("paved apart", row.Cap.Paved.Apart, 1.07*row.Cap.Paved.Wide, 30))
	}
	if row.Guard != nil {
		found = errors.Join(found, within("guard to", row.Guard.To, .45, guardTurn-.04), within("guard high", row.Guard.High, 8, 30),
			within("guard climb", row.Guard.Climb, 0, 20))
	}
	if row.Collar != nil {
		found = errors.Join(found, within("collar deep", row.Collar.Deep, 6, 40), within("collar pad", row.Collar.Pad, .5, 8))
	}
	found = errors.Join(found, within("throat", row.Throat, 0, 45))
	if row.Apron != nil {
		found = errors.Join(found, within("apron wide", row.Apron.Wide, 24, 64), within("apron to", row.Apron.To, .70, .96),
			within("apron seam", row.Apron.Seam, .8, 5))
	}
	if row.Strap != nil {
		found = errors.Join(found, within("strap at", row.Strap.At, .45, .75), within("strap wide", row.Strap.Wide, 5, 40))
	}
	found = errors.Join(found, within("back", row.Back, 0, 60), within("sole flare", row.Sole.Flare, 0, 60),
		within("sole spring", row.Sole.Spring, 0, row.Sole.High*.8), within("sole wedge", row.Sole.Wedge, 0, 40),
		row.checkOpen())
	if row.Thong != nil {
		found = errors.Join(found, within("thong from", row.Thong.From, .70, .90), within("thong to", row.Thong.To, .30, .60),
			within("thong wide", row.Thong.Wide, 6, 40), within("thong thick", row.Thong.Thick, 1.5, row.Wall))
	}
	if row.Band != nil {
		found = errors.Join(found, within("band high", row.Band.High, 5, 40), within("band thick", row.Band.Thick, 1, 6))
	}
	if row.Stitch != nil {
		found = errors.Join(found, within("stitch long", row.Stitch.Long, 1, 8), within("stitch thick", row.Stitch.Thick, .2, 1.5))
	}
	return found
}

// checkOpen refuses holes that run into each other, charms with no hole to go
// in or no shape, and a fade with nothing to fade to.
func (row Row) checkOpen() error {
	wrong := func(says string, all ...any) error {
		return fmt.Errorf("%w: %s has "+says, append([]any{ErrFootwear, row.Name}, all...)...)
	}
	var found error
	opens := []*Open{row.Open}
	if row.Tongue != nil {
		opens = append(opens, row.Tongue.Open)
	}
	for _, open := range opens {
		if open != nil && (open.Wide <= 0 || open.Apart < 1.25*open.Wide || open.From >= open.To) {
			found = errors.Join(found, wrong("holes %g wide and %g apart from %g to %g", open.Wide, open.Apart, open.From, open.To))
		}
	}
	for _, one := range row.Charms {
		if row.Open == nil || solid.Outline(one.Shape) == nil {
			found = errors.Join(found, wrong("a charm like a %q and no hole or no such shape", one.Shape))
		}
	}
	if row.Upper.Fade != nil && len(row.Upper.Fade.Stops) < 2 {
		found = errors.Join(found, wrong("a fade of %d colours", len(row.Upper.Fade.Stops)))
	}
	return found
}

// kept is every shoe's file.
//
//go:embed pairs
var kept embed.FS

// book is every shoe, by name, read once.
var book = sync.OnceValues(func() (map[string]Row, error) {
	files, err := kept.ReadDir("pairs")
	made := map[string]Row{}
	for _, file := range files {
		raw, err := kept.ReadFile(path.Join("pairs", file.Name()))
		if err != nil {
			return nil, err
		}
		row, err := Read(strings.TrimSuffix(file.Name(), ".yaml"), raw)
		if err != nil {
			return nil, err
		}
		made[row.Name] = row
	}
	return made, err
})

// Read is a shoe from its file.
func Read(name string, raw []byte) (Row, error) {
	row := Row{Name: name}
	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	if err := strict.Decode(&row); err != nil {
		return row, fmt.Errorf("%w: %s: %w", ErrFootwear, name, err)
	}
	return row, row.Check()
}

// Named is a pair of the wardrobe.
func Named(name string) (Row, error) {
	all, err := book()
	if err != nil {
		return Row{}, err
	}
	row, ok := all[name]
	if !ok {
		return Row{}, fmt.Errorf("%w: there is no %q", ErrFootwear, name)
	}
	return row, nil
}
