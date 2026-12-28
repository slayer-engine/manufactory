package manufacture

import (
	"github.com/slayer-engine/manufactory/manufacture/larder"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// larderStore is what has been made so far for one vehicle's larder. What is
// alike is one skin, however many of it there are and whichever row it is in.
type larderStore struct {
	vessels  map[vesselKey]blownVessel
	fillings map[fillingKey][]thing.Thing
	skins    map[string]*mesh.Mesh
	made     map[string][]thing.Thing // wares, and cloths, by what they are
}

// newLarderStore is a store with nothing in it.
func newLarderStore() *larderStore {
	return &larderStore{vessels: map[vesselKey]blownVessel{},
		fillings: map[fillingKey][]thing.Thing{},
		skins:    map[string]*mesh.Mesh{},
		made:     map[string][]thing.Thing{}}
}

// vesselKey is a vessel and its seed: two alike are made once.
type vesselKey struct {
	vessel vehicleVessel
	seed   uint64
}

// blownVessel is a vessel's pieces, and which of them may be turned round it
// without anybody seeing that it is the same one: what is in it, and a cloth.
type blownVessel struct {
	good
	turns []int
}

// fillingKey is all that says how the pieces in a vessel lie.
type fillingKey struct {
	form, holds string
	full        float64
	seed        uint64
}

// skin is a skin kept by what it is, or made and kept.
func (store *larderStore) skin(key string,
	make func() (*mesh.Mesh, error)) (*mesh.Mesh, error) {
	if made, known := store.skins[key]; known {
		return made, nil
	}
	made, err := make()
	if err == nil {
		store.skins[key] = made
	}
	return made, err
}

// things are pieces kept by what they are, or made and kept.
func (store *larderStore) things(key string,
	make func() ([]thing.Thing, error)) ([]thing.Thing, error) {
	if made, known := store.made[key]; known {
		return made, nil
	}
	made, err := make()
	if err == nil {
		store.made[key] = made
	}
	return made, err
}

// filling is what is in a vessel but the liquid.
func (store *larderStore) filling(key fillingKey, inside larder.Contents,
	cell larder.Cell) ([]thing.Thing, error) {
	if made, known := store.fillings[key]; known {
		return made, nil
	}
	made, err := larder.Fill(key.holds, inside.Bits, cell, key.seed)
	if err == nil {
		store.fillings[key] = made
	}
	return made, err
}

// turned is the vessel's pieces with what is in it turned round, so that one
// filling is another jar from the front.
func (made blownVessel) turned(way float64) []thing.Thing {
	pieces := append([]thing.Thing(nil), made.native...)
	if way == 0 {
		return pieces
	}
	round := maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.YAxis, way),
		1)
	for _, i := range made.turns {
		pieces[i].Motion = thing.PlaceMotion(pieces[i].Motion, round)
	}
	return pieces
}
