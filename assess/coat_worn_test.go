// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/clothing"
	"github.com/slayer-engine/scrith/maths"
)

// TestTheMadeCoatFitsItsWearer
//
//	tests: CoatSubject, CoatSuite, clothing.Peacoat.Dress
//	behaviour: the made kind has no skin through, tight cloth or floating button
//	ft:id=assess.coat.the_made_coat_fits_its_wearer
//	ft:role=regression
//	ft:inputs=seeded-rng:1
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheMadeCoatFitsItsWearer(test *testing.T) {
	kind, err := manufacture.KindNamed("adult-human-male-peacoat")
	if err != nil {
		test.Fatal(err)
	}
	made, err := manufacture.Make(kind, manufacture.Sow(1))
	if err != nil {
		test.Fatal(err)
	}
	worn, err := made.Things(maths.Local())
	if err != nil {
		test.Fatal(err)
	}
	subject, err := assess.CoatSubject(worn, clothing.DefaultPeacoat())
	if err != nil {
		test.Fatal(err)
	}
	suite, err := assess.CoatSuite()
	if err != nil {
		test.Fatal(err)
	}
	report, err := suite.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	for _, found := range report.Findings() {
		test.Errorf("%s: %s", found.Code, found.Message)
	}
}
