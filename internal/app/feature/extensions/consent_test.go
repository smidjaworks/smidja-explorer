package extensions

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/datafiles"
	"reflib/internal/extensions"
	"reflib/internal/extensions/pack"

	c "reflib/internal/contracts"
)

// exePackage writes a package of the extension "lookup" at version whose
// program lookup.exe is started with arg, and gives its path; the rig's
// platform finds the program where it is unpacked.
func (r *toolRig) exePackage(t *testing.T, version, arg string) string {
	t.Helper()
	m := `{"protocol":[1],"app":"explorer","profile":[1],"id":"lookup","version":"` + version + `",` +
		`"name":{"en":"Lookup"},"about":{"en":"A test."},"hooks":["files.command"],"permissions":["` + extensions.PermCommand + `"],` +
		`"commands":[{"id":"check","scope":"folder","label":{"en":"Check"}}],` +
		`"run":{"runtime":"exe","entry":"lookup.exe","args":["` + arg + `","{port}"]}}`
	data, err := pack.Build(map[string][]byte{"extension.json": []byte(m), "lookup.exe": []byte("program " + version)}, keyA)
	must(t, err)
	path := filepath.Join(t.TempDir(), "lookup-"+version+".smidja-extension")
	must(t, os.WriteFile(path, data, 0o644))
	exe := filepath.Join(r.data, datafiles.ExtensionDir("lookup"), version, "lookup.exe")
	r.plat.Found[exe] = c.FoundProgram{Path: exe}
	return path
}

// updated has the package at path installed as the update of "lookup".
func (r *toolRig) updated(t *testing.T, path string) {
	t.Helper()
	_, err := r.x.ReviewFile(tctx, path)
	must(t, err)
	must(t, r.x.Update(tctx, "lookup", nil))
}

// An update and Go back move a package's program to another folder of its
// versions: the same command, still agreed to. One started otherwise is
// off until the owner agrees.
func TestAnUpdateOfAProgramStaysAgreed(t *testing.T) {
	t.Parallel()
	r, _ := newToolRig(t, exeRun())
	_, err := r.x.AddPackage(tctx, r.exePackage(t, "0.1.0", "-listen"))
	must(t, err)
	agree(t, r.x, "lookup", nil)
	must(t, r.x.Switch(tctx, "lookup", true))
	stays := func(when string) {
		t.Helper()
		if err := r.x.Switch(tctx, "lookup", true); err != nil {
			t.Errorf("%s: %v", when, err)
		}
		e, err := r.lib.Extension(tctx, "lookup")
		must(t, err)
		if v := r.x.View(tctx, e); !v.On || v.Run.Command == "" || v.Run.Agreed != v.Run.Command {
			t.Errorf("%s: on %v, agreed %q, command %q", when, v.On, v.Run.Agreed, v.Run.Command)
		}
	}
	r.updated(t, r.exePackage(t, "0.2.0", "-listen"))
	stays("after the update")
	must(t, r.x.GoBack(tctx, "lookup"))
	stays("after Go back")

	r.updated(t, r.exePackage(t, "0.3.0", "-other"))
	if err := r.x.Switch(tctx, "lookup", true); reason(err) != api.ReasonExtensionChanged {
		t.Fatalf("another argument stayed agreed: %v", err)
	}
	now, err := r.x.ReviewNow(tctx, "lookup")
	must(t, err)
	if v := now.Extension; v.On || v.Run.Agreed == v.Run.Command {
		t.Errorf("on %v, agreed %q, command %q", v.On, v.Run.Agreed, v.Run.Command)
	}
}

// Only a version's own folder is one of the versions.
func TestVersionFolderNames(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{
		"0.1.0": true, "1.2.3-rc.1": true, "0.1.0~1": true, "0.1.0~12": true,
		"": false, "evil": false, "0.1.0~": false, "0.1.0~x": false, `evil\0.1.0`: false, `0.1.0~1\evil`: false, "0.1.0 ": false,
	} {
		if got := versionFolder(name); got != want {
			t.Errorf("versionFolder(%q) = %v", name, got)
		}
	}
}
