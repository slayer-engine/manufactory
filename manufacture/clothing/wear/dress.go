package wear

import (
	"fmt"
	"os"
	"strconv"

	"github.com/slayer-engine/scrith/diskcache"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"gopkg.in/yaml.v3"

	"github.com/slayer-engine/manufactory/manufacture/clothing/drape"
	"github.com/slayer-engine/manufactory/manufacture/clothing/finish"
	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// drapes is where fallen cloth is kept. A film's frames of one person are a
// few megabytes each.
var drapes = diskcache.MustKind("drapes", 4<<30, "a garment takes a minute to fall and a moment to read")

// Worn is somebody dressed: the clothes as they lie, the inmost first.
type Worn struct {
	Body   *measure.Body
	Sheets []*drape.Sheet
	Looks  []finish.Look
}

// Dress puts clothes on somebody. What it has let fall before it reads back,
// where there is a home for such things.
func Dress(body *measure.Body, wears Wears, fine drape.Fineness) (*Worn, error) {
	garments, looks, err := wears.patterns()
	if err != nil {
		return nil, err
	}
	if err := body.Check(); err != nil {
		return nil, err
	}
	cuts, err := drape.Cuts(body, garments, fine)
	if err != nil {
		return nil, err
	}
	made := &Worn{Body: body, Looks: looks}
	home, err := diskcache.Home(os.LookupEnv)
	if err != nil || body.Private { // there is nowhere to keep it
		made.Sheets, err = drape.Dress(body, cuts, fine, nil)
		return made, err
	}
	store, err := diskcache.Open(home, drapes)
	if err != nil {
		return nil, err
	}
	key, err := keyOf(body, cuts, fine)
	if err != nil {
		return nil, err
	}
	hit, err := store.Get(key)
	if err != nil {
		return nil, err
	}
	if hit.Found() {
		made.Sheets, err = drape.Dress(body, cuts, fine, placesOf(hit.Payload()))
		return made, err
	}
	if made.Sheets, err = drape.Dress(body, cuts, fine, nil); err != nil {
		return nil, err
	}
	var all []maths.Vec
	for _, sheet := range made.Sheets {
		all = append(all, sheet.Points...)
	}
	return made, store.Put(key, bitsOf(all))
}

// keyOf is everything that says how the clothes fall: the body, each piece
// as it was cut and laid, its cloth, and the rules of falling. Only a digest
// of it is a name; none of it can be read back out of one.
func keyOf(body *measure.Body, cuts []*pattern.Cut, fine drape.Fineness) (diskcache.Key, error) {
	key := diskcache.NewKey(drapes).Text("rules", strconv.Itoa(drape.Rules)).
		Text("fineness", fmt.Sprint(fine)).
		Bytes("ready", bitsOf(body.Between(0))).Bytes("posed", bitsOf(body.Posed))
	if body.Bridged != nil {
		key = key.Text("bridging", strconv.Itoa(drape.Bridging)).
			Bytes("bridged", bitsOf([]maths.Vec{body.Bridged.Min, body.Bridged.Max}))
	}
	for i, one := range body.Shod {
		key = key.Bytes("shod-"+strconv.Itoa(i), bitsOf(one.Points))
	}
	for i, cut := range cuts {
		for k, panel := range cut.Panels {
			cloth, err := textiles.Named(panel.Cloth)
			if err != nil {
				return key, err
			}
			if cut.Garment.Age != nil {
				cloth = cloth.Aged(*cut.Garment.Age)
			}
			cloth.Face, cloth.Print = textiles.Face{}, "" // looks do not change how it falls
			flat := make([]maths.Vec, len(panel.Points))
			for n, at := range panel.Points {
				flat[n] = maths.V(at[0], at[1], 0)
			}
			said, err := yaml.Marshal(map[string]any{"cloth": cloth, "lay": panel.Lay, "hand": panel.Hand})
			if err != nil {
				return key, err
			}
			name := strconv.Itoa(i) + "-" + strconv.Itoa(k)
			key = key.Bytes("flat-"+name, bitsOf(flat)).Bytes("panel-"+name, said)
		}
		var firm []any // what is stiffer for being sewn
		for _, trim := range cut.Garment.Trim {
			firm = append(firm, trim.Hem, trim.Wide, trim.Topstitch, trim.Rows)
		}
		sewn, err := yaml.Marshal([]any{cut.Garment.Seams, cut.Garment.Held, cut.Garment.Girt, firm})
		if err != nil {
			return key, err
		}
		key = key.Bytes("seams-"+strconv.Itoa(i), sewn)
	}
	return key, key.Err()
}

// Things are the clothes to draw.
func (worn *Worn) Things() ([]thing.Thing, error) {
	var all []thing.Thing
	for i, sheet := range worn.Sheets {
		made, err := finish.Finish(sheet, worn.Looks[i])
		if err != nil {
			return nil, err
		}
		all = append(all, made...)
	}
	return all, nil
}
