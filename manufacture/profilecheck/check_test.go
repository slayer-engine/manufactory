package profilecheck

import (
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type numericRow struct {
	Values []struct{ Value float64 } `yaml:"values"`
	Triple [3]float64                `yaml:"triple"`
}

func TestProfileCheckRejectsWrongShapesAndDeepDocuments(t *testing.T) {
	typ := reflect.TypeOf(numericRow{})
	for name, raw := range map[string]string{
		"empty document":       "",
		"null document":        "---\n",
		"missing profiles":     "other: []\n",
		"mapping profiles":     "profiles: {}\n",
		"scalar values":        "profiles: [{values: 1, triple: [1,2,3]}]\n",
		"short array":          "profiles: [{values: [], triple: [1,2]}]\n",
		"scalar value entry":   "profiles: [{values: [1], triple: [1,2,3]}]\n",
		"missing nested value": "profiles: [{values: [{}], triple: [1,2,3]}]\n",
		"deeply nested":        "profiles:\n" + strings.Repeat("  - ", 102) + "1\n",
	} {
		t.Run(name, func(t *testing.T) {
			if err := NumbersPresent(name, []byte(raw), typ, nil); err == nil {
				t.Fatal("accepted malformed profile")
			}
		})
	}
	sections := []Section{{"figures", reflect.TypeOf(struct{ Value float64 }{})}}
	for _, raw := range []string{"other: {}\n", "species: []\n", "species: {fish: {figures: []}}\n", "species: {fish: {other: {}}}\n"} {
		if err := SpeciesNumbersPresent("species.yaml", []byte(raw), sections); err == nil {
			t.Fatalf("accepted malformed species: %q", raw)
		}
	}
	if Field(nil, "missing") != nil || Field(&yaml.Node{Kind: yaml.ScalarNode}, "missing") != nil {
		t.Fatal("found a field outside a mapping")
	}
}

func TestNumberCheckerGuardsRecursiveCalls(t *testing.T) {
	value := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: "1"}
	if err := checkProfileNumbers(value, reflect.TypeOf(float64(0)), value, "x", nil, 101); err == nil {
		t.Fatal("accepted excessively nested numeric input")
	}
	null := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
	if err := checkProfileNumbers(null, reflect.TypeOf(float64(0)), null, "x", nil, 0); err == nil {
		t.Fatal("accepted null numeric input")
	}
}
