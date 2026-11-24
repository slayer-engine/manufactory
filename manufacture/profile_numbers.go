package manufacture

import (
	"bytes"
	"fmt"
	"io"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

// profileNumbersPresent checks presence before decoding into value fields:
// yaml's null otherwise silently becomes an indistinguishable zero or false.
// Optional pointer blocks can be omitted, but not supplied as null.
func profileNumbersPresent(file string, raw []byte, profileType reflect.Type, optional func(*yaml.Node, string) bool) error {
	var document yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	if err := decoder.Decode(&document); err != nil {
		return err
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		if err != nil {
			return fmt.Errorf("%s: trailing YAML: %w", file, err)
		}
		return fmt.Errorf("%s: multiple YAML documents", file)
	}
	if len(document.Content) != 1 {
		return fmt.Errorf("%s: invalid profile book", file)
	}
	visits := 0
	if err := checkProfileNodes(document.Content[0], "", 0, &visits); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	profiles := profileAlias(profileField(document.Content[0], "profiles"))
	if profiles == nil || profiles.Kind != yaml.SequenceNode {
		return fmt.Errorf("%s: profiles must be a sequence", file)
	}
	for i, node := range profiles.Content {
		if err := checkProfileNumbers(node, profileType, node, "", optional, 0); err != nil {
			return fmt.Errorf("%s: profile %d: %w", file, i+1, err)
		}
	}
	return nil
}

func profileField(node *yaml.Node, key string) *yaml.Node {
	node = profileAlias(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

// Null may silently disappear even in optional strings or arrays of strings.
// Merge keys are refused so presence checks cannot disagree with the decoder.
func checkProfileNodes(node *yaml.Node, path string, depth int, visits *int) error {
	*visits++
	if *visits > 100000 {
		return fmt.Errorf("profile YAML exceeds its node budget")
	}
	if depth > 100 {
		return fmt.Errorf("profile nesting too deep at %s", path)
	}
	if node.Kind == yaml.AliasNode {
		return checkProfileNodes(node.Alias, path, depth+1, visits)
	}
	if node.Tag == "!!null" {
		return fmt.Errorf("null field %s", path)
	}
	switch node.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Tag == "!!merge" {
				return fmt.Errorf("YAML merge keys are not supported at %s", path)
			}
			child := key.Value
			if path != "" {
				child = path + "." + child
			}
			if err := checkProfileNodes(node.Content[i+1], child, depth+1, visits); err != nil {
				return err
			}
		}
	case yaml.SequenceNode:
		for i, child := range node.Content {
			if err := checkProfileNodes(child, fmt.Sprintf("%s[%d]", path, i), depth+1, visits); err != nil {
				return err
			}
		}
	}
	return nil
}

func profileAlias(node *yaml.Node) *yaml.Node {
	for i := 0; node != nil && node.Kind == yaml.AliasNode && i < 100; i++ {
		node = node.Alias
	}
	return node
}

func profileHasCheckedValues(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Float64:
		return true
	case reflect.Ptr, reflect.Array, reflect.Slice:
		return profileHasCheckedValues(t.Elem())
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.IsExported() && profileHasCheckedValues(f.Type) {
				return true
			}
		}
	}
	return false
}

func checkProfileNumbers(node *yaml.Node, t reflect.Type, profile *yaml.Node, path string, optional func(*yaml.Node, string) bool, depth int) error {
	if !profileHasCheckedValues(t) {
		return nil
	}
	if node == nil {
		if t.Kind() == reflect.Ptr || t.Kind() == reflect.Bool || (optional != nil && optional(profile, path)) {
			return nil
		}
		return fmt.Errorf("missing numeric field %s", path)
	}
	if depth > 100 {
		return fmt.Errorf("profile nesting too deep at %s", path)
	}
	if node.Kind == yaml.AliasNode {
		return checkProfileNumbers(node.Alias, t, profile, path, optional, depth+1)
	}
	if node.Tag == "!!null" {
		return fmt.Errorf("null field %s", path)
	}
	if t.Kind() == reflect.Ptr {
		return checkProfileNumbers(node, t.Elem(), profile, path, optional, depth+1)
	}
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Float64:
		return nil // The strict decoder checks the scalar type.
	case reflect.Array, reflect.Slice:
		if node.Kind != yaml.SequenceNode || (t.Kind() == reflect.Array && len(node.Content) != t.Len()) {
			return fmt.Errorf("invalid numeric sequence %s", path)
		}
		for i, child := range node.Content {
			if err := checkProfileNumbers(child, t.Elem(), profile, fmt.Sprintf("%s[%d]", path, i), optional, depth+1); err != nil {
				return err
			}
		}
	case reflect.Struct:
		if node.Kind != yaml.MappingNode {
			return fmt.Errorf("invalid numeric block %s", path)
		}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() || !profileHasCheckedValues(f.Type) {
				continue
			}
			key := strings.Split(f.Tag.Get("yaml"), ",")[0]
			if key == "" {
				key = strings.ToLower(f.Name)
			}
			childPath := key
			if path != "" {
				childPath = path + "." + key
			}
			if err := checkProfileNumbers(profileField(node, key), f.Type, profile, childPath, optional, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}
