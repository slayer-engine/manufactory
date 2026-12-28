// Package garments is the wardrobe: every garment's file, kept in the folder
// its kind path names, and an outfit's list of what somebody wears.
package garments

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// ErrGarment is a garment that does not hang in the wardrobe.
var ErrGarment = errors.New("wardrobe/garments: no such garment")

// kept is every garment's file.
//
//go:embed tops overalls dresses sportswear trousers outerwear accessories
var kept embed.FS

// book is every garment's file by its name, found once.
var book = sync.OnceValues(func() (map[string]string, error) {
	files := map[string]string{}
	err := fs.WalkDir(kept, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path.Ext(file) != ".yaml" {
			return err
		}
		name := strings.TrimSuffix(path.Base(file), ".yaml")
		if other, twice := files[name]; twice {
			return fmt.Errorf("%w: %s and %s have one name", ErrGarment, other, file)
		}
		files[name] = file
		return nil
	})
	return files, err
})

// likeMost is how many garments deep one may be cut like another.
const likeMost = 4

// Named is a garment of the wardrobe.
func Named(name string) (*pattern.Garment, error) { return named(name, likeMost) }

// named reads a garment over the one it is cut like, so many deep.
func named(name string, deep int) (*pattern.Garment, error) {
	if deep == 0 {
		return nil, fmt.Errorf("%w: %q is cut like another, that is like another, too far to follow", ErrGarment, name)
	}
	files, err := book()
	if err != nil {
		return nil, err
	}
	file, ok := files[name]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrGarment, name)
	}
	raw, err := kept.ReadFile(file)
	if err != nil {
		return nil, err
	}
	like, err := pattern.Like(raw)
	if err != nil || like == "" {
		return pattern.Read(name, raw)
	}
	first, err := named(like, deep-1)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return pattern.ReadOver(first, name, raw)
}

// Kinds is every garment's kind path, by its name.
func Kinds() (map[string]string, error) {
	files, err := book()
	if err != nil {
		return nil, err
	}
	kinds := map[string]string{}
	for name, file := range files {
		kinds[name] = "clothing/garments/" + strings.TrimSuffix(file, ".yaml")
	}
	return kinds, nil
}
