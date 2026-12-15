package extensions

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// base is a good manifest as a map, for a case to change.
func base() map[string]any {
	return map[string]any{
		"protocol": []int{1}, "app": "explorer", "profile": []int{1},
		"id": "test", "version": "1.0.0",
		"name": map[string]string{"en": "Test"}, "about": map[string]string{"en": "A test."},
		"hooks":       []string{"files.command"},
		"permissions": []string{"file.facts", "ui.command"},
		"commands":    []map[string]any{{"id": "check", "scope": "folder", "label": map[string]string{"en": "Check"}}},
		"run":         map[string]any{"runtime": "node", "entry": "server.mjs"},
	}
}

// goodFiles are the files base names.
func goodFiles() FileMap { return FileMap{"server.mjs": []byte("//\n")} }

func manifestBytes(t *testing.T, m map[string]any) []byte {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// set is m with key set to v.
func set(m map[string]any, key string, v any) map[string]any {
	m[key] = v
	return m
}

// codes are the findings as "path: code (detail)", warnings marked.
func codes(fs []Finding) []string {
	out := make([]string, 0, len(fs))
	for _, f := range fs {
		s := f.String()
		if f.Warning {
			s = "warning " + s
		}
		out = append(out, s)
	}
	return out
}

func TestAGoodManifestHasNoFinding(t *testing.T) {
	c := CheckManifest(manifestBytes(t, base()), goodFiles())
	if len(c.Findings) > 0 || c.Refused() || c.Manifest.ID != "test" {
		t.Fatalf("findings %v", codes(c.Findings))
	}
}

// TestEachCheckFindsItsFault runs a manifest wrong in one way per case and
// expects exactly its findings.
func TestEachCheckFindsItsFault(t *testing.T) {
	cmd := func(extra map[string]any) []map[string]any {
		c := map[string]any{"id": "check", "scope": "files", "label": map[string]string{"en": "Check"}}
		for k, v := range extra {
			c[k] = v
		}
		return []map[string]any{c}
	}
	cases := map[string]struct {
		m     map[string]any
		files FileMap
		want  []string
	}{
		"not the schema's":       {set(base(), "id", "Not An Id"), goodFiles(), []string{"id: schema ('Not An Id' does not match pattern '^[a-z0-9][a-z0-9-]{0,39}$')"}},
		"no shared protocol":     {set(base(), "protocol", []int{2}), goodFiles(), []string{"protocol: versions"}},
		"no shared profile":      {set(base(), "profile", []int{9}), goodFiles(), []string{"profile: versions"}},
		"a command id twice":     {set(base(), "commands", append(cmd(nil), cmd(nil)...)), goodFiles(), []string{"commands[1].id: id-twice (check)"}},
		"a command's hook":       {set(set(base(), "commands", cmd(map[string]any{"hook": "source.find"})), "permissions", []string{"ui.command", "sources.claim"}), goodFiles(), []string{"commands[0].hook: hook-not-served (source.find)"}},
		"a command, no hook":     {set(base(), "hooks", []string{"view"}), goodFiles(), []string{"commands[0]: hook-not-served (files.command)"}},
		"a command not asked":    {set(base(), "permissions", []string{}), goodFiles(), []string{"hooks[0]: not-asked (ui.command)", "commands: not-asked (ui.command)"}},
		"a place without view":   {set(set(base(), "places", []map[string]any{{"id": "p", "in": "tab", "title": map[string]string{"en": "P"}}}), "permissions", []string{"ui.command", "ui.tab"}), goodFiles(), []string{"places[0]: hook-not-served (view)"}},
		"a place not asked":      {set(set(base(), "places", []map[string]any{{"id": "p", "in": "settings", "title": map[string]string{"en": "P"}}}), "hooks", []string{"files.command", "view"}), goodFiles(), []string{"places[0].in: not-asked (ui.settings)"}},
		"a preview not asked":    {set(set(set(base(), "places", []map[string]any{{"id": "p", "in": "viewer", "title": map[string]string{"en": "P"}, "wantsPreview": true}}), "hooks", []string{"files.command", "view"}), "permissions", []string{"ui.command", "ui.viewer"}), goodFiles(), []string{"warning places[0].wantsPreview: not-asked (file.preview)"}},
		"source.find not asked":  {set(set(base(), "hooks", []string{"files.command", "source.find"}), "sourceFind", map[string]any{"onDemand": true, "background": false}), goodFiles(), []string{"hooks[1]: not-asked (sources.claim)"}},
		"sourceFind not served":  {set(base(), "sourceFind", map[string]any{"onDemand": true, "background": false}), goodFiles(), []string{"sourceFind: hook-not-served (source.find)"}},
		"previews not served":    {set(base(), "previews", map[string]any{"version": 1, "formats": []string{".kra"}}), goodFiles(), []string{"previews: hook-not-served (file.preview)"}},
		"previews not asked":     {set(set(base(), "previews", map[string]any{"version": 1, "formats": []string{".kra"}}), "hooks", []string{"files.command", "file.preview"}), goodFiles(), []string{"hooks[1]: not-asked (file.path)"}},
		"no formats":             {set(set(base(), "hooks", []string{"files.command", "file.preview"}), "permissions", []string{"ui.command", "file.path"}), goodFiles(), []string{"hooks[1]: previews-none"}},
		"previews by docker":     {set(set(set(set(base(), "previews", map[string]any{"version": 1, "formats": []string{".kra"}}), "hooks", []string{"files.command", "file.preview"}), "permissions", []string{"ui.command", "file.path"}), "run", map[string]any{"runtime": "docker", "image": "ghcr.io/example/tool@sha256:" + strings.Repeat("0", 64), "port": 8080}), goodFiles(), []string{"previews: previews-docker"}},
		"an event not served":    {set(set(base(), "events", []string{"files.added"}), "permissions", []string{"ui.command", "events.files"}), goodFiles(), []string{"events[0]: hook-not-served (files.added)"}},
		"an event not wanted":    {set(set(base(), "hooks", []string{"files.command", "tags.changed"}), "permissions", []string{"ui.command", "events.tags"}), goodFiles(), []string{"hooks[1]: event-not-wanted (tags.changed)"}},
		"an event not asked":     {set(set(base(), "hooks", []string{"files.command", "files.moved"}), "events", []string{"files.moved"}), goodFiles(), []string{"hooks[1]: not-asked (events.files)"}},
		"a declared tag twice":   {set(base(), "tags", []map[string]string{{"name": "Dead link"}, {"name": "other"}, {"name": "dead link", "kind": "meta"}}), goodFiles(), []string{"tags[2].name: tag-twice (dead link)"}},
		"source hosts not asked": {set(base(), "declaresSourceHosts", true), goodFiles(), []string{"declaresSourceHosts: not-asked (file.sources)"}},
		"a later permission":     {set(base(), "permissions", []string{"ui.command", "files.create"}), goodFiles(), []string{"warning permissions[1]: later (files.create)"}},
		"a host that is not":     {set(base(), "declaresHosts", []string{"a..b", "-x.com", "ok.example.com"}), goodFiles(), []string{"declaresHosts[0]: host (a..b)", "declaresHosts[1]: host (-x.com)"}},
		"the entry missing":      {base(), FileMap{}, []string{"run.entry: file-missing (server.mjs)"}},
		"an entry per platform":  {set(base(), "run", map[string]any{"runtime": "exe", "entry": map[string]string{"windows-amd64": "bin/a.exe", "linux-amd64": "bin/a"}}), FileMap{"bin/a.exe": nil}, []string{"run.entry.linux-amd64: file-missing (bin/a)"}},
		"a component missing":    {set(base(), "components", []map[string]any{{"id": "c", "entry": "ui/c/index.html"}}), goodFiles(), []string{"components[0].entry: file-missing (ui/c/index.html)"}},
		"a key without locales":  {set(base(), "name", "%name%"), goodFiles(), []string{"locales-missing (locales/en.json)"}},
		"a key missing":          {set(base(), "name", "%name%"), withFile(goodFiles(), "locales/en.json", `{"other":"x"}`), []string{"name: key-missing (en:name)", "warning name: key-missing (cs:name)"}},
		"a key not in Czech":     {set(base(), "name", "%name%"), withFile(goodFiles(), "locales/en.json", `{"name":"Test"}`), []string{"warning name: key-missing (cs:name)"}},
		"a locales file invalid": {base(), withFile(goodFiles(), "locales/cs.json", `{"name":1}`), []string{"locales-invalid (locales/cs.json: name: got number, want string)"}},
		"the icon missing":       {set(base(), "icon", map[string]string{"file": "icon.svg"}), goodFiles(), []string{"icon.file: icon-missing (icon.svg)"}},
		"the icon unsafe":        {set(base(), "icon", map[string]string{"file": "icon.svg"}), withFile(goodFiles(), "icon.svg", `<svg><script>x</script></svg>`), []string{"warning icon.file: icon-picture (unsafe-svg)"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := codes(CheckManifest(manifestBytes(t, c.m), c.files).Findings)
			if !slices.Equal(got, c.want) {
				t.Errorf("findings\n %q\nwant\n %q", got, c.want)
			}
		})
	}
}

func withFile(m FileMap, name, body string) FileMap {
	m[name] = []byte(body)
	return m
}

func TestKeysAreResolvedPerLanguage(t *testing.T) {
	files := withFile(withFile(goodFiles(), "locales/en.json", `{"name":"Test"}`), "locales/cs.json", `{"name":"Zkouška"}`)
	c := CheckManifest(manifestBytes(t, set(base(), "name", "%name%")), files)
	if c.Refused() || len(c.Findings) > 0 {
		t.Fatalf("findings %v", codes(c.Findings))
	}
	got := Resolve(c.Manifest.Name, c.Locales)
	if got["en"] != "Test" || got["cs"] != "Zkouška" || len(got) != 2 {
		t.Errorf("resolved %v", got)
	}
	if got := Resolve(c.Manifest.About, c.Locales); got["en"] != "A test." {
		t.Errorf("words resolved %v", got)
	}
}

func TestWithoutFilesTheFilesAreNotChecked(t *testing.T) {
	m := set(set(base(), "name", "%name%"), "icon", map[string]string{"file": "icon.svg"})
	if c := CheckManifest(manifestBytes(t, m), nil); len(c.Findings) > 0 {
		t.Errorf("findings %v", codes(c.Findings))
	}
}

func TestAServedManifestAsksNothingMore(t *testing.T) {
	file := CheckManifest(manifestBytes(t, base()), goodFiles()).Manifest
	served := file
	served.Run = nil
	if fs := CheckServed(file, served); len(fs) > 0 {
		t.Fatalf("the same manifest served: %v", codes(fs))
	}
	served.ID, served.App = "other", "notes"
	served.Permissions = []string{"ui.command", "file.path"}
	served.Run = file.Run
	served.Name = Localised{Key: "name"}
	want := []string{"id: served-differs (other)", "app: served-differs (notes)", "permissions: served-asks-more (file.path)", "run: served-run", "name: served-key (name)"}
	if got := codes(CheckServed(file, served)); !slices.Equal(got, want) {
		t.Errorf("findings %q, want %q", got, want)
	}
}

// TestEveryUseCasePassesTheChecks holds the use cases of smidja-extensions
// to the checks after the schema, their files left out; a later one may
// ask what only a later app gives, as a warning.
func TestEveryUseCasePassesTheChecks(t *testing.T) {
	for _, c := range decodeTestdata[[]useCase](t, "use-cases/index.json") {
		if c.Later {
			continue
		}
		t.Run(c.ID, func(t *testing.T) {
			got := CheckManifest(readTestdata(t, "use-cases/"+c.ID+".manifest.json"), nil)
			if got.Refused() {
				t.Errorf("findings %v", codes(got.Findings))
			}
		})
	}
}

// TestTheExampleManifestPassesTheChecks holds the profile's example to the
// checks. known are its findings to fix in smidja-extensions: a settings
// place without ui.settings asked.
func TestTheExampleManifestPassesTheChecks(t *testing.T) {
	known := []string{"places[1].in: not-asked (ui.settings)"}
	got := codes(CheckManifest(readTestdata(t, "manifest.json"), nil).Findings)
	for _, g := range got {
		if !slices.Contains(known, g) {
			t.Errorf("finding %s", g)
		}
	}
}

// FuzzCheckManifest holds CheckManifest and ReadLocales to any bytes: no
// panic, and a manifest the schema refuses is refused.
func FuzzCheckManifest(f *testing.F) {
	f.Add([]byte(`{"protocol":[1],"app":"explorer","profile":[1],"id":"t","version":"1","name":"%n%","about":{"en":"a"},"hooks":["view"],"icon":{"file":"i.svg"}}`), []byte(`{"n":"N"}`))
	f.Add([]byte(`{}`), []byte(`[]`))
	f.Fuzz(func(t *testing.T, manifest, locale []byte) {
		files := FileMap{"locales/en.json": locale, "i.svg": locale}
		c := CheckManifest(manifest, files)
		if len(Validate("manifest", manifest)) > 0 && !c.Refused() {
			t.Fatalf("a manifest the schema refuses passed: %q", manifest)
		}
		if !c.Refused() && c.Manifest.App != AppID {
			t.Fatalf("a manifest for %q passed", c.Manifest.App)
		}
	})
}
