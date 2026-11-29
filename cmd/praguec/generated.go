package main

import (
	"slices"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/load"
	"github.com/praguedb/praguec/internal/mod"
)

// generated is what `generate` writes: every declaration of the named files,
// and of the files they import, those each file's mode allows.
//
//	none  nothing of the file, even what a named file uses -- the consumer
//	      has those types already, from a package
//	used  what a named file reaches: its members' types (enums, records,
//	      structs, unions and their discriminants), the targets its foreign
//	      keys name, and what those reach in turn; not a view's source unless
//	      something else needs it
//	all   every declaration of the file
//
// A file's mode is --imports when given, else the generate= on the root's
// require of the module it came from. Under a prague.mod the default is none:
// a run generates exactly the files it was given, and everything they import,
// of this repository or another, comes from the project or package that
// generates it. Without one it is used, as before modules. decls is the set
// C# emits one by one; files is the set of files holding one, which Go and
// Rust emit whole.
func generated(schema *check.Schema, res *load.Result, modular bool, imports string) (decls map[*check.Decl]bool, files map[string]bool) {
	mode := func(f *check.File) string {
		if imports != "" {
			return imports
		}
		m := res.Modules[f.Path]
		if m != nil && !m.Own && m.Generate != "" {
			return m.Generate
		}
		if modular {
			return "none"
		}
		return "used"
	}
	decls, files = map[*check.Decl]bool{}, map[string]bool{}
	var visit func(d *check.Decl)
	visit = func(d *check.Decl) {
		if d == nil || decls[d] || d.File == nil {
			return
		}
		if !slices.Contains(res.Targets, d.File.Path) && mode(d.File) == "none" {
			return
		}
		decls[d] = true
		files[d.File.Path] = true
		var typ func(t check.Type)
		typ = func(t check.Type) {
			if t.Kind == check.TypeDecl {
				visit(t.Decl)
			}
			for _, a := range t.Args {
				typ(a)
			}
		}
		for _, m := range d.Members {
			typ(m.Type)
			for _, r := range m.Relations {
				if r.Via != nil {
					visit(r.Via)
				} else {
					visit(r.Target)
				}
			}
		}
		visit(d.Discriminant)
		for _, a := range d.Arms {
			if a.Type != nil {
				typ(*a.Type)
			}
		}
	}
	for _, f := range schema.Files {
		named := slices.Contains(res.Targets, f.Path)
		if named || mode(f) == "all" {
			for _, d := range f.Decls {
				visit(d)
			}
		}
	}
	return decls, files
}

// importModes is the --imports values: a require's generate= modes.
var importModes = mod.GenerateModes
