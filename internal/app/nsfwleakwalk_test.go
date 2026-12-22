package app

import (
	"cmp"
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/app/feature/filegrouping"
	"reflib/internal/app/feature/folderimport"
	"reflib/internal/app/feature/lookalikes"
	"reflib/internal/app/feature/metafiles"
	"reflib/internal/app/feature/origins"
	"reflib/internal/app/feature/palettes"
	"reflib/internal/app/feature/sequencing"

	c "reflib/internal/contracts"
)

// The calls of TestNothingMarkedLeaks, by the window's parts, and the
// methods left out of it with their reasons.

// leakOrder is the order the walk asks in: the same in both libraries.
var leakOrder = []api.SortBy{{Key: "name", Ascending: true}}

func walkBrowsing(r *leakRig, ctx context.Context, out map[string]leakCall) {
	nav, files := browse.NewNavService(r.core.Browser), browse.NewFileOpsService(r.core.Browser)
	pins, views := browse.NewPinService(r.core.Browser), browse.NewViewService(r.core.Browser)
	colls := browse.NewCollectionService(r.core.Browser)
	dirs := []int64{r.dir(""), r.dir("open"), r.dir("zzhiddir"), r.dir("zzhiddir/zzhidsub")}
	one := []int64{r.file("a.png"), r.file("zzhidfile.png"), r.file("zzhid1.png")}
	out["Nav.Roots"] = func() (any, error) { v, err := nav.Roots(); return v, err }
	out["Nav.Children"] = each(dirs, func(d int64) ([]api.DirNode, error) { return nav.Children(ctx, d) })
	out["Nav.Open"] = each([]string{"", "open"}, func(p string) (api.Location, error) { // one marked: TestAHiddenFolderIsRefused
		return nav.Open(ctx, filepath.Join(r.root, p))
	})
	out["Nav.OpenDir"] = each(dirs, func(d int64) (api.Location, error) { return nav.OpenDir(ctx, d) })
	out["Nav.Stored"] = each(dirs, func(d int64) (api.Location, error) { return nav.Stored(ctx, d) })
	out["FileOps.CheckName"] = each(dirs, func(d int64) (api.NameCheck, error) { return files.CheckName(d, "e.png", "") })
	out["FileOps.Transfers"] = func() (any, error) { v, err := files.Transfers(); return v, err }
	out["FileOps.Clipboard"] = func() (any, error) { v, err := files.Clipboard(); return v, err }
	out["FileOps.CopyUpPlan"] = func() (any, error) {
		v, err := files.CopyUpPlan(ctx, r.dir(""))
		v.ID = 0
		return v, err
	}
	out["Pin.Pins"] = func() (any, error) { v, err := pins.Pins(ctx); return v, err }
	out["View.Views"] = func() (any, error) { v, err := views.Views(); return v, err }
	out["Collection.Collections"] = func() (any, error) { v, err := colls.Collections(); return v, err }
	out["Collection.Files"] = func() (any, error) { v, err := colls.Files(r.coll); return v, err }
	out["Collection.Of"] = each(one, colls.Of)
}

