// Package pattern is a garment as a tailor keeps it: flat pieces with named
// edges, what is sewn to what, and what is put on afterwards. A pattern is
// cut to one wearer's measures.
//
// A piece is drawn as if it lay on the wearer, seen from in front: x runs
// out from the middle of the body, y up from where the piece is laid.
package pattern

import (
	"bytes"
	"errors"
	"fmt"
	"maps"

	"gopkg.in/yaml.v3"

	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// ErrPattern is a pattern that cannot be cut.
var ErrPattern = errors.New("wardrobe/pattern: this cannot be cut")

// Garment is a pattern's file.
type Garment struct {
	Name string `yaml:"-"`
	// Like is a garment this one is cut like. What its own file says then
	// stands over the other's: a size or a piece by its name, and each
	// list as a whole.
	Like string `yaml:"like"`
	// Says is the garment in a line.
	Says string `yaml:"says"`
	// Cloth is the name of what it is made of.
	Cloth string `yaml:"cloth"`
	// Let names sizes. Each may use the wearer's measures and the others.
	Let    Names            `yaml:"let"`
	Pieces map[string]Piece `yaml:"pieces"`
	// Seams are the pairs of edges sewn together, as piece.edge. A seam is
	// said once and sewn on both hands.
	Seams [][2]string `yaml:"seams"`
	// Held are the edges with elastic or ribbing in them: the share of its
	// length each is held to.
	Held map[string]Sum `yaml:"held"`
	// Gathers are the edges that are longer than what they are sewn to on
	// purpose, so that they stand in little folds along the seam.
	Gathers []string `yaml:"gathers"`
	// Girt is a thing done up round the wearer where it is laid, as a belt
	// is, and not hung on them: it does not slip down while it goes on.
	Girt bool   `yaml:"girt"`
	Trim []Trim `yaml:"trim"`
	// Age is how worn whoever wears it has it, or nil for as it is.
	Age *textiles.Age `yaml:"-"`
}

// Piece is one flat piece of cloth.
type Piece struct {
	// Pair is a piece cut twice, for the left hand and the right.
	Pair bool `yaml:"pair"`
	// Fold is the edge that lies on the cloth's fold, down x nought: the
	// piece is cut once and opened out.
	Fold string `yaml:"fold"`
	// Cloth is this piece's own, when it is not the garment's.
	Cloth string `yaml:"cloth"`
	Lay   Lay    `yaml:"lay"`
	// Points are the corners, by name, and Edges the way round them from
	// the first edge's From.
	Points map[string][2]Sum `yaml:"points"`
	From   string            `yaml:"from"`
	Edges  []Edge            `yaml:"edges"`
}

// Edge is one named side of a piece, on from the edge before.
type Edge struct {
	Edge string `yaml:"edge"`
	To   string `yaml:"to"`
	// By are up to two handles that bend it, as a drawing program's do.
	By [][2]Sum `yaml:"by"`
}

// Lay is where a piece is put on the wearer before it is sewn.
type Lay struct {
	// On is trunk, leg, arm, head, neck or strap.
	On string `yaml:"on"`
	// Side is front or back; left out, the piece goes round.
	Side string `yaml:"side"`
	// At is the height of the piece's y nought above the waist. An arm's
	// is how far down the arm it is, and a leg's is above the waist too.
	At Sum `yaml:"at"`
	// From and To are the two ends of a strap that goes over a shoulder,
	// behind and in front, as places on the trunk.
	From *[2]Sum `yaml:"from"`
	To   *[2]Sum `yaml:"to"`
	// Off is how much farther out it is laid than its neighbours.
	Off Sum `yaml:"off"`
}

// The things a piece can be laid on, and its sides.
const (
	OnTrunk = "trunk"
	OnLeg   = "leg"
	OnArm   = "arm"
	OnHead  = "head"
	// OnNeck is round the back of the neck and down in front: a piece's x
	// runs from the nape to its end, and its y out from the neck.
	OnNeck = "neck"
	Strap  = "strap"
	Front  = "front"
	Back   = "back"
)

// Trim is one thing put on a garment. What is set says which it is.
type Trim struct {
	// Topstitch is the edges a line of stitches follows, Rows how many
	// lines, In how far in from the edge the first is and Apart the next.
	Topstitch []string `yaml:"topstitch"`
	Rows      int      `yaml:"rows"`
	In        float64  `yaml:"in"`
	Apart     float64  `yaml:"apart"`
	// Heavy is a thick thread, as work clothes are sewn with. Rows of two
	// or more are over a felled seam, which is stiffer than the cloth.
	Heavy bool `yaml:"heavy"`
	// Hem is the edges turned under, Wide how far.
	// Rib is the edges finished with a band, of a cloth of its own, laid
	// over the edge and Proud of it.
	Hem   []string `yaml:"hem"`
	Rib   []string `yaml:"rib"`
	Wide  float64  `yaml:"wide"`
	Proud float64  `yaml:"proud"`
	// Fray is the edges left raw, with loose threads up to Long hanging
	// from them, so far Apart.
	Fray []string `yaml:"fray"`
	Long float64  `yaml:"long"`
	// Patch is a flat piece sewn on top: its name. Outline is its corners
	// about At, and Open the side of it that is not sewn.
	Patch   string   `yaml:"patch"`
	Outline [][2]Sum `yaml:"outline"`
	Open    bool     `yaml:"open"`
	Cloth   string   `yaml:"cloth"`
	// Blind is sewn from behind, as a lapel is: no stitches are seen.
	Blind bool `yaml:"blind"`
	// Divide are lines of stitches down a pocket, so far out from its
	// middle: they part it in two, or leave a slot for a pencil. Sags is
	// how far a soft pocket's mouth hangs open, in metres. Match has its
	// print run on from the cloth under it.
	Divide []Sum   `yaml:"divide"`
	Sags   float64 `yaml:"sags"`
	Match  bool    `yaml:"match"`
	// Tack is a bar tack: a short thick bar of stitches across the end of
	// a seam or the corner of a pocket.
	Tack string `yaml:"tack"`
	// Button, Buckle and Rivet are metal, or horn, or shell, set at At.
	Button string `yaml:"button"`
	Buckle string `yaml:"buckle"`
	Rivet  string `yaml:"rivet"`
	// Zip is a closed zip up a line from At to End.
	Zip string `yaml:"zip"`
	// Tape is a band of webbing or cord lying on the cloth along Outline.
	Tape string `yaml:"tape"`
	// On is the piece, and At the places on it.
	On  string   `yaml:"on"`
	At  [][2]Sum `yaml:"at"`
	End *[2]Sum  `yaml:"end"`
	// Size is how wide, or how wide and high.
	Size []float64 `yaml:"size"`
	Turn float64   `yaml:"turn"`
	// Hand is left or right for a thing that goes on one side only.
	Hand string `yaml:"hand"`
	// Colour is a thread's, a metal's or a patch's own.
	Colour *[3]float64 `yaml:"colour"`
}

// For is whether a trimming goes on a piece cut for a hand.
func (trim Trim) For(hand int) bool {
	switch trim.Hand {
	case "left":
		return hand != Right
	case "right":
		return hand != Left
	}
	return true
}

// Read is a garment from its file.
func Read(name string, raw []byte) (*Garment, error) {
	return ReadOver(&Garment{}, name, raw)
}

// Like is the name of the garment a file says it is cut like, or nothing.
func Like(raw []byte) (string, error) {
	var said struct {
		Like string `yaml:"like"`
	}
	if err := yaml.Unmarshal(raw, &said); err != nil {
		return "", fmt.Errorf("%w: %w", ErrPattern, err)
	}
	return said.Like, nil
}

// ReadOver is a garment from its file, read over the one it is cut like.
func ReadOver(made *Garment, name string, raw []byte) (*Garment, error) {
	made.Name = name
	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	if err := strict.Decode(made); err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrPattern, name, err)
	}
	// a piece of the other's that is said again as nothing, {}, is left out
	maps.DeleteFunc(made.Pieces, func(_ string, piece Piece) bool { return piece.From == "" && len(piece.Edges) == 0 })
	if len(made.Pieces) == 0 {
		return nil, fmt.Errorf("%w: %s has no pieces", ErrPattern, name)
	}
	return made, nil
}
