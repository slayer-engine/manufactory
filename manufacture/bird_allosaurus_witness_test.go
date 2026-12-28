// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

func birdAllosaurusWitness(parts []thing.Thing) string {
	hash := sha256.New()
	put := func(v uint64) { var b [8]byte; binary.LittleEndian.PutUint64(b[:], v); _, _ = hash.Write(b[:]) }
	put(uint64(len(parts)))
	for _, part := range parts {
		fmt.Fprint(hash, part.Material.Name, "\x00")
		if m, ok := part.Shape.(*mesh.Mesh); ok {
			put(uint64(len(m.Points())))
			for _, p := range m.Points() {
				put(math.Float64bits(p.X))
				put(math.Float64bits(p.Y))
				put(math.Float64bits(p.Z))
			}
			put(uint64(len(m.Faces())))
			for _, f := range m.Faces() {
				for _, i := range f {
					put(uint64(i))
				}
			}
		} else {
			b := part.Shape.Bounds()
			for _, v := range []float64{b.Min.X, b.Min.Y, b.Min.Z, b.Max.X, b.Max.Y, b.Max.Z} {
				put(math.Float64bits(v))
			}
		}
	}
	return fmt.Sprintf("%x", hash.Sum(nil))
}

var birdBaselineWitness = map[string]string{
	"black-faced-spoonbill/standing":   "73fa7686e01a561b71bbf5d5a950f563100b44235cc7072b3836ad044cc4fa94",
	"black-faced-spoonbill/gliding":    "dd538d064730dfc0c110e7ea5be8d951985107b224f94d8ca8118bc7e72b2c5d",
	"black-faced-spoonbill/bones":      "97c96076b4b080c2bccce7eb24a115bb92ef7063c8c65b8e4160a719a236f6e9",
	"black-faced-spoonbill/outline":    "7a6c3a35a5add0e723f7f11b01d7931c5c76aab0fc3d63cf72a53a7be37b0e5f",
	"great-frigatebird/standing":       "9e5de004ca381a7547b03ee52f6003c78a30cd8e159e871b6dae60987c359376",
	"great-frigatebird/gliding":        "8640478b98396405ebea71d023b9a37473fcf14de5bdb671ff511a839261dbf2",
	"great-frigatebird/bones":          "39491d2ccabff5fe69597522cd4879c81341b460f94bc81ae4f0f97420d34fb7",
	"great-frigatebird/outline":        "90fcfdc09662a227e60c4727e4f4ad5de64a083dade9c420abc0dcc40ce3cda1",
	"grey-heron/standing":              "9cc2fdfbd94dd719fbbba3f686a5f23d1caa97ad746232ac77e51bf9869e6ff6",
	"grey-heron/gliding":               "87b27b056d0d89e7ea74c55b4fcb7a45103ba115674dd941406799ab4a4d6e49",
	"grey-heron/bones":                 "14c771a01e45189580476c8bc5b193d385cbee1fe50d99f6ad00a4c6464603d7",
	"grey-heron/outline":               "f29d929e1ca1eab351deca4dfdbaad2990f9f354acde58b9b8ea67db36b6cfb1",
	"kea/standing":                     "ccd2f80edf9dfabb5ae03a399934fb02e998fa8428106ffb83b30d58be149912",
	"kea/gliding":                      "86e3dd6d08ed6d1d03acd0e0642ed65d990f7d9e9808754bb71f34b7e81c07fd",
	"kea/bones":                        "652fb696214ad101431a432634f67799ef79b1e05fd95ceeb9669b41f30a769c",
	"kea/outline":                      "bc281040a1de50df310030d63b9859d7a53c0f52281b89288372a8dae4667adf",
	"kea-young/standing":               "136687ae8072c7a1f2eb64c8b2aae047c26485c31728ca6947e59fcbc117c58e",
	"kea-young/gliding":                "af72a6f3b6871143a64d3b805b2f0dbfdab541711ce35ba077812cdaee4850ca",
	"kea-young/bones":                  "65cb0630a1b3441ad9530c294d00147eb5c0f69833c69edf80a79809dd3abdaa",
	"kea-young/outline":                "456327502b135ccb3188e39a72a8e3cbb61d5c0a25aab44e0f58b29e6b2afff0",
	"little-egret/standing":            "fe3a0bc80551b23b775cf35277aa14a22234a05d1d5d804840d42a119ba838a7",
	"little-egret/gliding":             "a25d403b076ae03a5940b0968b9863177520de1538abdf963cf646ef339df7f3",
	"little-egret/bones":               "f7e26b99fa7afd21932fdca886660009088a296d44840c31948cf1d70e8b6783",
	"little-egret/outline":             "dde9a46c36b29bc3222b5c6584719b4bcda84f842ecceb53373cae986b6a1324",
	"pacific-reef-heron/standing":      "642a2aae8f676797832c0b0f1e0114517e9c40ddea783e7c93e4f9e9a7631db0",
	"pacific-reef-heron/gliding":       "de3867e6a1323b19bbb11130550b37266ab25a7c5d7ff79f09829d0f8672c041",
	"pacific-reef-heron/bones":         "0bcdac7d996272fefeac052838517e4dd1ac9f89e8896a67121fe697788ba7ce",
	"pacific-reef-heron/outline":       "a91bdcc5cfe65158dc2aabf30ee38a0544154920e0211a701fe9196ab22f08b7",
	"shoebill/standing":                "ec93a5dc5e0b6b15fe3b105a85b37691e14702fa9d54c7cb852a154b0c7c792e",
	"shoebill/gliding":                 "1828f0ae41b6fb65989ec38ccc168371d73727637ea30485ac5d2ec4e7df9581",
	"shoebill/bones":                   "0fdde86568b47bac670a00cd04c06edf1e1a1d72a469ac8a6378e4d47ae027fc",
	"shoebill/outline":                 "04d1cabb090bb39096b1db2b7a127ec6f3d04da8d2c0a40767ce3136ccdec3ac",
	"turkey-vulture/standing":          "8b9f1a3b431c6a279108427e3c25a729f54a5973b29fe62985ba9dfc1735a532",
	"turkey-vulture/gliding":           "b53d1e4dbb34c1fa3c2c5eefaf19d176f3ce3da291ec40888a2f5c84c2a1f852",
	"turkey-vulture/bones":             "a29d5bcb1e321a34814e6ea59613acdebdae0ae8796fb4ad573bbd1a92137212",
	"turkey-vulture/outline":           "b5c85b6cfaf56dee9efc5838e16bc856f1fe186caf5ac56a7c75609eceb9b0aa",
	"white-tailed-tropicbird/standing": "b070a2cb8af0a9cfcf3df041d63b61bf44a8d672794e7045efc13be5e3835b5d",
	"white-tailed-tropicbird/gliding":  "803fca7f4c6f68a415520140a57d175b09165538edcbba45eaa52fd5508a596d",
	"white-tailed-tropicbird/bones":    "25560d21e6778f07925d6ae2472bbc81550d787a5fe3839797d429d0930363fe",
	"white-tailed-tropicbird/outline":  "57c5d2541ab102d81585d4e79d3ea29963ddeb16769ed0c74ca0e6ce59166129",
	"white-tern/standing":              "ac014c1f7a284bb8cc802e05eb65f764d2398b31ee43ee4f0d15ad69969e285b",
	"white-tern/gliding":               "c8e7a3a739ad731a37a31cb85d88847cd46a50dc7c264b819c239cbc60459435",
	"white-tern/bones":                 "8d28800bc645498e000b262aa594522ed473df565dee447fc4cab94fdebf2614",
	"white-tern/outline":               "ac90819b76c2f95a7e1a5b5986100481f4f50de735dc126b6a2715a0e72c234a",
	"yellow-legged-gull/standing":      "97bca36ca1f8ff34a25405e07e00804677e3e25505b2d46f8225e576ac6a7dbc",
	"yellow-legged-gull/gliding":       "e917cd47065069b9f16c5a7b81d5c273d1c86a15b594749f55a5b3bc7400ebe3",
	"yellow-legged-gull/bones":         "203f2d7b3adf126ff2d90fb25b9a0215ca0d97ba45c88eb4410cec141de21fd5",
	"yellow-legged-gull/outline":       "beeb95af009bf5780ae3a66266cd4398eb927cd635b724db70c32f5ecd04df44",
}

