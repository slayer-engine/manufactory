package manufacture

import (
	"github.com/janearc/slayer/manufacture/animals/vertebrates/mammals/pinnipeds"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/strategies"
)

const (
	sealLoft = iota
	sealDetail
	sealBones
	sealBay
)

// sealKind dispatches the four distinct family constructors from one Kind adapter.
type sealKind struct {
	form    int
	loft    *pinnipeds.Loft
	profile *pinnipedProfile
	look    pinnipeds.SealLook
}

func (row sealKind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	var result pinnipeds.Result
	var err error
	switch row.form {
	case sealLoft:
		result, err = row.loft.Build(from.number)
	case sealDetail:
		result, err = pinnipeds.Detailed(row.look, from.number)
	case sealBones:
		result, err = pinnipeds.Bones(*row.profile)
	case sealBay:
		result, err = pinnipeds.Bay()
	}
	if err != nil {
		return good{}, err
	}
	return good{native: result.Parts, extent: &result.Bounds}, nil
}
func (row sealKind) extent(from seed) (maths.Box, error) { return greedyExtent(row, from) }
func (row sealKind) seen(from seed, at maths.Subspace, by strategies.Eye) (strategies.Seen, error) {
	return seenFrom(row, from, at, by)
}
