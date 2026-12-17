package app

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"reflib/internal/app/apptest"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/app/feature/exchanges"
	"reflib/internal/app/feature/extensionmarket"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/app/feature/filegrouping"
	"reflib/internal/app/feature/folderimport"
	"reflib/internal/app/feature/guidetab"
	"reflib/internal/app/feature/lookalikes"
	"reflib/internal/app/feature/metafiles"
	"reflib/internal/app/feature/modelmanager"
	"reflib/internal/app/feature/origins"
	"reflib/internal/app/feature/outside"
	"reflib/internal/app/feature/palettes"
	"reflib/internal/app/feature/sequencing"
	"reflib/internal/app/feature/undo"
	"reflib/internal/app/feature/updates"
)

// Nothing marked NSFW leaks while the switch is off (ADR 0079): a walk of
// every method of every service the window calls. Each is either called
// here, on a library with marked files and one without, and must answer
// the same on both; or is named in leftOut with the reason it shows no
// file. A new method of a service fails the test until it is put in one of
// the two.

// leakServices are the services of the shell, by the constructor it makes
// them with.
func leakServices(k *Core) map[string]any {
	return map[string]any{
		"NewAppService": NewAppService("dev", nil, k), "NewNavService": browse.NewNavService(k.Browser),
		"NewLibraryService": NewLibraryService(k), "NewTagService": NewTagService(k), "NewNsfwService": NewNsfwService(k),
		"NewSettingsService": NewSettingsService(k), "NewJobService": NewJobService(k),
		"NewFileOpsService": browse.NewFileOpsService(k.Browser), "NewPinService": browse.NewPinService(k.Browser),
		"NewSourceService": origins.NewSourceService(k.Origins), "NewReviewService": NewReviewService(k),
		"NewViewService": browse.NewViewService(k.Browser), "NewCollectionService": browse.NewCollectionService(k.Browser),
		"NewUndoService": undo.NewUndoService(k.Undoing), "NewExportService": exchanges.NewExportService(k.Exchanges),
		"NewLookalikeService": lookalikes.NewLookalikeService(k.Lookalikes), "NewFacesService": NewFacesService(k),
		"NewRoleService": NewRoleService(k), "NewFileLogService": undo.NewFileLogService(k.Undoing),
		"NewFolderImportService": folderimport.NewFolderImportService(k.Importing),
		"NewStorageService":      datafolder.NewStorageService(k.Data), "NewOutsideService": outside.NewOutsideService(k.Outside),
		"NewPaletteService":   palettes.NewPaletteService(k.Base, func() []string { return []string{"png"} }),
		"NewFileGroupService": filegrouping.NewFileGroupService(k.Base),
		"NewSequenceService":  sequencing.NewSequenceService(k.Sequencing),
		"NewMetadataService":  metafiles.NewMetadataService(k.Metafiles), "NewDescribeService": NewDescribeService(k),
		"NewDescriptionsService": NewDescriptionsService(k), "NewSuggestService": NewSuggestService(k),
		"NewServerService": NewServerService(k), "NewAssistantService": NewAssistantService(k),
		"NewPrivacyService": NewPrivacyService(k), "NewWorkService": NewWorkService(k),
		"NewUpdatesService":         (*updates.UpdatesService)(nil),
		"NewExtensionService":       extensions.NewExtensionService(k.Extensions),
		"NewExtensionMarketService": extensionmarket.NewExtensionMarketService(k.Market),
		"NewService":                (*modelmanager.Service)(nil),
		"NewGuideService":           (*guidetab.GuideService)(nil),
	}
}

func TestEveryServiceOfTheShellIsWalked(t *testing.T) {
	t.Parallel()
	source, err := os.ReadFile("../shell/shell.go")
	must(t, err)
	k := newLeakRig(t, false).core
	have := leakServices(k)
	var made []string
	for _, m := range regexp.MustCompile(`application\.NewService\(\w+\.(New\w*Service)\(`).FindAllStringSubmatch(string(source), -1) {
		made = append(made, m[1])
		if have[m[1]] == nil {
			t.Errorf("the shell registers %s, which the walk does not know", m[1])
		}
	}
	if len(made) < 30 {
		t.Fatalf("only %d services found in shell.go: %v", len(made), made)
	}
	out := map[string]bool{}
	for reason, names := range leftOut {
		for _, n := range strings.Fields(names) {
			if out[n] {
				t.Errorf("%s is left out twice (%s)", n, reason)
			}
			out[n] = true
		}
	}
	walked := leakWalk(newLeakRig(t, false))
	for _, svc := range have {
		typ := reflect.TypeOf(svc)
		for i := range typ.NumMethod() {
			name := cmp.Or(strings.TrimSuffix(typ.Elem().Name(), "Service"), "Model") + "." + typ.Method(i).Name
			_, called := walked[name]
			if called == out[name] {
				t.Errorf("%s: called %v, left out %v; want one of the two", name, called, out[name])
			}
			delete(out, name)
			delete(walked, name)
		}
	}
	for n := range out {
		t.Errorf("%s is left out and no service has it", n)
	}
	for n := range walked {
		t.Errorf("%s is called and no service has it", n)
	}
}