var allosaurusBaselineWitness = map[float64]string{
	0:   "d4e9b52430c2a175ea2a40f210b212e6f1af4d3e1cbacd63e5608658ac65a273",
	0.5: "7071fd04b9889b3324e64c4eab407696018c47a6700805fae30e8289d721b19e",
	1.5: "0128ed57851b79a9f808a3ae852a560101d9ec10e417d8e81684d31790fbcc5a",
}

// TestBirdAllosaurusBaselineWitness
//
//	tests: AllosaurusStudy
//	behaviour: every bird stance and three allosaurus times match their recorded shapes
//	ft:id=manufacture.bird_allosaurus_witness.bird_allosaurus_baseline_witness
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestBirdAllosaurusBaselineWitness(t *testing.T) {
	t.Parallel()
	for _, species := range birdRead.Species() {
		for _, stance := range birdStances {
			parts, _, err := birdThings(species, stance, sow(7), maths.Local())
			if err != nil {
				t.Fatal(err)
			}
			key := species + "/" + stance
			if got, want := birdAllosaurusWitness(parts), birdBaselineWitness[key]; got != want {
				t.Errorf("bird %s witness = %s; want %s", key, got, want)
			}
		}
	}
	for _, seconds := range []float64{0, .5, 1.5} {
		parts, err := AllosaurusStudy(seconds, maths.Local())
		if err != nil {
			t.Fatal(err)
		}
		if got, want := birdAllosaurusWitness(parts), allosaurusBaselineWitness[seconds]; got != want {
			t.Errorf("allosaurus %g witness = %s; want %s", seconds, got, want)
		}
	}
}
