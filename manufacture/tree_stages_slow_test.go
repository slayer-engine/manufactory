//go:build slow

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// TestStagedTreeAliasesMatchNamedKinds
//
//	tests: StagedTree, WithSeason, KindNamed, Line
//	behaviour: each staged tree alias resolves to the same named kind or seasonal variant
//	added: 2026-12-20
//
//	ft:id=manufacture.tree_stages.staged_tree_aliases_match_named_kinds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;short-gated;build-tags:slow
//	ft:objective=none
func TestStagedTreeAliasesMatchNamedKinds(t *testing.T) {
	plane, err := StagedTree(planeSpecies)
	if err != nil {
		t.Fatal(err)
	}
	rows := []struct {
		species string
		stage   TreeStage
		kind    string
		season  string
	}{
		{yoshinoSpecies, TreeStage{Leaves: LeafDormant}, "yoshino-cherry-bare", ""},
		{yoshinoSpecies, TreeStage{Leaves: LeafDormant, Bloom: BloomOpen}, "yoshino-cherry", ""},
		{elmSpecies, TreeStage{Leaves: LeafDormant}, "american-elm-bare", ""},
		{elmSpecies, TreeStage{Leaves: LeafFull}, "american-elm", ""},
		{elmSpecies, TreeStage{Leaves: LeafColouring}, "american-elm-autumn", ""},
		{planeSpecies, TreeStage{Leaves: LeafDormant}, "", "winter"},
		{planeSpecies, TreeStage{Leaves: LeafFull}, "", "summer"},
		{planeSpecies, TreeStage{Leaves: LeafColouring}, "", "autumn"},
	}
	for _, row := range rows {
		want, err := WithSeason(plane, row.season)
		if row.kind != "" {
			want, err = KindNamed(row.kind)
		}
		if err != nil {
			t.Fatal(err)
		}
		staged := stagedTree(t, row.species, row.stage)
		if testing.Short() {
			_ = want
			_ = staged
			continue
		}
		if Line(staged, stagedSeed, nil) != Line(want, stagedSeed, nil) {
			t.Errorf("%s at %v is not %s%s", row.species, row.stage, row.kind, row.season)
		}
	}
}
