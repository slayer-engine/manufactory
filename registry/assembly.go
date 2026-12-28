package registry

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture"
)

// The sorts of a built thing a scene's recipe takes its identity from.
// An assembly is a gadget described by a profile of parts; an engine is
// a V-engine described by a profile of banks and cylinders.
const (
	sortAssembly = "assembly"
	sortEngine   = "engine"
)

// propulsionFolder is where the embedded assemblies are kept, and
// planetaryStudy is the one library profile a scene builds on its own.
const (
	propulsionFolder = "propulsion"
	planetaryStudy   = "libraries/planetary-stage-study.yaml"
)

// yamlSuffix ends the name of every profile file.
const yamlSuffix = ".yaml"

// Source is the profile an assembly or engine is built from, and the
// libraries it read, as a recipe takes its identity from them: the label
// of each is where it is kept in manufactory's own embedded files.
type Source struct {
	Label     string
	Raw       []byte
	Libraries []Library
}

// Library is a library profile a profile read, by label and bytes.
type Library struct {
	Label string
	Raw   []byte
}

// assemblyFiles is the embedded file of every assembly, by its short
// name: the profiles of the propulsion folder and the planetary study.
var assemblyFiles = sync.OnceValues(func() (map[string]string, error) {
	assets := manufacture.GadgetAssemblyAssets()
	listed, err := fs.ReadDir(assets, propulsionFolder)
	if err != nil {
		return nil, fmt.Errorf("registry: the assemblies are not "+
			"embedded: %w", err)
	}
	files := map[string]string{}
	for _, file := range listed {
		name, isProfile := strings.CutSuffix(file.Name(), yamlSuffix)
		if isProfile && !file.IsDir() {
			files[name] = path.Join(propulsionFolder, file.Name())
		}
	}
	study := path.Join(propulsionFolder, planetaryStudy)
	files[strings.TrimSuffix(path.Base(study), yamlSuffix)] = study
	return files, nil
})

// assemblyEntries are the entry makers of the assemblies.
func assemblyEntries() (map[string]entryMaker, error) {
	files, err := assemblyFiles()
	if err != nil {
		return nil, err
	}
	makers := make(map[string]entryMaker, len(files))
	for name, file := range files {
		makers[name] = func(row nameRow) *Entry {
			entry := assemblyEntry(row, file)
			entry.file = file
			return entry
		}
	}
	return makers, nil
}

// assemblyEntry is the entry of one assembly: a machine whose profile is
// read when it is built, as the gadget assembly reader reads it.
func assemblyEntry(row nameRow, file string) *Entry {
	entry := newEntry(row, machine(UnknownAnswer[[]string](reasonNoPowers)),
		func(options Options) (manufacture.Kind, error) {
			kind, _, err := readAssembly(file, options.Component)
			return kind, err
		})
	entry.sort = sortAssembly
	entry.source = func(options Options) (Source, error) {
		_, source, err := readAssembly(file, options.Component)
		return source, err
	}
	return entry
}

// readAssembly builds the assembly of an embedded file, or the
// component of it a scene names, and says what it was read from: the
// profile and every library it asked for.
func readAssembly(file, component string) (manufacture.Kind, Source, error) {
	assets := manufacture.GadgetAssemblyAssets()
	raw, err := fs.ReadFile(assets, file)
	if err != nil {
		return manufacture.Kind{}, Source{}, fmt.Errorf("registry: "+
			"assembly %s: %w", file, err)
	}
	source := Source{Label: file, Raw: raw}
	kind, err := manufacture.ReadGadgetAssemblyWithLibraries(file, raw,
		component, func(relative string) ([]byte, error) {
			name := path.Join(path.Dir(file), relative)
			library, err := fs.ReadFile(assets, name)
			if err == nil {
				source.Libraries = append(source.Libraries,
					Library{Label: name, Raw: library})
			}
			return library, err
		})
	return kind, source, err
}

// Source is the profile the entry is built from, for the options asked,
// which a recipe takes its identity from. An entry that is neither an
// assembly nor an engine has none.
func (entry *Entry) Source(options Options) (Source, error) {
	if entry.source == nil {
		return Source{}, fmt.Errorf("registry: %q is built from no profile",
			entry.names.Short)
	}
	return entry.source(options)
}

// FindAssembly is the entry of an assembly, by short name. It refuses a
// name of anything else.
func (found *Registry) FindAssembly(name string) (*Entry, error) {
	return found.findSort(sortAssembly, name)
}

// FindEngine is the entry of a V-engine, by short name. It refuses a
// name of anything else.
func (found *Registry) FindEngine(name string) (*Entry, error) {
	return found.findSort(sortEngine, name)
}

// findSort is the entry of a name, if it is of the sort asked for.
func (found *Registry) findSort(sort, name string) (*Entry, error) {
	entry, known := found.Named(name)
	if !known {
		return nil, fmt.Errorf("registry: no %s named %q", sort, name)
	}
	if entry.sort != sort {
		return nil, fmt.Errorf("registry: %q is a %s, not an %s", name,
			entry.kind, sort)
	}
	return entry, nil
}