func walkLibrary(r *leakRig, ctx context.Context, out map[string]leakCall) {
	lib := NewLibraryService(r.core)
	one := []int64{r.file("a.png"), r.file("zzhidfile.png"), r.file("zzhid1.png")}
	out["Library.Query"] = each(r.filters(), func(f api.Filter) (api.QueryResult, error) {
		f.Order = leakOrder
		res, err := lib.Query(ctx, f)
		if err == nil && len(res.IDs) > 0 {
			return res, nil
		}
		return api.QueryResult{}, nil // one of nothing hidden is refused or empty
	})
	out["Library.Rows"] = func() (any, error) { v, err := lib.Rows(one); return v, err }
	out["Library.Detail"] = each(one, lib.Detail)
	out["Library.FileMetadata"] = each(one, lib.FileMetadata)
	out["Library.Missing"] = func() (any, error) { v, err := lib.Missing(); return v, err }
	out["Library.MissingCount"] = func() (any, error) { v, err := lib.MissingCount(); return v, err }
	out["Library.IdentityChoices"] = func() (any, error) { v, err := lib.IdentityChoices(); return v, err }
	out["Library.Matches"] = func() (any, error) { v, err := lib.Matches(one, "png"); return v, err }
	out["Library.DuplicateGroups"] = func() (any, error) {
		v, err := lib.DuplicateGroups(ctx, api.DuplicateQuery{Sort: api.DuplicateSortName}, 0, 0)
		return v, err
	}
	out["Library.DuplicateCount"] = func() (any, error) { v, err := lib.DuplicateCount(); return v, err }
	out["Library.ExactBulk"] = func() (any, error) { v, err := lib.ExactBulk(ctx, api.DuplicateQuery{}); return v, err }
	src := origins.NewSourceService(r.core.Origins)
	bats := []int64{int64(r.bats["day"]), int64(r.bats["zzhidday"])}
	out["Source.Sites"] = func() (any, error) { v, err := src.Sites(); return v, err }
	out["Source.Batches"] = func() (any, error) { v, err := src.Batches(0, 10); return v, err }
	out["Source.BatchSummary"] = func() (any, error) { v, err := src.BatchSummary(api.BatchListQuery{}); return v, err }
	out["Source.BatchList"] = func() (any, error) { v, err := src.BatchList(api.BatchListQuery{}, 0, 10); return v, err }
	out["Source.Batch"] = each(bats, src.Batch)
	out["Source.FileSource"] = each(one, src.FileSource)
	pal := palettes.NewPaletteService(r.core.Base, func() []string { return []string{"png"} })
	out["Palette.Palette"] = each(one, pal.Palette)
	out["Palette.Palettes"] = func() (any, error) { v, err := pal.Palettes(r.known(one), ""); return v, err }
	out["Palette.PaletteLike"] = each(one, func(f int64) (api.PaletteResult, error) {
		return pal.PaletteLike(ctx, api.PaletteQuery{File: f})
	})
}

var errLeakUnknown = errors.New("the library has no such file")

// known are the files the library has.
func (r *leakRig) known(files []int64) []int64 {
	return slices.DeleteFunc(slices.Clone(files), func(f int64) bool { return f == r.file("no such file") })
}

// filters are the places a list of files is asked of.
func (r *leakRig) filters() []api.Filter {
	root := []int64{r.dir("")}
	return []api.Filter{
		{Dirs: []int64{r.dir("zzhiddir")}},
		{Dirs: []int64{r.dir("zzhiddir/zzhidsub")}, Recursive: true},
		{Batch: int64(cmp.Or(r.bats["zzhidday"], 987654))},
		{Dirs: root},
		{Dirs: root, Recursive: true},
		{Missing: true},
		{Collection: r.coll},
		{Site: "pixiv"},
		{AllTags: []int64{int64(r.tags["cat"])}},
		{SuggestedTags: []int64{int64(r.tags["bird"])}},
		{Dirs: root, Text: "png"},
		{Dirs: root, Text: "png", Scope: api.ScopeLibrary},
		{Dirs: root, Text: "fox", Scope: api.ScopeLibrary},
		{Dirs: root, Text: "zzhid", Scope: api.ScopeLibrary},
		{Dirs: root, Text: "tag:nsfw", Scope: api.ScopeLibrary},
		{Dirs: root, Text: "-tag:nsfw", Scope: api.ScopeLibrary},
	}
}