func TestNothingMarkedLeaks(t *testing.T) {
	t.Parallel()
	with, without := newLeakRig(t, true), newLeakRig(t, false)
	on := map[string]string{}
	for name, call := range leakWalk(with) {
		on[name] = with.said(call())
	}
	with.core.ShowNsfw(false)
	without.core.ShowNsfw(false)
	with.core.Counts.Switched()
	without.core.Counts.Switched()
	off, plain := leakWalk(with), leakWalk(without)
	names := make([]string, 0, len(off))
	for name := range off {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		got, want := with.said(off[name]()), without.said(plain[name]())
		if strings.Contains(strings.ToLower(got), hiddenName) {
			t.Errorf("%s names something hidden:\n%s", name, got)
		}
		if got != want {
			t.Errorf("%s is not as in a library without what is hidden:\n%s\nwant\n%s", name, got, want)
		}
		if on[name] == got && sameShown[name] == "" {
			t.Errorf("%s says the same with the marked files shown: the walk proves nothing of it\n%s", name, got)
		}
	}
}

// said is an answer as text: the root's path and the times taken out, and
// of an error only that it is one, its code left to the tests of its call.
func (r *leakRig) said(v any, err error) string {
	if err != nil {
		v = "refused: " + strings.Map(func(c rune) rune {
			if c < ' ' {
				return ' '
			}
			return c
		}, fmt.Sprint(errValues(err)))
	}
	raw, _ := json.Marshal(v)
	var plain any
	_ = json.Unmarshal(raw, &plain)
	text, _ := json.MarshalIndent(withoutTimes(plain), "", " ")
	out := string(text)
	for _, where := range []struct{ path, name string }{{r.root, "ROOT"}, {filepath.Dir(r.root), "TEMP"}} {
		path, _ := json.Marshal(where.path)
		out = strings.ReplaceAll(out, strings.Trim(string(path), `"`), where.name)
	}
	return strings.ReplaceAll(out, `"`+filepath.Base(filepath.Dir(r.root))+`"`, `"TEMP"`)
}

// errValues are the values an error hands the window.
func errValues(err error) map[string]string {
	e := apptest.APIError(err)
	if e == nil {
		return nil
	}
	out := map[string]string{}
	for k, v := range e.Values {
		if strings.Contains(strings.ToLower(v), hiddenName) {
			out[k] = v
		}
	}
	return out
}

func withoutTimes(v any) any {
	switch v := v.(type) {
	case map[string]any:
		for k := range v {
			if strings.HasSuffix(k, "Ms") || k == "rev" || k == "asOf" || k == "token" || k == "uid" || k == "thumb" || k == "version" || k == "freeBytes" {
				delete(v, k)
				continue
			}
			v[k] = withoutTimes(v[k])
		}
	case []any:
		for i := range v {
			v[i] = withoutTimes(v[i])
		}
	}
	return v
}

// leakCall is one call of a service.
type leakCall func() (any, error)

// leakWalk are the calls, by service and method.
func leakWalk(r *leakRig) map[string]leakCall {
	out := map[string]leakCall{}
	for _, part := range []func(*leakRig, context.Context, map[string]leakCall){
		walkBrowsing, walkLibrary, walkTags, walkReview, walkAlike, walkWork, walkSettings,
	} {
		part(r, tctx, out)
	}
	return out
}

// each joins the answers of one call on several arguments: one shown and
// one hidden, where the argument names a file or a folder.
func each[A, T any](args []A, call func(A) (T, error)) leakCall {
	return func() (any, error) {
		out := []any{}
		for _, a := range args {
			v, err := call(a)
			if err != nil {
				out = append(out, map[string]any{"refused": errValues(err)})
				continue
			}
			out = append(out, v)
		}
		return out, nil
	}
}
