package catalogue

import (
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

// target is the target of a markdown link or picture, inside its brackets.
var target = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// links is every page of the catalogue, by its path from here, and the
// files inside the catalogue that each one links to. A link to the web,
// to a place on the same page, or out of the catalogue is not counted.
func links(t *testing.T, root fs.FS) map[string][]string {
	t.Helper()
	pages := map[string][]string{}
	err := fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path.Ext(name) != ".md" {
			return err
		}
		body, err := fs.ReadFile(root, name)
		if err != nil {
			return err
		}
		pages[name] = []string{}
		for _, found := range target.FindAllStringSubmatch(string(body), -1) {
			file, _, _ := strings.Cut(found[1], "#")
			if file == "" || strings.Contains(file, "://") {
				continue
			}
			at := path.Join(path.Dir(name), file)
			if at == ".." || strings.HasPrefix(at, "../") {
				continue
			}
			pages[name] = append(pages[name], at)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return pages
}

// TestEveryLinkLeadsToAFile checks that each file a page links to, a
// picture or another page, is in the catalogue.
func TestEveryLinkLeadsToAFile(t *testing.T) {
	root := os.DirFS(".")
	for page, files := range links(t, root) {
		for _, file := range files {
			if _, err := fs.Stat(root, file); err != nil {
				t.Errorf("%s links to %s, which is not there", page, file)
			}
		}
	}
}

// TestEveryPictureIsOnAPage checks that no picture in images is left off
// every page, since each one is carried in every clone of the repository.
func TestEveryPictureIsOnAPage(t *testing.T) {
	root := os.DirFS(".")
	shown := map[string]bool{}
	for _, files := range links(t, root) {
		for _, file := range files {
			shown[file] = true
		}
	}
	pictures, err := fs.Glob(root, "images/*")
	if err != nil {
		t.Fatal(err)
	}
	if len(pictures) == 0 {
		t.Fatal("images holds no pictures")
	}
	for _, picture := range pictures {
		if !shown[picture] {
			t.Errorf("%s is on no page", picture)
		}
	}
}

// pixelChunks is every chunk a picture here may hold: its header, palette,
// transparency, pixels and end. None of them is text.
var pixelChunks = map[string]bool{"IHDR": true, "PLTE": true, "tRNS": true, "IDAT": true, "IEND": true}

// chunks is the chunk types of a PNG in order, or an error when it is not
// one.
func chunks(body []byte) ([]string, error) {
	const signature = "\x89PNG\r\n\x1a\n"
	if !strings.HasPrefix(string(body), signature) {
		return nil, errors.New("not a PNG")
	}
	var kinds []string
	for at := len(signature); at < len(body); {
		if at+8 > len(body) {
			return nil, errors.New("a chunk is cut short")
		}
		size := int(binary.BigEndian.Uint32(body[at:]))
		kinds = append(kinds, string(body[at+4:at+8]))
		at += 12 + size
		if at > len(body) {
			return nil, errors.New("a chunk is cut short")
		}
	}
	return kinds, nil
}

// TestPicturesHoldOnlyPixels checks that every picture holds no chunk but
// pixelChunks. The release sweep does not read images, since compressed
// pixels read as text match words by chance; this is what makes that safe.
func TestPicturesHoldOnlyPixels(t *testing.T) {
	root := os.DirFS(".")
	pictures, err := fs.Glob(root, "images/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, picture := range pictures {
		body, err := fs.ReadFile(root, picture)
		if err != nil {
			t.Fatal(err)
		}
		kinds, err := chunks(body)
		if err != nil {
			t.Errorf("%s: %v", picture, err)
			continue
		}
		for _, kind := range kinds {
			if !pixelChunks[kind] {
				t.Errorf("%s holds a %s chunk", picture, kind)
			}
		}
	}
}

// TestChunksFindsTextAndRefusesWhatIsNotAPNG checks chunks against a
// picture with a text chunk, one cut short, and a file that is no PNG.
func TestChunksFindsTextAndRefusesWhatIsNotAPNG(t *testing.T) {
	chunk := func(kind string, data string) string {
		size := make([]byte, 4)
		binary.BigEndian.PutUint32(size, uint32(len(data)))
		return string(size) + kind + data + "\x00\x00\x00\x00"
	}
	png := "\x89PNG\r\n\x1a\n" + chunk("IHDR", "0123456789abc") +
		chunk("tEXt", "Author\x00someone") + chunk("IEND", "")
	kinds, err := chunks([]byte(png))
	if err != nil || strings.Join(kinds, " ") != "IHDR tEXt IEND" {
		t.Errorf("chunks = %q, %v; want IHDR tEXt IEND", kinds, err)
	}
	if _, err := chunks([]byte(png[:len(png)-3])); err == nil {
		t.Error("a picture cut short was read whole")
	}
	if _, err := chunks([]byte("GIF89a")); err == nil {
		t.Error("a GIF was read as a PNG")
	}
}

// TestLinksSkipsTheWebAndWhatIsOutside checks that the walk counts a
// picture and a page inside the catalogue, and leaves out a web address,
// a place on the same page and a file above the catalogue, so the two
// tests above check only what is the catalogue's own.
func TestLinksSkipsTheWebAndWhatIsOutside(t *testing.T) {
	root := fstest.MapFS{
		"groups/birds.md": {Data: []byte("![a](../images/a.png) [b](../trees.md#top) " +
			"[c](https://example.org/c.png) [d](#here) [e](../../README.md)")},
	}
	got := links(t, root)["groups/birds.md"]
	want := []string{"images/a.png", "trees.md"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("links = %q, want %q", got, want)
	}
}