func walkTags(r *leakRig, ctx context.Context, out map[string]leakCall) {
	tags := NewTagService(r.core)
	one := []int64{r.file("a.png"), r.file("zzhidfile.png"), r.file("zzhid1.png")}
	cat, bird := int64(r.tags["cat"]), int64(r.tags["bird"])
	view := api.Filter{Dirs: []int64{r.dir("")}, Recursive: true}
	out["Tag.Tags"] = func() (any, error) { v, err := tags.Tags(); return v, err }
	out["Tag.Managed"] = func() (any, error) { v, err := tags.Managed(); return v, err }
	out["Tag.Counts"] = each(one, func(f int64) ([]api.TagCount, error) { return tags.Counts([]int64{f}) })
	out["Tag.Complete"] = each([]string{"nsfw", "ns", "ca"}, tags.Complete)
	out["Tag.InView"] = func() (any, error) { v, err := tags.InView(view); return v, err }
	out["Tag.MediaInView"] = func() (any, error) { v, err := tags.MediaInView(view); return v, err }
	out["Tag.Related"] = each([]int64{cat, bird}, tags.Related)
	out["Tag.FileFaces"] = each(one, tags.FileFaces)
	out["Tag.FacesOf"] = each(one, tags.FacesOf)
	out["Tag.FindImages"] = func() (any, error) { v, err := tags.FindImages(ctx, cat, 10); return v, err }
	out["Tag.AutoRuns"] = func() (any, error) { v, err := tags.AutoRuns(cat); return v, err }
	out["Tag.AutoWould"] = func() (any, error) { v, err := tags.AutoWould(ctx, cat, c.AutoMin, false, 10); return v, err }
	out["Tag.HowSuggested"] = func() (any, error) { v, err := tags.HowSuggested(bird); return v, err }
	desc := NewDescriptionsService(r.core)
	shows := []api.DescriptionQuery{
		{Sort: api.SortName, State: api.ShowEarlier},
		{Sort: api.SortName, State: api.ShowEarlier, Text: "fox"},
		{Sort: api.SortName, State: api.ShowNone},
		{Sort: api.SortName, State: api.ShowEarlier, Dir: r.dir("zzhiddir")},
	}
	out["Descriptions.List"] = each(shows, func(q api.DescriptionQuery) (api.DescriptionPage, error) { return desc.List(ctx, q, 0, 50) })
	out["Descriptions.Files"] = each(shows, func(q api.DescriptionQuery) ([]int64, error) { return desc.Files(ctx, q) })
	out["Descriptions.RowsOf"] = each(shows, func(q api.DescriptionQuery) ([]api.DescriptionRow, error) {
		return desc.RowsOf(ctx, q, r.int64s("a.png", "zzhidfile.png", "zzhid1.png", "e.png"))
	})
	out["Descriptions.Counts"] = func() (any, error) { v, err := desc.Counts(); return v, err }
	out["Descriptions.Of"] = each(one, desc.Of)
	out["Descriptions.SuggestedTags"] = each(one, desc.SuggestedTags)
	out["Descriptions.Groups"] = func() (any, error) { v, err := desc.Groups(ctx, api.LookalikesLargest, 0, 100); return v, err }
}

func walkReview(r *leakRig, ctx context.Context, out map[string]leakCall) {
	rev := NewReviewService(r.core)
	one := []int64{r.file("a.png"), r.file("zzhidfile.png"), r.file("zzhid1.png")}
	kinds := []string{string(c.ReviewSuggested), string(c.ReviewUnresolved)}
	out["Review.Counts"] = func() (any, error) { v, err := rev.Counts(); return v, err }
	out["Review.Groups"] = each(kinds, func(kind string) (api.ReviewGroupPage, error) {
		return rev.Groups(ctx, kind, api.ReviewQuery{}, 0, 10)
	})
	out["Review.GroupFiles"] = each(kinds, func(kind string) ([]api.ReviewFile, error) {
		page, err := rev.Groups(ctx, kind, api.ReviewQuery{}, 0, 10)
		if err != nil || len(page.Groups) == 0 {
			return nil, err
		}
		return rev.GroupFiles(kind, page.Groups[0].Key)
	})
	out["Review.NameRead"] = func() (any, error) { v, err := rev.NameRead("neko"); return v, err }
	out["Review.FileReview"] = each(one, rev.FileReview)
}

