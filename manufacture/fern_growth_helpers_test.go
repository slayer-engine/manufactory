// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "github.com/slayer-engine/manufactory/manufacture/plants/ferns"

func fernGrowth(fronds, leaflets int) (growth, error) {
	book, err := ferns.Read("fern-profiles.yaml", fernProfilesRaw)
	if err != nil {
		return growth{}, err
	}
	profile, _ := book.Get("fern")
	return ferns.Growth(fronds, leaflets, int(body), int(leaf), profile.Anatomy)
}
