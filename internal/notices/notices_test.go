package notices

import (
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
