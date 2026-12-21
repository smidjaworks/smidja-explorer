package app

import (
	"cmp"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/lookalikes"
	"reflib/internal/app/job"
	"reflib/internal/conv"
	"reflib/internal/layout"
	"reflib/internal/library/memlib"
	"reflib/internal/models"
	"reflib/internal/palette"
	"reflib/internal/platform/platformtest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The library of TestNothingMarkedLeaks: files shown, and with them, when
// asked, files that count as NSFW by their own mark and by their folder's,
// in every place a file can be. What is marked is made last, so the rest
// has the same IDs in a library with it and in one without.

// leakRig is that library, with what the calls of the walk name.
type leakRig struct {
	core *Core
	plat *platformtest.Fake
	vecs c.VectorStore
	root string
	ids  map[string]c.FileID // by name
	dirs map[string]c.DirID  // by name
	tags map[string]c.TagID
	coll int64
	seqs map[string]c.SequenceID
	bats map[string]c.BatchID
}

// What is shown and what is marked, by folder. Every name that must not be
// seen begins with hiddenName.
const hiddenName = "zzhid"

var (
	leakShown = []string{"a.png", "b.png", "c.png", "e.png", "gone.png", "open/d.png", "open/f.png"}
	leakMarks = []string{
		"zzhidfile.png", "zzhidlost.png", "zzhiddir/zzhid1.png", "zzhiddir/zzhid2.png", "zzhiddir/zzhidsub/zzhid3.png",
	}
)

// newLeakRig makes the library; marked adds what is marked NSFW.
func newLeakRig(t *testing.T, marked bool) *leakRig {
	t.Helper()
	r := &leakRig{
		plat: platformtest.NewFake(), root: filepath.Join(t.TempDir(), "Refs"),
		ids: map[string]c.FileID{}, dirs: map[string]c.DirID{}, tags: map[string]c.TagID{},
		seqs: map[string]c.SequenceID{}, bats: map[string]c.BatchID{},
	}
	r.core = NewCore(memlib.New(), r.plat, r.plat, aRun())
	store := vectors.NewMemory()
	held := vectors.NewLoader(store)
	r.vecs = held.Watch(store)
	r.core.Held, r.core.Vectors = held, r.vecs
	r.core.UseLookalikes(lookalikes.NewLookalikes(r.core.Base))
	r.core.UseDescriptionGroups(lookalikes.NewDescriptionGroups(r.core.Base, r.vecs, held)) // the text model "t" in the same store
	r.core.UseOutside(nil)
	r.core.UseTransfers(nil)
	t.Cleanup(r.core.Transfers.Close)
	roles := NewModelRoles(r.core.Lib, func(m c.InstalledModel) (models.Installed, error) {
		return models.Installed{Entry: models.Entry{Info: embedderInfo(m.ID)}}, nil
	}, models.Runners{})
	r.core.UseModels(roles, NewDescribe(r.core.Lib, r.vecs, roles.Registry, r.plat, aRun()), NewCensus(r.core.Lib, roles.Registry))
	r.core.UseExtensions()
	lib := r.core.Lib
	must(t, lib.PutModel(tctx, c.InstalledModel{ID: "m", Role: c.RoleEmbedderImage, Manifest: json.RawMessage(`{}`)}))
	must(t, lib.SetActive(tctx, c.RoleEmbedderImage, "m"))
	must(t, lib.PutModel(tctx, c.InstalledModel{ID: "t", Role: c.RoleEmbedderText, Manifest: json.RawMessage(`{}`)}))
	must(t, lib.SetActive(tctx, c.RoleEmbedderText, "t"))
	for _, name := range []string{"cat", "bird", "dog"} {
		id, err := lib.PutTag(tctx, 0, c.Tag{Type: c.TagGeneral, Name: name})
		must(t, err)
		r.tags[name] = id
	}
	must(t, os.MkdirAll(r.root, 0o755))
	r.list(t, "")
	must(t, lib.SetLibrary(tctx, r.dirs[""], true))
	r.files(t, leakShown)
	r.shown(t)
	if marked {
		r.files(t, leakMarks)
		r.marked(t)
	}
	// Refresh starts a pass on the job's line, which the job's loop ends: it
	// does not run here, so without a line none is left open, to show as
	// working two seconds later in one library and not yet in the other.
	r.core.Lookalikes.Line, r.core.DescriptionGroups.Line = nil, nil
	must(t, r.core.Lookalikes.Refresh(tctx))
	must(t, r.core.DescriptionGroups.Refresh(tctx))
	return r
}

// files writes the files, lists their folders, and gives each what the
// app reads of a picture: its size, hash, vector, palette and description.
func (r *leakRig) files(t *testing.T, names []string) {
	t.Helper()
	at := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	for _, name := range names {
		path := filepath.Join(r.root, filepath.FromSlash(name))
		must(t, os.MkdirAll(filepath.Dir(path), 0o755))
		must(t, os.WriteFile(path, []byte(bodyOf(filepath.Base(name))), 0o644))
		must(t, os.Chtimes(path, at, at))
	}
	var folders []string
	for _, name := range names {
		if dir := filepath.ToSlash(filepath.Dir(name)); !slices.Contains(folders, dir) {
			folders = append(folders, dir)
		}
	}
	for _, dir := range folders {
		r.list(t, dir)
	}
	for _, name := range names {
		r.read(t, r.ids[filepath.Base(name)], filepath.Base(name))
	}
}

// list lists a folder from the disk.
func (r *leakRig) list(t *testing.T, dir string) {
	t.Helper()
	d, err := r.core.Scan.ScanDir(tctx, filepath.Join(r.root, filepath.FromSlash(dir)))
	must(t, err)
	r.dirs[strings.TrimPrefix(dir, ".")] = d.ID
	files, err := r.core.Lib.FileNames(tctx, d.ID)
	must(t, err)
	for _, f := range files {
		r.ids[f.Name] = f.ID
	}
}

// The content of the files: a and b are one picture, and so is one marked
// by itself; c and one in the marked folder are copies, so that c has no
// copy that shows.
var leakContent = map[string]string{"a.png": "x", "b.png": "x", "zzhidfile.png": "x", "c.png": "y", "zzhid1.png": "y"}

func bodyOf(name string) string { return cmp.Or(leakContent[name], name) }

func (r *leakRig) read(t *testing.T, id c.FileID, name string) {
	t.Helper()
	lib := r.core.Lib
	body := bodyOf(name)
	must(t, lib.SetProbe(tctx, id, c.ProbeInfo{Width: 400, Height: 300, MD5: "md5-" + body, Format: "png"}))
	_, err := lib.ClaimNew(tctx, id)
	must(t, err)
	h := fnv.New32a()
	_, _ = h.Write([]byte(body))
	vec := make([]float32, 8)
	vec[0], vec[1+h.Sum32()%7] = 0.3, 1
	unit, _ := vectors.Normalised(vec)
	must(t, r.vecs.PutVector(tctx, "m", id, c.ViewRef{Kind: c.ViewImage}, unit))
	must(t, r.vecs.PutVector(tctx, "t", id, c.ViewRef{Kind: c.ViewText}, unit))
	must(t, lib.SetPalette(tctx, id, c.Palette{Version: palette.Version, Swatches: []c.Swatch{{Lab: c.Lab{L: 500, A: 100, B: 50}, Share: 900}}}))
	cells := make([]byte, layout.Cells)
	for i := range cells {
		cells[i] = byte(i)
	}
	must(t, r.vecs.PutLayout(tctx, id, layout.Version, cells))
	must(t, lib.PutEvidence(tctx, []c.Evidence{{
		File: id, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerCaptioner, Model: "cap",
		Kind: c.EvidenceCaption, Payload: []byte(`{"text":"a fox of ` + name + `"}`),
	}}))
	must(t, lib.SaveSourceRead(tctx, c.SourceRead{File: id, Version: "v", Site: "pixiv", Confidence: 0.9}))
}

// shown puts the files that show in every place.
func (r *leakRig) shown(t *testing.T) {
	t.Helper()
	coll, err := browse.NewCollectionService(r.core.Browser).Create("Poses", r.int64s("a.png", "e.png"))
	must(t, err)
	r.coll = coll.ID
	r.place(t, []string{"a.png", "b.png"}, "open", "gone.png")
	r.batch(t, "day", "a.png", "d.png")
	r.sequence(t, "walk", c.SequenceConfirmed, "a.png", "b.png")
	r.sequence(t, "run", c.SequenceSuggested, "d.png", "f.png")
	r.group(t, "c.png", "b.png")
	r.picture(t, "bird", c.TagPicture{From: c.TagPictureLibrary, File: r.ids["a.png"]})
}

// marked marks the files and puts them in the same places.
func (r *leakRig) marked(t *testing.T) {
	t.Helper()
	tag, err := r.core.Lib.NsfwTag(tctx)
	must(t, err)
	must(t, r.core.Lib.SetState(tctx, 0, r.files64("zzhidfile.png", "zzhidlost.png"), tag, c.TagConfirmed))
	must(t, r.core.Lib.SetDirsNsfw(tctx, 0, []c.DirID{r.dirs["zzhiddir"]}, true))
	_, err = browse.NewCollectionService(r.core.Browser).Add(r.coll, r.int64s("zzhidfile.png", "zzhid1.png"))
	must(t, err)
	r.place(t, []string{"zzhidfile.png", "zzhid1.png"}, "zzhiddir", "zzhidlost.png")
	r.batch(t, "zzhidday", "zzhid1.png")
	out := filepath.Join(r.root, "..", "zzhidlib") // a library folder of its own, marked, that holds another
	d, err := r.core.Lib.EnsureDir(tctx, out)
	must(t, err)
	must(t, r.core.Lib.SetLibrary(tctx, d.ID, true))
	must(t, r.core.Lib.SetDirsNsfw(tctx, 0, []c.DirID{d.ID}, true))
	r.sequence(t, "zzhidwalk", c.SequenceConfirmed, "zzhid1.png", "zzhid2.png")
	r.sequence(t, "zzhidrun", c.SequenceSuggested, "zzhidfile.png", "e.png")
	r.group(t, "c.png", "zzhidfile.png")
	r.picture(t, "cat", c.TagPicture{From: c.TagPictureLibrary, File: r.ids["zzhidfile.png"]})
	r.picture(t, "dog", c.TagPicture{From: c.TagPictureDisk, Path: filepath.Join(r.root, "zzhiddir", "zzhid1.png")})
	_, err = r.core.Lib.AddPin(tctx, c.Pin{Kind: c.PinDir, Path: filepath.Join(r.root, "zzhiddir", "zzhidaway"), Icon: "star", Tint: "ink"}, 0)
	must(t, err) // a pin an import brought: its folder is not on this computer
}

// group puts a file in the group another is shown for.
func (r *leakRig) group(t *testing.T, lead, part string) {
	t.Helper()
	must(t, r.core.Lib.GroupFiles(tctx, 0, r.ids[lead], []c.FileID{r.ids[part]}))
}

// picture gives a tag a picture cut from a file.
func (r *leakRig) picture(t *testing.T, tag string, p c.TagPicture) {
	t.Helper()
	p.Tag, p.Box, p.Cut = r.tags[tag], c.FaceBox{W: 1, H: 1}, []byte("webp of "+tag)
	must(t, r.core.Lib.SetTagPicture(tctx, 0, p))
}

// place tags files, suggests a tag and a new name on them, has them fail
// and be worked on, saves a view of dir, pins it and a file, excludes it
// and gives it a model of its own, and loses a file.
func (r *leakRig) place(t *testing.T, names []string, dir, gone string) {
	t.Helper()
	lib := r.core.Lib
	files := r.files64(names...)
	media, err := lib.Tags(tctx, c.TagMedium)
	must(t, err)
	must(t, lib.SetState(tctx, 0, files, media[0].ID, c.TagConfirmed))
	must(t, lib.SetState(tctx, 0, files, r.tags["cat"], c.TagConfirmed))
	for _, f := range files {
		_, err := lib.SaveMerges(tctx, []c.MergeOutput{{File: f, Result: c.MergeResult{
			Assignments: []c.TagAssignment{{Tag: r.tags["bird"], Confidence: 0.5, Producers: []string{c.ProducerSidecar}}},
			Review:      []c.ReviewItem{{Kind: c.ReviewUnresolved, Type: c.TagGeneral, Key: "neko", Score: 0.8, Proposed: &c.Tag{Type: c.TagGeneral, Name: "neko"}}},
		}}})
		must(t, err)
		must(t, lib.Ensure(tctx, []c.Job{{File: f, Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: "tagger"}}, false))
		taken, err := lib.Take(tctx, []c.JobKind{c.JobDescribe}, 1)
		must(t, err)
		must(t, lib.Fail(tctx, taken[0].ID, "unreadable"))
	}
	r.core.Work.TookIDs(tctx, job.WorkTask{Lane: api.LaneThumbnail, Kind: api.JobDescribe, Model: "tagger"}, files)
	r.core.Work.Gave(api.LaneThumbnail, files[0], job.Finished(1, 1))
	id := r.dirs[dir]
	_, err = browse.NewViewService(r.core.Browser).Save(api.ViewInput{Name: "Of " + dir, Dir: int64(id), Query: api.SavedQuery{Scope: api.ScopeFolder}})
	must(t, err)
	pins := browse.NewPinService(r.core.Browser)
	_, err = pins.PinDir(int64(id), -1)
	must(t, err)
	_, err = pins.PinFile(int64(files[0]), -1)
	must(t, err)
	must(t, lib.SetRoleRule(tctx, 0, id, c.RoleTaggerImage, c.RoleNever))
	rules, err := r.core.Rules(tctx)
	must(t, err)
	rules.Dirs = append(rules.Dirs, filepath.Join(r.root, dir, "out"))
	must(t, r.core.StoreRules(tctx, rules))
	must(t, os.Remove(filepath.Join(r.root, gone)))
	must(t, lib.MarkMissing(tctx, r.files64(gone)))
	must(t, lib.AddIdentityChoice(tctx, files[1], r.files64(gone)))
}

func (r *leakRig) batch(t *testing.T, label string, names ...string) {
	t.Helper()
	at := time.Date(2026, 5, 2, 12, len(r.bats), 0, 0, time.UTC)
	id, err := r.core.Lib.CreateBatch(tctx, c.Batch{Dir: r.dirs[""], Label: label, StartedAt: at}, r.files64(names...))
	must(t, err)
	r.bats[label] = id
}

func (r *leakRig) sequence(t *testing.T, name string, state c.SequenceState, names ...string) {
	t.Helper()
	id, err := r.core.Lib.MakeSequence(tctx, 0, c.Sequence{
		UID: fmt.Sprintf("uid-%s", name), Name: name, State: state, FoundBy: "name", Confidence: 0.9,
		Steps: conv.Map(r.files64(names...), func(f c.FileID) c.SequenceStep { return c.SequenceStep{File: f} }),
	})
	must(t, err)
	r.seqs[name] = id
}

// files64 are the files by name; one of a name the library does not have
// gets an ID no file has, as the calls that name a hidden file need.
func (r *leakRig) files64(names ...string) []c.FileID {
	return conv.Map(names, func(n string) c.FileID { return cmp.Or(r.ids[n], 987654) })
}

func (r *leakRig) int64s(names ...string) []int64 { return conv.Plain(r.files64(names...)) }
func (r *leakRig) file(name string) int64         { return r.int64s(name)[0] }
func (r *leakRig) dir(name string) int64          { return int64(cmp.Or(r.dirs[name], 987654)) }
