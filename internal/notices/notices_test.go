package notices

import (
	"os"
	"path/filepath"
	"testing"
)

// Every Go module compiled into the app and every npm package the UI ships
// is in the embedded notices, at the version the build uses, with a text.
// When this fails, run `wails3 task notices` and commit licences.json.
func TestEveryDependencyIsInTheNotices(t *testing.T) {
	set, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, c := range set.Components {
		have[c.Part+" "+c.Name+" "+c.Version] = true
		if set.Texts[c.Text] == "" || c.Licence == "" {
			t.Errorf("%s %s has no licence or no text", c.Name, c.Version)
		}
	}
	root := filepath.Join("..", "..")
	mods, err := GoModules(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(mods) == 0 {
		t.Fatal("go list found no modules")
	}
	for _, m := range mods {
		if !have[PartGo+" "+m.Path+" "+m.Version] {
			t.Errorf("the Go module %s %s is not in the notices: run wails3 task notices", m.Path, m.Version)
		}
	}
	pkgs, err := NpmPackages(filepath.Join(root, "frontend"))
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) == 0 {
		t.Fatal("the lock file has no production package")
	}
	for _, p := range pkgs {
		if !have[PartNpm+" "+p.Name+" "+p.Version] {
			t.Errorf("the npm package %s %s is not in the notices: run wails3 task notices", p.Name, p.Version)
		}
	}
}

func TestDetect(t *testing.T) {
	for text, want := range map[string]string{
		"Permission is hereby granted, free of charge, to any person":               "MIT",
		"Redistribution and use in source and binary forms ... Neither the name of": "BSD-3-Clause",
		"Redistribution and use in source and binary forms, with or without":        "BSD-2-Clause",
		"Apache License\nVersion 2.0, January 2004":                                 "Apache-2.0",
		"Permission to use, copy, modify, and/or distribute this software for any":  "ISC",
		"Something written by hand":                                                 "See the text",
	} {
		if got := detect(text); got != want {
			t.Errorf("%q: got %s, want %s", text, got, want)
		}
	}
}

// A module's folder with a licence of its own is listed once beside the
// module, also when the compiled package lies deeper; one without is not.
func TestNestedLicencesAreFound(t *testing.T) {
	root := t.TempDir()
	pkg := filepath.Join(root, "internal", "taken", "pkg")
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{root, filepath.Dir(pkg)} {
		if err := os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("text"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	found := map[string]Module{}
	mod := Module{Path: "example.com/mod", Version: "v1.0.0", Dir: root}
	for _, dir := range []string{root, pkg} {
		if err := addNested(found, mod, dir); err != nil {
			t.Fatal(err)
		}
	}
	want := Module{Path: "example.com/mod/internal/taken", Version: "v1.0.0", Dir: filepath.Dir(pkg)}
	if len(found) != 1 || found[want.Path] != want {
		t.Errorf("got %v, want only %v", found, want)
	}
}
