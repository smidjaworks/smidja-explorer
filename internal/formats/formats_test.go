package formats

import (
	"context"
	"io"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"reflib/internal/standin"

	c "reflib/internal/contracts"
)

// fake is an extension's adapter of some formats.
type fake []string

func (fake) Name() string           { return "fake" }
func (fake) Version() int           { return 1 }
func (f fake) Extensions() []string { return f }
func (fake) Extract(context.Context, io.ReaderAt, int64) (standin.Picture, error) {
	return standin.Picture{}, standin.ErrNoPreview
}

func TestKindOf(t *testing.T) {
	r := New()
	for name, want := range map[string]c.MediaKind{
		"a.JPG": c.KindImage, "b.webm": c.KindVideo, "c.pdf": c.KindDocument,
		"d.md": c.KindText, "f.PUR": c.KindImage, "g.exr": c.KindImage, "e.bin": c.KindOther, "noext": c.KindOther,
	} {
		if got := r.KindOf(name); got != want {
			t.Errorf("KindOf(%s) = %s, want %s", name, got, want)
		}
	}
}

func TestTheAppsFormats(t *testing.T) {
	r := New()
	for ext, adapter := range map[string]string{
		"jpg": "", "svg": "", "nef": "raw", "cr3": "raw", "psd": "psd", "psb": "psd", "clip": "clip", "pur": "pureref",
	} {
		name := "x." + strings.ToUpper(ext)
		a, ok := r.Adapter(name)
		if !r.Draws(name) || ok != (adapter != "") || (ok && a.Name() != adapter) {
			t.Errorf("%s: drawn %v by %v, want the adapter %q", ext, r.Draws(name), a, adapter)
		}
		if !slices.Contains(r.Drawn(), ext) {
			t.Errorf("%s is not among those drawn", ext)
		}
	}
	for _, ext := range []string{"heic", "exr", "mp4", "txt", "kra"} {
		if _, ok := r.Adapter("x." + ext); ok || r.Draws("x."+ext) || slices.Contains(r.Drawn(), ext) {
			t.Errorf("%s is said to be drawn", ext)
		}
	}
	if !slices.IsSorted(r.Drawn()) {
		t.Errorf("not sorted: %v", r.Drawn())
	}
}

// No format the worker decodes has an adapter, and no two adapters share
// one: the later would take it from the first without a word.
func TestNoTwoOfTheAppReadOneFormat(t *testing.T) {
	seen := map[string]string{}
	for _, ext := range strings.Fields(decoded) {
		seen[ext] = "the worker"
	}
	for _, a := range standin.Adapters() {
		for _, ext := range a.Extensions() {
			if by, ok := seen[ext]; ok {
				t.Errorf("%s is read by %s and %s", ext, by, a.Name())
			}
			seen[ext] = a.Name()
		}
	}
}

// Every format the app draws stays the app's, whatever an extension asks.
func TestAnExtensionTakesNoFormatOfTheApps(t *testing.T) {
	r := New()
	drawn := r.Drawn()
	was := map[string]format{}
	for _, ext := range drawn {
		was[ext] = r.byExt[ext]
	}
	remove, refused := r.Register("ext", fake(drawn))
	if len(refused) != len(drawn) {
		t.Errorf("%d refused of %d", len(refused), len(drawn))
	}
	for _, no := range refused {
		if no.Reason != ReasonBuiltIn {
			t.Errorf("%s: %s, want %s", no.Ext, no.Reason, ReasonBuiltIn)
		}
	}
	remove()
	for ext, f := range was {
		if !reflect.DeepEqual(r.byExt[ext], f) {
			t.Errorf("%s changed: %+v, was %+v", ext, r.byExt[ext], f)
		}
	}
}

func TestWhatAnExtensionIsGivenAndRefused(t *testing.T) {
	r := New()
	remove, refused := r.Register("ext", fake{"kra", "psd", "mp4", "pdf", "txt", "exr", "", ".blend", "BLEND", "a b "})
	want := []Refusal{
		{Ext: "psd", Reason: ReasonBuiltIn},
		{Ext: "mp4", Reason: ReasonOtherKind},
		{Ext: "pdf", Reason: ReasonOtherKind},
		{Ext: "txt", Reason: ReasonOtherKind},
		{Ext: "", Reason: ReasonInvalid},
		{Ext: ".blend", Reason: ReasonInvalid},
		{Ext: "BLEND", Reason: ReasonInvalid},
		{Ext: "a b ", Reason: ReasonInvalid},
	}
	if !slices.Equal(refused, want) {
		t.Errorf("refused %v, want %v", refused, want)
	}
	for _, name := range []string{"x.kra", "x.exr"} {
		if _, ok := r.Adapter(name); !ok || !r.Draws(name) || r.KindOf(name) != c.KindImage {
			t.Errorf("%s was not given", name)
		}
	}
	remove()
	remove()
	if r.KindOf("x.kra") != c.KindOther || r.KindOf("x.exr") != c.KindImage || r.Draws("x.kra") || r.Draws("x.exr") {
		t.Error("the formats are not as they were before the extension")
	}
}

func TestTheFirstExtensionKeepsAFormat(t *testing.T) {
	r := New()
	removeFirst, _ := r.Register("first", fake{"kra"})
	removeSecond, refused := r.Register("second", fake{"kra"})
	if want := []Refusal{{Ext: "kra", Reason: ReasonTaken, Owner: "first"}}; !slices.Equal(refused, want) {
		t.Errorf("refused %v, want %v", refused, want)
	}
	removeSecond()
	if !r.Draws("x.kra") {
		t.Error("the second, refused, took the first's format away")
	}
	removeFirst()
	if _, refused := r.Register("second", fake{"kra"}); len(refused) != 0 {
		t.Errorf("refused once free: %v", refused)
	}
	removeFirst() // again: the format is the second's now
	if !r.Draws("x.kra") {
		t.Error("the first, gone, took the second's format away")
	}
}

func TestManyAtOnce(t *testing.T) {
	r := New()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50 {
				remove, _ := r.Register("ext", fake{"kra"})
				r.KindOf("x.kra")
				r.Drawn()
				remove()
			}
		})
	}
	wg.Wait()
	if r.KindOf("x.kra") != c.KindOther {
		t.Error("a format was left behind")
	}
}