func walkAlike(r *leakRig, ctx context.Context, out map[string]leakCall) {
	look := lookalikes.NewLookalikeService(r.core.Lookalikes)
	one := []int64{r.file("a.png"), r.file("zzhidfile.png"), r.file("zzhid1.png")}
	out["Lookalike.FindSimilar"] = each(one, func(f int64) (api.SimilarResult, error) {
		return look.FindSimilar(ctx, api.SimilarQuery{Files: []int64{f}})
	})
	out["Lookalike.FindSimilarByLayout"] = each(one, func(f int64) (api.SimilarResult, error) {
		return look.FindSimilarByLayout(ctx, api.SimilarQuery{Files: []int64{f}})
	})
	out["Lookalike.FindSimilarFace"] = each(one, func(f int64) (api.FaceMatches, error) {
		return look.FindSimilarFace(ctx, api.FaceQuery{File: f, Face: 1})
	})
	out["Lookalike.SimilarReady"] = each(one, func(f int64) (api.SimilarReady, error) { return look.SimilarReady([]int64{f}) })
	out["Lookalike.SimilarFolder"] = each(one, look.SimilarFolder)
	out["Lookalike.LayoutWhy"] = each(one, func(f int64) (api.LayoutWhy, error) { return look.LayoutWhy([]int64{r.file("b.png")}, f) })
	out["Lookalike.LookalikeGroups"] = func() (any, error) {
		v, err := look.LookalikeGroups(ctx, api.LookalikesLargest, 0, 10)
		return v, err
	}
	out["Lookalike.LookalikeGroupFiles"] = each([]int64{1, 2, 3}, look.LookalikeGroupFiles)
	seq := sequencing.NewSequenceService(r.core.Sequencing)
	seqs := []int64{int64(r.seqs["walk"]), int64(r.seqs["zzhidwalk"]), int64(r.seqs["zzhidrun"])}
	out["Sequence.Of"] = each(one, seq.Of)
	out["Sequence.Get"] = each(seqs, seq.Get)
	out["Sequence.Suggested"] = func() (any, error) { v, err := seq.Suggested(ctx, api.SequenceQuery{}, 0, 10); return v, err }
	out["Sequence.SuggestedCount"] = func() (any, error) { v, err := seq.SuggestedCount(); return v, err }
	out["Sequence.Pickable"] = each(seqs, func(id int64) ([]api.FileRow, error) {
		rows, err := seq.Pickable(id)
		if err != nil {
			rows = []api.FileRow{}
		}
		return rows, nil
	})
	out["Sequence.InFolder"] = each([]int64{r.file("e.png"), r.file("zzhid1.png")}, seq.InFolder)
	out["Sequence.Explain"] = func() (any, error) {
		if r.ids["zzhidfile.png"] == 0 {
			return nil, errLeakUnknown // pictures the library does not have are not asked about
		}
		v, err := seq.Explain(r.int64s("a.png", "zzhidfile.png"))
		return v, err
	}
	groups := filegrouping.NewFileGroupService(r.core.Base)
	out["FileGroup.Of"] = each([]int64{r.file("b.png"), r.file("c.png"), r.file("zzhidfile.png")}, groups.Of)
	out["FileGroup.Renamed"] = each([]int64{r.file("c.png"), r.file("zzhidfile.png")}, func(f int64) ([]api.NewName, error) {
		return groups.Renamed(f, "d.png")
	})
	faces := NewFacesService(r.core)
	out["Faces.Overview"] = func() (any, error) { v, err := faces.Overview(); return v, err }
}

func walkWork(r *leakRig, ctx context.Context, out map[string]leakCall) {
	jobs, work := NewJobService(r.core), NewWorkService(r.core)
	out["Job.Failures"] = func() (any, error) { v, err := jobs.Failures(api.JobDescribe, 10); return v, err }
	out["Work.Now"] = func() (any, error) {
		v, err := work.Now()
		for i, l := range v.Lanes {
			v.Lanes[i].PerSecond = 0 // a speed, of every file
			if !strings.HasPrefix(l.Last.Name, hiddenName) {
				v.Lanes[i].Last = api.LaneFile{} // none while the last one is hidden
			}
		}
		return v, err
	}
	out["Work.Done"] = func() (any, error) {
		v, err := work.Done(ctx, api.WorkQuery{Kind: api.LaneThumbnail}, 0, 10)
		return v, err
	}
	meta := metafiles.NewMetadataService(r.core.Metafiles)
	out["Metadata.Plan"] = each([]api.MetadataScope{
		{Files: r.int64s("a.png")}, {Dir: r.dir("zzhiddir")}, // a folder shown: everything in it, on purpose
	}, meta.Plan)
	desc := NewDescribeService(r.core)
	out["Describe.Plan"] = each([]api.DescribeScope{
		{Kind: api.ScopeFiles, Files: r.int64s("a.png", "zzhidfile.png")},
		{Kind: api.ScopeDir, Dir: r.dir(""), Below: true},
		{Kind: api.ScopeDir, Dir: r.dir("zzhiddir")},
		{Kind: api.ScopeTag, Tag: int64(r.tags["cat"])},
	}, desc.Plan)
	sug := NewSuggestService(r.core)
	out["Suggest.Plan"] = func() (any, error) { v, err := sug.Plan(r.int64s("a.png", "zzhidfile.png")); return v, err }
	out["Describe.Asks"] = func() (any, error) { v, err := desc.Asks(); return v, err }
	imp := folderimport.NewFolderImportService(r.core.Importing)
	out["FolderImport.State"] = func() (any, error) { v, err := imp.State(); return v, err }
}

func walkSettings(r *leakRig, ctx context.Context, out map[string]leakCall) {
	ext := extensions.NewExtensionService(r.core.Extensions)
	out["Extension.ChooseIn"] = func() (any, error) {
		v, err := ext.ChooseIn(ctx, api.ExtensionChooseIn{Dialog: "none", Form: "f", Field: "folder"})
		return v, err
	}
	out["Extension.ChooserList"] = func() (any, error) {
		v, err := ext.ChooserList(ctx, api.ExtensionChooserList{Dialog: "none", Form: "f", Field: "folder", Folder: "Refs"})
		return v, err
	}
	set, roles := NewSettingsService(r.core), NewRoleService(r.core)
	one := []int64{r.file("a.png"), r.file("zzhidfile.png"), r.file("zzhid1.png")}
	out["Settings.LibraryDirs"] = func() (any, error) { v, err := set.LibraryDirs(); return v, err }
	out["Settings.FolderOverlaps"] = func() (any, error) { v, err := set.FolderOverlaps(); return v, err }
	out["Settings.Exclusions"] = func() (any, error) { v, err := set.Exclusions(); return v, err }
	out["Role.RoleRules"] = func() (any, error) { v, err := roles.RoleRules(); return v, err }
	out["Role.FileModels"] = each(one, roles.FileModels)
	priv := NewPrivacyService(r.core)
	out["Privacy.NeverSend"] = func() (any, error) { v, err := priv.NeverSend(); return v, err }
	app := NewAppService("dev", &WorkerHost{}, r.core)
	out["App.Boot"] = func() (any, error) { v, err := app.Boot(); return v, err }
	out["Settings.FolderFiles"] = each([]string{"", "zzhiddir"}, func(p string) (int, error) {
		n, err := set.FolderFiles(filepath.Join(r.root, p))
		if n == 0 {
			err = errLeakUnknown // of nothing hidden: refused or none
		}
		return n, err
	})
	lib := NewLibraryService(r.core)
	out["Library.PictureFailure"] = each(one, lib.PictureFailure)
	store := datafolder.NewStorageService(r.core.Data)
	out["Storage.MeasureStorage"] = func() (any, error) { return quickPart(store.MeasureStorage()) }
	out["Storage.Storage"] = func() (any, error) { return quickPart(store.Storage()) }
}

// quickPart is a measurement of the data folder without its slow part,
// which a background pass fills in on its own time (the duplicates' sum):
// both rigs' answers then hold what was measured at once, whenever asked.
func quickPart(v api.Storage, err error) (any, error) {
	v.Duplicates = api.StorageDuplicates{}
	v.Measuring = false
	return v, err
}
