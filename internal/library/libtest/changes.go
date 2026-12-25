package libtest

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The marks of the library's writes (ADR 0051 §1, §2, §6): every write
// method is in writeAreas with the areas it must tell, every other method
// is in reads, and each write is called in turn on a seeded library.

var changeTests = map[string]func(*testing.T, Store){
	"EveryMethodIsAWriteOrARead":   testEveryMethodIsAWriteOrARead,
	"EachWriteMarksItsAreas":       testEachWriteMarksItsAreas,
	"NoCountChangesWithoutItsMark": testNoCountChangesWithoutItsMark,
	"AFailedWriteTellsNothing":     testAFailedWriteTellsNothing,
	"ChangesAreToldInOrder":        testChangesAreToldInOrder,
	"LastMarkedFollowsItsAreas":    testLastMarkedFollowsItsAreas,
}

const (
	aF = c.AreaFiles
	aT = c.AreaTags
	aS = c.AreaSuggestions
	aR = c.AreaReview
	aI = c.AreaSites
	aB = c.AreaBatches
	aU = c.AreaRules
	aQ = c.AreaSequences
)

// writeAreas is every write of contracts.Library with the areas it must
// tell (ADR 0051 §1); 0 for a write that changes no count. A new write
// method is not done until it is here.
var writeAreas = map[string]c.Area{
	// files
	"UpsertScan": aF, "MarkMissing": aF, "RemoveMissing": aF, "MarkDeleted": aF, "MoveFile": aF,
	"SetFileAside": aF, "MoveDir": aF, "SetLibrary": aF, "SetExcluded": aF, "SetDirHidden": aF,
	"MarkDirsMissing": aF, "MarkGone": aF, "PruneVisited": aF, "ClaimNew": aF, "AttachFile": aF, "ResolveIdentityChoice": aF,
	"PurgeDeleted": aF, "SetDirsNsfw": aF, "SetKindByExtension": aF,
	"SetFoundGroups": aF, "GroupFiles": aF, "Ungroup": aF,
	// tags, suggestions, review; the four that can put the tag NSFW on a file
	// or take it off mark the files too when they do (ADR 0079)
	"SetState": aT | aS, "TakeOff": aT | aS, "SettleTags": aT | aS | aR, "MergeTags": aT | aS | aR,
	"DeleteTag": aT | aS | aR, "DeleteEmptyTags": aT,
	"SaveMerges": aS | aR, "ResolveReview": aR, "PutRecheck": aR,
	"ResolveRecheck": aR,
	// sites and batches
	"SaveSourceRead": aI, "LinkSource": aI, "ResetSourceReads": aI, "SaveBatches": aB, "CreateBatch": aB, "LabelBatch": aB,
	// every area
	"MergeDuplicate": c.AreaAll, "UndoStep": c.AreaAll, "RedoStep": c.AreaAll, "ImportFiles": c.AreaAll,
	// sequences
	"MakeSequence": aQ, "SetSequenceSteps": aQ, "RenameSequence": aQ, "ConfirmSequence": aQ, "RejectSequence": aQ,
	"NotStep": aQ, "SaveFoundSequences": aQ, "AddSequenceNots": aQ,
	// the folders the finders of sequences last looked at (no count)
	"LookedAtSequences": 0,
	// the labelled pairs of the owner's answers about sequences (no count)
	"RecordSequenceLabels": 0,
	// the classifier's rules, which the classifier holds (no count)
	"PutClassifierRule": aU, "DeleteClassifierRule": aU,
	// the owner's rules; the tags they put on count
	"AutoTag": aT | aS, "TakeBackAutoRun": aT | aS, "PutAutoRule": 0, "DeleteAutoRule": 0,
	// no count changes
	"AcceptLicence": 0, "AddIdentityChoice": 0, "AddPaths": 0, "AddPin": 0, "AddToCollection": 0,
	"AnswerCopy": 0, "AnswerDuplicates": 0, "ClearClassifierDue": 0, "Complete": 0,
	"CreateCollection": 0, "DeleteAlias": 0, "DeleteCollection": 0,
	"DeleteEvidence": 0, "DeleteEvidenceOf": 0, "DeleteModel": 0, "DeleteView": 0, "DismissLookalikes": 0,
	"DropSteps": 0, "Ensure": 0, "EnsureDir": 0, "EnsureDirs": 0, "Fail": 0,
	"MarkAllMergeDue": 0, "MarkClassifierDue": 0, "MarkMergeDue": 0, "MarkMergeDueFor": 0,
	"MoveCollection": 0, "MovePin": 0, "MoveView": 0, "NewStep": 0, "PromotePending": 0, "PutAlias": 0,
	"PutConditionScores": 0, "PutEvidence": 0, "PutEvidenceIfSame": 0, "VectorsDropped": 0, "PutModel": 0, "PutNameKinds": 0,
	"Postpone": 0, "PutSetting": 0, "PutSource": 0, "PutTag": 0, "RecordSent": 0, "RecordSents": 0, "PruneSent": 0, "Release": 0, "RemoveFromCollection": 0,
	"RemovePin": 0, "RenameCollection": 0, "ReorderCollection": 0, "ReplaceCensus": 0,
	"RequeueAfterCrash": 0, "ResetRunning": 0, "ResetSearch": 0, "Retry": 0,
	"RetryFailed": 0, "SetAsideFailed": 0, "RetrySetAside": 0, "RewriteEvidence": 0, "SaveSearch": 0, "SaveView": 0, "SetActive": 0, "SetDirOrder": 0, "SetDirShows": 0, "SetDirsModified": 0,
	"SetDownload": 0, "SetIgnored": 0, "SetMD5": 0, "SetModelState": 0, "QueueModel": 0, "SetNotDuplicate": 0, "SetNote": 0,
	"SetPending": 0, "SetProbe": 0, "SetVideoProbe": 0, "SetDuration": 0, "SetRoleRule": 0, "SetSeries": 0, "SetStepState": 0,
	"SetTagDescription": 0, "SetTagLinks": 0, "SetTagPicture": 0, "ClearTagPicture": 0, "SetTagMedia": 0, "SetTagByFace": 0, "SetTagFace": 0, "ClearTagFace": 0, "SetFacesApart": 0, "SetFacesHidden": 0, "ClearFacesHidden": 0, "SetFaceMark": 0, "ClearFaceMark": 0, "SetTurn": 0, "SetVisible": 0, "Take": 0, "UpdatePin": 0, "UpdateView": 0,
	"VisitDir": 0, "CheckAlias": 0, "PutImportResult": 0, "PutImportTaggings": 0, "DropImportTaggings": 0,
	"SetPalette": 0, "RetryFailedByExtension": 0, "DropDescribedByExtension": 0, "CancelJobs": 0, "CancelJobsBelow": 0,
	// MergeDue lists the files due and drops the marks of files the merge
	// does not read: a write, though no count reads merge_due
	"MergeDue": 0,
	// the metadata files the app wrote (no count)
	"RecordWritten": 0, "KeepHeld": 0, "ForgetWritten": 0, "RepathWritten": 0,
	// the extensions and what they found (no count; a result changes a
	// site only through SaveSourceRead, which marks it)
	"InsertExtension": 0, "SetExtensionAgreed": 0, "SetExtensionVersion": 0, "SetExtensionOn": 0, "SetExtensionGrant": 0, "SetExtensionScope": 0, "SetExtensionSeen": 0, "SetExtensionServed": 0, "SetExtensionSource": 0, "SetExtensionLevel": 0,
	"RemoveExtension": 0, "PutExtensionResult": 0, "DropExtensionResults": 0,
}

// reads are the methods that change nothing stored, and OnChange.
var reads = []string{
	"OnChange", "LastMarked",
	"Aliases", "Assignments", "AutoOpen", "AutoRules", "AutoRuns", "Batch", "BatchBriefs", "BatchItems", "BatchList", "BatchOf", "BatchPage", "BatchPictures",
	"Batches", "CensusCounts", "Characters", "ChildDirs", "ClassifierDue", "ClassifierRules",
	"CollectionFiles", "Collections", "CollectionsOf", "ConditionScores", "CountAnswered", "CountJobs",
	"CountMarkers", "CountMediaIn", "CountMergeDue", "CountModelJobs", "CountFoundByFace", "CountTagUsesIn", "CountTags", "CountTagsIn", "CountUnhashed",
	"DescribeDue", "Unsettled", "StaleVectors", "Dir", "DirByPath", "DuplicateAnswers", "DuplicateHashes", "EvidenceAfter", "EvidenceFor", "EvidenceOf",
	"ExcludedDirs", "ExistingFiles", "ExportFiles", "ExtSpace", "ExportIDs", "FailedJobs", "FailedOf", "JobsFor", "FileCounts",
	"AnsweredBy", "FileNames", "ScanState", "Files", "FilesAnswered", "FilesAt", "FilesByContent", "FilesMatching",
	"FilesWithEvidence", "CountFilesWithEvidenceIn", "HasChildren", "ImportResult", "ImportTaggings", "HashCounts", "IdentityChoices", "IgnoredNames", "IsMergeDue",
	"LibraryDirs", "LookalikeDismissed", "MarkedFiles", "MarkerModels", "MergeInputs", "Model",
	"Models", "NameKinds", "NotDuplicates", "OriginOf", "Path", "Pins", "ProbedByExtension", "QueryDated", "QueryIDs", "CountQuery", "Related",
	"ReviewCounts", "ReviewGroupFiles", "ReviewGroups", "ReviewItems", "ReviewOf", "RoleRules", "Roles",
	"SearchCoverage", "SearchDue", "SentFor", "SentSummary", "Series", "Setting", "SiteCounts", "SiteOf", "SitesOf", "SourceAuthors",
	"SourcesOf", "SourcesUnread", "StepPaths", "Steps", "CheckStep", "SuggestedCounts", "SuggestedTagsOf", "TableSpace", "TagLinks", "TagPictures", "TagPicture", "Tags", "TagsByID", "TagNamed", "TagsOf",
	"Unhashed", "Descriptions", "CountDescriptions",
	"UnhashedTwins", "Views", "Palettes", "CountPalettesIn", "Unpaletted", "CountUnpaletted", "PalettesLike",
	"Sequence", "SequenceOf", "SequenceMarks", "SequencesIn", "SequenceNots", "SequenceNotPairs", "SequenceInputs", "SequenceDirs", "SequenceDirsDue", "CountSequences", "SuggestedSequences", "ConfirmedSequences", "SequenceLabels",
	"WrittenFiles", "WrittenOf", "HeldBefore", "WrittenSequencesOf", "TagsByFace", "TagsSaidByFace", "TagFaces", "FileTagFaces", "FacesApart", "FacesHidden", "FaceMarks", "FaceMarkFiles", "CountDescribeLeft", "EvidenceFiles",
	"Extension", "Extensions", "ExtensionResultsFor", "NsfwTag", "NsfwDirs", "NsfwOf", "NsfwAt", "NsfwTwins", "FileGroups",
}

// A new method of the Library is a write in the table or a read, so a new
// write cannot skip marking; and each write that marks is called below.
func testEveryMethodIsAWriteOrARead(t *testing.T, _ Store) {
	lib := reflect.TypeFor[c.Library]()
	for i := range lib.NumMethod() {
		name := lib.Method(i).Name
		_, write := writeAreas[name]
		if write == slices.Contains(reads, name) {
			t.Errorf("%s: in both lists or in neither; a write goes in writeAreas with its areas (ADR 0051 §6)", name)
		}
	}
	called := calledWrites()
	for name, areas := range writeAreas {
		if _, ok := lib.MethodByName(name); !ok {
			t.Errorf("%s is listed but not a method of the Library", name)
		}
		if areas != 0 && !called[name] {
			t.Errorf("%s marks %v but is not called in markedWrites", name, areas)
		}
	}
	checkEveryQuietWriteIsRunOrSaidWhy(t)
}

// told gathers what the library tells.
type told struct {
	mu      sync.Mutex
	areas   c.Area
	changes []c.Change
}

func listen(l Store) *told {
	r := &told{}
	l.OnChange(func(ch c.Change) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.areas |= ch.Areas
		r.changes = append(r.changes, ch)
	})
	return r
}

// take returns the areas told since the last take, and forgets them.
func (r *told) take() c.Area {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.areas
	r.areas, r.changes = 0, nil
	return a
}

// marksSeed is the seeded library the writes run on: a library folder with
// rich files (a confirmed tag, a suggestion, a Not sure item and a new name
// each, read as from a site), tags, a batch, and the counts read before
// each write.
type marksSeed struct {
	lib   c.DirID
	tags  []c.TagID
	batch c.BatchID
	m     c.DirID  // /lib/m, where file makes its files
	first c.FileID // the file of the batch
	n     int
	told  *told
	// start is called by each write just before the write it tests.
	start func()
}

// file makes a new file in /lib/m with everything a count reads.
func (s *marksSeed) file(t *testing.T, l Store) c.FileID {
	t.Helper()
	s.n++
	id := scanOne(t, l, "/lib/m", fmt.Sprintf("f%03d.png", s.n), int64(s.n), fmt.Sprintf("md5-%d", s.n))
	unsure := c.ReviewItem{
		Kind: c.ReviewUnsure, Type: c.TagGeneral, Key: c.ReviewKey(s.tags[2:3]), Score: 0.5,
		Candidates: []c.TagAssignment{suggestion(s.tags[2], 0.5)},
	}
	name := c.ReviewItem{
		Kind: c.ReviewUnresolved, Type: c.TagGeneral, Key: "neko", Score: 0.8,
		Proposed: &c.Tag{Type: c.TagGeneral, Name: "neko"},
	}
	_, err := l.SaveMerges(ctx, []c.MergeOutput{{File: id, Result: c.MergeResult{
		Assignments: []c.TagAssignment{suggestion(s.tags[1], 0.8)}, Review: []c.ReviewItem{unsure, name},
	}}})
	testkit.Must(t, err)
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{id}, s.tags[0], c.TagConfirmed))
	read(t, l, id, "v1", "pixiv", fmt.Sprintf("https://pixiv.net/%d", s.n))
	return id
}

// dir makes a new folder in /lib with a rich file.
func (s *marksSeed) dir(t *testing.T, l Store) (c.DirID, c.FileID) {
	t.Helper()
	s.n++
	path := fmt.Sprintf("/lib/d%03d", s.n)
	id := scanOne(t, l, path, "x.png", 1, "")
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{id}, s.tags[0], c.TagConfirmed))
	read(t, l, id, "v1", "pixiv", "")
	d, err := l.DirByPath(ctx, p(path))
	testkit.Must(t, err)
	return d.ID, id
}

// group makes two new files in /lib/m a group that was found, and returns
// its lead.
func (s *marksSeed) group(t *testing.T, l Store) c.FileID {
	t.Helper()
	lead, part := s.file(t, l), s.file(t, l)
	files, err := l.Files(ctx, []c.FileID{lead, part})
	testkit.Must(t, err)
	testkit.Must(t, l.SetFoundGroups(ctx, s.m, []c.FoundGroup{foundGroup(files[0].Name, files[1].Name)}))
	return lead
}

func seedMarks(t *testing.T, l Store) *marksSeed {
	t.Helper()
	s := &marksSeed{lib: markLibrary(t, l, "/lib"), tags: makeTags(t, l, "a", "b", "c", "d")}
	first := s.file(t, l)
	m, err := l.DirByPath(ctx, p("/lib/m"))
	testkit.Must(t, err)
	s.m = m.ID
	b, err := l.CreateBatch(ctx, c.Batch{Site: "pixiv", Dir: s.lib, StartedAt: t0}, []c.FileID{first})
	testkit.Must(t, err)
	s.batch, s.first = b, first
	s.told = listen(l)
	s.start = func() { s.told.take() }
	return s
}

// markedWrite calls one write after making what it needs; it calls
// s.start just before the write it tests.
type markedWrite struct {
	name string
	call func(t *testing.T, l Store, s *marksSeed) error
}

// marksFiles fails unless the write just made, which changed the tag NSFW
// on a file, told the files area (ADR 0079).
func marksFiles(t *testing.T, s *marksSeed, err error) error {
	t.Helper()
	s.told.mu.Lock()
	defer s.told.mu.Unlock()
	if s.told.areas&aF == 0 {
		t.Errorf("a change of the tag NSFW told %v, want the files too", s.told.areas)
	}
	return err
}

// one is a file ID as a list.
func one(id c.FileID) []c.FileID { return []c.FileID{id} }

// fileWrites are the writes that change which files count.
var fileWrites = []markedWrite{
	{"UpsertScan", func(t *testing.T, l Store, s *marksSeed) error {
		s.start()
		return l.UpsertScan(ctx, p("/lib/m"), []c.ScanEntry{entry("new.png", 1, t0)})
	}},
	{"MarkMissing", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.MarkMissing(ctx, one(id))
	}},
	{"MarkGone", func(t *testing.T, l Store, s *marksSeed) error {
		d, _ := s.dir(t, l)
		id := s.file(t, l)
		s.start()
		return l.MarkGone(ctx, []c.DirID{d}, one(id))
	}},
	{"MarkDirsMissing", func(t *testing.T, l Store, s *marksSeed) error {
		d, _ := s.dir(t, l)
		s.start()
		return l.MarkDirsMissing(ctx, []c.DirID{d})
	}},
	{"RemoveMissing", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		gone(t, l, id)
		s.start()
		_, err := l.RemoveMissing(ctx, one(id))
		return err
	}},
	{"MarkDeleted", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.MarkDeleted(ctx, one(id), t0)
	}},
	{"PurgeDeleted", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		testkit.Must(t, l.MarkDeleted(ctx, one(id), t0))
		s.start()
		_, err := l.PurgeDeleted(ctx, t0.Add(time.Hour))
		return err
	}},
	{"MoveFile", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		out, err := l.EnsureDir(ctx, p("/elsewhere/moved"))
		testkit.Must(t, err)
		s.start()
		return l.MoveFile(ctx, id, out.ID, "moved.png", c.KindImage)
	}},
	{"SetFileAside", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		gone(t, l, id)
		s.start()
		return l.SetFileAside(ctx, id)
	}},
	{"MoveDir", func(t *testing.T, l Store, s *marksSeed) error {
		d, _ := s.dir(t, l)
		out, err := l.EnsureDir(ctx, p("/elsewhere"))
		testkit.Must(t, err)
		s.start()
		return l.MoveDir(ctx, d, out.ID, fmt.Sprintf("out%03d", s.n))
	}},
	{"SetFoundGroups", func(t *testing.T, l Store, s *marksSeed) error {
		s.group(t, l)
		s.start()
		return l.SetFoundGroups(ctx, s.m, nil)
	}},
	{"GroupFiles", func(t *testing.T, l Store, s *marksSeed) error {
		a, b := s.file(t, l), s.file(t, l)
		s.start()
		return l.GroupFiles(ctx, 0, a, one(b))
	}},
	{"Ungroup", func(t *testing.T, l Store, s *marksSeed) error {
		lead := s.group(t, l)
		s.start()
		return l.Ungroup(ctx, 0, one(lead))
	}},
	{"SetExcluded", func(t *testing.T, l Store, s *marksSeed) error {
		d, _ := s.dir(t, l)
		s.start()
		return l.SetExcluded(ctx, d, "not wanted")
	}},
	{"SetDirHidden", func(t *testing.T, l Store, s *marksSeed) error {
		d, _ := s.dir(t, l)
		s.start()
		return l.SetDirHidden(ctx, d, true)
	}},
	{"SetKindByExtension", func(t *testing.T, l Store, s *marksSeed) error {
		s.file(t, l)
		s.start()
		_, err := l.SetKindByExtension(ctx, []string{"png"}, c.KindOther)
		return err
	}},
	{"SetDirsNsfw", func(t *testing.T, l Store, s *marksSeed) error {
		d, _ := s.dir(t, l)
		s.start()
		return l.SetDirsNsfw(ctx, 0, []c.DirID{d}, true)
	}},
	{"SetState", func(t *testing.T, l Store, s *marksSeed) error {
		id, tag := s.file(t, l), nsfwTag(t, l)
		s.start()
		return marksFiles(t, s, l.SetState(ctx, 0, one(id), tag, c.TagConfirmed))
	}},
	{"TakeOff", func(t *testing.T, l Store, s *marksSeed) error {
		id, tag := s.file(t, l), nsfwTag(t, l)
		markFiles(t, l, id)
		s.start()
		return marksFiles(t, s, l.TakeOff(ctx, 0, one(id), tag))
	}},
	{"SettleTags", func(t *testing.T, l Store, s *marksSeed) error {
		id, tag := s.file(t, l), nsfwTag(t, l)
		s.start()
		return marksFiles(t, s, l.SettleTags(ctx, 0, one(id), []c.TagDecision{{Tag: tag, State: c.TagConfirmed}}))
	}},
	{"MergeTags", func(t *testing.T, l Store, s *marksSeed) error {
		id, tag, from := s.file(t, l), nsfwTag(t, l), makeTags(t, l, "adult")[0]
		testkit.Must(t, l.SetState(ctx, 0, one(id), from, c.TagConfirmed))
		s.start()
		return marksFiles(t, s, l.MergeTags(ctx, 0, from, tag))
	}},
	{"ClaimNew", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		_, err := l.ClaimNew(ctx, id)
		return err
	}},
	{"AttachFile", func(t *testing.T, l Store, s *marksSeed) error {
		old := s.file(t, l)
		gone(t, l, old)
		moved := scanOne(t, l, "/lib/attached", fmt.Sprintf("a%03d.png", s.n), int64(s.n), "")
		s.start()
		return l.AttachFile(ctx, moved, old)
	}},
	{"ResolveIdentityChoice", func(t *testing.T, l Store, s *marksSeed) error {
		old := s.file(t, l)
		gone(t, l, old)
		found := scanOne(t, l, "/lib/chosen", fmt.Sprintf("c%03d.png", s.n), int64(s.n), "")
		testkit.Must(t, l.AddIdentityChoice(ctx, found, []c.FileID{old}))
		s.start()
		return l.ResolveIdentityChoice(ctx, found, old)
	}},
	{"SetLibrary", func(t *testing.T, l Store, s *marksSeed) error {
		id := scanOne(t, l, "/outside", "o.png", 1, "")
		testkit.Must(t, l.SetState(ctx, 0, one(id), s.tags[0], c.TagConfirmed))
		read(t, l, id, "v1", "pixiv", "")
		d, err := l.DirByPath(ctx, p("/outside"))
		testkit.Must(t, err)
		s.start()
		return l.SetLibrary(ctx, d.ID, true)
	}},
	{"PruneVisited", func(t *testing.T, l Store, s *marksSeed) error {
		scanOne(t, l, "/visited", "v.png", 1, "")
		s.start()
		_, err := l.PruneVisited(ctx, time.Now().AddDate(100, 0, 0), nil)
		return err
	}},
}

// tagWrites are the writes of tags, suggestions and review items.
var tagWrites = []markedWrite{
	{"SetState", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.SetState(ctx, 0, one(id), s.tags[1], c.TagConfirmed)
	}},
	{"TakeOff", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.TakeOff(ctx, 0, []c.FileID{id, s.first}, s.tags[0])
	}},
	{"AutoTag", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		_, err := l.AutoTag(ctx, t0, []c.TagAssignment{sureOf(id, s.tags[1])})
		return err
	}},
	{"TakeBackAutoRun", func(t *testing.T, l Store, s *marksSeed) error {
		_, err := l.AutoTag(ctx, t0, []c.TagAssignment{sureOf(s.file(t, l), s.tags[2])})
		testkit.Must(t, err)
		s.start()
		_, err = l.TakeBackAutoRun(ctx, 0, s.tags[2], t0)
		return err
	}},
	{"SettleTags", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.SettleTags(ctx, 0, one(id), []c.TagDecision{{Tag: s.tags[2], State: c.TagConfirmed}})
	}},
	{"SaveMerges", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		_, err := l.SaveMerges(ctx, []c.MergeOutput{{File: id, Result: c.MergeResult{}}})
		return err
	}},
	{"ResolveReview", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		items, err := l.ReviewOf(ctx, id)
		testkit.Must(t, err)
		s.start()
		return l.ResolveReview(ctx, items[0].ID)
	}},
	{"PutRecheck", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.PutRecheck(ctx, []c.ReviewItem{recheck(id, s.tags[0])})
	}},
	{"ResolveRecheck", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		testkit.Must(t, l.PutRecheck(ctx, []c.ReviewItem{recheck(id, s.tags[0])}))
		s.start()
		return l.ResolveRecheck(ctx, one(id), s.tags[0])
	}},
	{"MergeDuplicate", func(t *testing.T, l Store, s *marksSeed) error {
		removed, kept := s.file(t, l), s.file(t, l)
		testkit.Must(t, l.SetState(ctx, 0, one(removed), s.tags[3], c.TagConfirmed))
		s.start()
		return l.MergeDuplicate(ctx, 0, removed, kept)
	}},
}

// vocabularyWrites are the writes of the tags themselves.
var vocabularyWrites = []markedWrite{
	{"MergeTags", func(t *testing.T, l Store, s *marksSeed) error {
		from := makeTags(t, l, fmt.Sprintf("from%03d", s.n))[0]
		id := s.file(t, l)
		testkit.Must(t, l.SetState(ctx, 0, one(id), from, c.TagConfirmed))
		s.start()
		return l.MergeTags(ctx, 0, from, s.tags[3])
	}},
	{"DeleteTag", func(t *testing.T, l Store, s *marksSeed) error {
		tag := makeTags(t, l, fmt.Sprintf("gone%03d", s.n))[0]
		id := s.file(t, l)
		testkit.Must(t, l.SetState(ctx, 0, one(id), tag, c.TagConfirmed))
		s.start()
		return l.DeleteTag(ctx, 0, tag)
	}},
	{"DeleteEmptyTags", func(t *testing.T, l Store, s *marksSeed) error {
		tag := makeTags(t, l, fmt.Sprintf("empty%03d", s.n))[0]
		id := s.file(t, l)
		testkit.Must(t, l.SetState(ctx, 0, one(id), tag, c.TagRejected))
		s.start()
		_, err := l.DeleteEmptyTags(ctx, 0, nil)
		return err
	}},
}

// siteWrites are the writes of the sites read and of the batches.
var siteWrites = []markedWrite{
	{"LinkSource", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		src, err := l.PutSource(ctx, c.Source{Site: "twitter", PostURL: fmt.Sprintf("https://x.com/%d", s.n)})
		testkit.Must(t, err)
		s.start()
		return l.LinkSource(ctx, id, src)
	}},
	{"SaveSourceRead", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.SaveSourceRead(ctx, c.SourceRead{File: id, Version: "v2", Site: "twitter", Confidence: 0.9})
	}},
	{"ResetSourceReads", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.ResetSourceReads(ctx, one(id))
	}},
	{"CreateBatch", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		_, err := l.CreateBatch(ctx, c.Batch{Site: "pixiv", Dir: s.lib, StartedAt: t0}, one(id))
		return err
	}},
	{"SaveBatches", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.SaveBatches(ctx, nil, []c.BatchGroup{{Site: "pixiv", Dir: s.lib, StartedAt: t0.Add(time.Hour), Files: one(id)}})
	}},
	{"LabelBatch", func(t *testing.T, l Store, s *marksSeed) error {
		s.start()
		return l.LabelBatch(ctx, 0, s.batch, fmt.Sprintf("label %d", s.n))
	}},
}

// stepWrites are the writes that touch many tables.
var stepWrites = []markedWrite{
	{"UndoStep", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		step := newStep(t, l, "tag.confirm")
		testkit.Must(t, l.SetState(ctx, step, one(id), s.tags[3], c.TagConfirmed))
		s.start()
		_, err := l.UndoStep(ctx, step)
		return err
	}},
	{"RedoStep", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		step := newStep(t, l, "tag.confirm")
		testkit.Must(t, l.SetState(ctx, step, one(id), s.tags[3], c.TagConfirmed))
		_, err := l.UndoStep(ctx, step)
		testkit.Must(t, err)
		s.start()
		_, err = l.RedoStep(ctx, step)
		return err
	}},
	{"ImportFiles", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		_, err := l.ImportFiles(ctx, 0, []c.ImportFile{{File: id, Tags: []c.FileTag{{Tag: s.tags[3], State: c.TagConfirmed}}}})
		return err
	}},
}

// ruleWrites are the writes of the classifier's rules.
var ruleWrites = []markedWrite{
	{"PutClassifierRule", func(t *testing.T, l Store, s *marksSeed) error {
		s.start()
		return l.PutClassifierRule(ctx, aRule(s.tags[3]))
	}},
	{"DeleteClassifierRule", func(t *testing.T, l Store, s *marksSeed) error {
		testkit.Must(t, l.PutClassifierRule(ctx, aRule(s.tags[2])))
		s.start()
		return l.DeleteClassifierRule(ctx, s.tags[2], siglip)
	}},
}

// aRule is a phrase rule of the tag.
func aRule(tag c.TagID) c.ClassifierRule {
	return c.ClassifierRule{Tag: tag, Model: siglip, Kind: c.RulePhrase, Weights: []float32{1}, CalibA: 1, Version: 1, FittedAt: t0}
}

// sequenceWrites are the writes of the sequences.
var sequenceWrites = []markedWrite{
	{"MakeSequence", func(t *testing.T, l Store, s *marksSeed) error {
		a, b := s.file(t, l), s.file(t, l)
		s.start()
		_, err := l.MakeSequence(ctx, 0, c.Sequence{Name: "s", Steps: steps(a, b)})
		return err
	}},
	{"SaveFoundSequences", func(t *testing.T, l Store, s *marksSeed) error {
		a, b := s.file(t, l), s.file(t, l)
		s.start()
		return l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "found", Steps: steps(a, b)}})
	}},
	{"SetSequenceSteps", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.sequence(t, l)
		seq, err := l.Sequence(ctx, id)
		testkit.Must(t, err)
		s.start()
		return l.SetSequenceSteps(ctx, 0, id, []c.SequenceStep{seq.Steps[1], seq.Steps[0]})
	}},
	{"RenameSequence", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.sequence(t, l)
		s.start()
		return l.RenameSequence(ctx, 0, id, "renamed")
	}},
	{"ConfirmSequence", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.sequence(t, l)
		s.start()
		return l.ConfirmSequence(ctx, 0, id)
	}},
	{"NotStep", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.sequence(t, l)
		seq, err := l.Sequence(ctx, id)
		testkit.Must(t, err)
		s.start()
		return l.NotStep(ctx, 0, id, seq.Steps[0].File)
	}},
	{"RejectSequence", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.sequence(t, l)
		s.start()
		return l.RejectSequence(ctx, 0, id)
	}},
	{"AddSequenceNots", func(t *testing.T, l Store, s *marksSeed) error {
		a, b := s.file(t, l), s.file(t, l)
		s.start()
		return l.AddSequenceNots(ctx, 0, []c.DuplicatePair{{A: a, B: b}})
	}},
}

// sequence makes a suggested sequence of two new files.
func (s *marksSeed) sequence(t *testing.T, l Store) c.SequenceID {
	t.Helper()
	a, b := s.file(t, l), s.file(t, l)
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "found", Steps: steps(a, b)}}))
	seq, ok, err := l.SequenceOf(ctx, a)
	testkit.Must(t, err)
	if !ok {
		t.Fatal("no sequence found")
	}
	return seq.ID
}

// unmarkedWrites are some of the writes that mark nothing: no count may
// change by them.
var unmarkedWrites = []markedWrite{
	{"RewriteEvidence", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.RewriteEvidence(ctx, []c.Evidence{rawRow(id, c.ProducerClassifier)},
			[]c.EvidenceDrop{{File: id, Producer: c.ProducerSidecar}})
	}},
	{"PutTag", func(t *testing.T, l Store, s *marksSeed) error {
		s.start()
		_, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "neko"})
		return err
	}},
	{"SetIgnored", func(t *testing.T, l Store, s *marksSeed) error {
		s.start()
		return l.SetIgnored(ctx, 0, "neko", true)
	}},
	{"SetPalette", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.SetPalette(ctx, id, c.Palette{Version: 1, Swatches: []c.Swatch{{Lab: c.Lab{L: 600, A: 200, B: 100}, Share: 1000}}})
	}},
	{"SetDuration", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		testkit.Must(t, l.SetProbe(ctx, id, c.ProbeInfo{Width: 8, Height: 8}))
		s.start()
		return l.SetDuration(ctx, id, 700)
	}},
	{"SetVideoProbe", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.SetVideoProbe(ctx, id, c.VideoProbe{Width: 8, Height: 8, DurationMs: 700})
	}},
	{"SetProbe", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.SetProbe(ctx, id, c.ProbeInfo{Width: 8, Height: 8, MD5: "other"})
	}},
	{"PutEvidence", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.PutEvidence(ctx, []c.Evidence{rawRow(id, c.ProducerSidecar)})
	}},
	{"SetNote", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.SetNote(ctx, 0, id, "a note")
	}},
	{"MarkMergeDue", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.MarkMergeDue(ctx, one(id), false)
	}},
	{"AnswerDuplicates", func(t *testing.T, l Store, s *marksSeed) error {
		a, b := s.file(t, l), s.file(t, l)
		s.start()
		return l.AnswerDuplicates(ctx, 0, []c.FileID{a, b}, c.AnswerNotSame)
	}},
	{"PutExtensionResult", func(t *testing.T, l Store, s *marksSeed) error {
		id := s.file(t, l)
		s.start()
		return l.PutExtensionResult(ctx, result(id, "x", "source.find"))
	}},
}

// markedWrites are the writes in the order the tests call them.
var markedWrites = slices.Concat(fileWrites, tagWrites, vocabularyWrites, siteWrites, stepWrites, ruleWrites, sequenceWrites, unmarkedWrites)

// recheck is a Recheck item of a tag on a file.
func recheck(file c.FileID, tag c.TagID) c.ReviewItem {
	return c.ReviewItem{
		File: file, Kind: c.ReviewRecheck, Type: c.TagGeneral, Key: c.ReviewKey([]c.TagID{tag}), Score: 0.5,
		Candidates: []c.TagAssignment{suggestion(tag, 0.5)},
	}
}

// Each write tells at least the areas of its row in the table.
func testEachWriteMarksItsAreas(t *testing.T, l Store) {
	s := seedMarks(t, l)
	for _, w := range markedWrites {
		if err := w.call(t, l, s); err != nil {
			t.Fatalf("%s: %v", w.name, err)
		}
		want, got := writeAreas[w.name], s.told.take()
		if got&want != want {
			t.Errorf("%s told %v, want at least %v", w.name, got, want)
		}
		if want == 0 && got != 0 {
			t.Errorf("%s marks nothing in the table but told %v", w.name, got)
		}
	}
	runQuietGroups(t, l, s, func() { s.told.take() }, func(name string) {
		if got := s.told.take(); got != 0 {
			t.Errorf("%s marks nothing in the table but told %v", name, got)
		}
	})
}

// heldCounts are the counts the count service holds (ADR 0051 §5), read
// straight from the store, each with the areas it is read from.
func heldCounts(t *testing.T, l Store, s *marksSeed) map[string]heldCount {
	t.Helper()
	out := map[string]heldCount{}
	put := func(name string, areas c.Area, v any, err error) {
		t.Helper()
		testkit.Must(t, err)
		out[name] = heldCount{areas: areas, value: v}
	}
	for _, nsfw := range []c.NsfwChoice{c.NsfwAll, c.NsfwHide} {
		as := " nsfw " + string(nsfw)
		review, err := l.ReviewCounts(ctx, nsfw)
		put("review"+as, c.ReviewCountAreas, review, err)
		sites, err := l.SiteCounts(ctx, nsfw)
		put("sites"+as, c.SiteCountAreas, sites, err)
		for _, hidden := range []bool{false, true} {
			uses, err := l.CountTagsIn(ctx, c.Query{ShowHidden: hidden, Nsfw: nsfw})
			put(fmt.Sprintf("tag uses (hidden %v)%s", hidden, as), c.TagUseAreas, uses, err)
		}
		suggested, err := l.SuggestedCounts(ctx, nsfw)
		put("suggested"+as, c.SuggestedAreas, suggested, err)
		sequences, err := l.CountSequences(ctx, nsfw)
		put("sequences"+as, c.SequenceCountAreas, sequences, err)
		for i, q := range heldViews(s) {
			q.Nsfw = nsfw
			uses, err := l.CountTagUsesIn(ctx, q)
			put(fmt.Sprintf("in view %d%s", i, as), c.InViewAreas(q), uses, err)
		}
	}
	return out
}

// heldViews are the views whose "Tags in this view" is held.
func heldViews(s *marksSeed) []c.Query {
	return []c.Query{
		{},
		{WholeLibrary: true},
		{Dirs: []c.DirID{s.m}},
		{Dirs: []c.DirID{s.lib}, Recursive: true, InLibrary: true},
		{WholeLibrary: true, Site: "pixiv"},
		{WholeLibrary: true, Batch: s.batch},
	}
}

type heldCount struct {
	areas c.Area
	value any
}

// A count that changed by a write had an area it is read from marked: no
// mark is missing, and no count depends on an area it does not name.
func testNoCountChangesWithoutItsMark(t *testing.T, l Store) {
	s := seedMarks(t, l)
	var before map[string]heldCount
	s.start = func() {
		before = heldCounts(t, l, s)
		s.told.take()
	}
	moved := map[string]bool{}
	for _, w := range markedWrites {
		if err := w.call(t, l, s); err != nil {
			t.Fatalf("%s: %v", w.name, err)
		}
		marked := s.told.take()
		for name, now := range heldCounts(t, l, s) {
			if reflect.DeepEqual(before[name].value, now.value) {
				continue
			}
			moved[name] = true
			if marked&now.areas == 0 {
				t.Errorf("%s changed %s (read from %v) but told %v:\n before %v\n after  %v",
					w.name, name, now.areas, marked, before[name].value, now.value)
			}
		}
	}
	if len(moved) < len(before) {
		t.Errorf("the writes moved only %d of the %d counts; the test proves little: %v", len(moved), len(before), moved)
	}
	checkQuietGroupsMoveNoCount(t, l, s)
}

// checkQuietGroupsMoveNoCount runs the quiet groups: no count moves by a
// write that marks nothing. The counts read after a write are those
// before the next.
func checkQuietGroupsMoveNoCount(t *testing.T, l Store, s *marksSeed) {
	t.Helper()
	var before map[string]heldCount
	made := func() {
		before = heldCounts(t, l, s)
		s.told.take()
	}
	runQuietGroups(t, l, s, made, func(name string) {
		after := heldCounts(t, l, s)
		for count, now := range after {
			if !reflect.DeepEqual(before[count].value, now.value) {
				t.Errorf("%s marks nothing but changed %s:\n before %v\n after  %v", name, count, before[count].value, now.value)
			}
		}
		before = after
	})
}

// A write that fails tells nothing and changes nothing.
func testAFailedWriteTellsNothing(t *testing.T, l Store) {
	s := seedMarks(t, l)
	id := s.file(t, l)
	before := heldCounts(t, l, s)
	s.told.take()
	err := l.SettleTags(ctx, 0, one(id), []c.TagDecision{{Tag: s.tags[1], State: c.TagConfirmed}, {Tag: 9999, State: c.TagConfirmed}})
	if err == nil {
		t.Fatal("settling with an unknown tag worked")
	}
	if got := s.told.take(); got != 0 {
		t.Errorf("a failed write told %v", got)
	}
	if after := heldCounts(t, l, s); !reflect.DeepEqual(before, after) {
		t.Errorf("a failed write changed the counts:\n before %v\n after  %v", before, after)
	}
}

// Each change has the next sequence; OnChange(nil) stops the telling.
func testChangesAreToldInOrder(t *testing.T, l Store) {
	s := seedMarks(t, l)
	s.file(t, l)
	s.told.mu.Lock()
	seqs := []uint64{}
	for _, ch := range s.told.changes {
		seqs = append(seqs, ch.Seq)
	}
	s.told.mu.Unlock()
	if len(seqs) < 2 {
		t.Fatalf("changes told %v", seqs)
	}
	for i := 1; i < len(seqs); i++ {
		if seqs[i] <= seqs[i-1] {
			t.Errorf("sequence not rising: %v", seqs)
		}
	}
	l.OnChange(nil)
	s.told.take()
	s.file(t, l)
	if got := s.told.take(); got != 0 {
		t.Errorf("told %v after OnChange(nil)", got)
	}
}

// LastMarked is the sequence of the last write that marked one of the
// areas asked: a write of another area leaves it.
func testLastMarkedFollowsItsAreas(t *testing.T, l Store) {
	s := seedMarks(t, l)
	if got := l.LastMarked(c.AreaRules); got != 0 {
		t.Errorf("rules marked %d before any rule was written", got)
	}
	testkit.Must(t, l.PutClassifierRule(ctx, aRule(s.tags[0])))
	rules := l.LastMarked(c.AreaRules)
	if rules == 0 {
		t.Fatal("a rule written left LastMarked at 0")
	}
	s.file(t, l)
	if got := l.LastMarked(c.AreaRules); got != rules {
		t.Errorf("a file's writes moved the rules' mark from %d to %d", rules, got)
	}
	files := l.LastMarked(c.AreaFiles)
	if files <= rules {
		t.Errorf("files marked %d, not after the rule's %d", files, rules)
	}
	if got := l.LastMarked(c.AreaFiles | c.AreaRules); got != files {
		t.Errorf("files or rules marked %d, want the later %d", got, files)
	}
	testkit.Must(t, l.DeleteClassifierRule(ctx, s.tags[0], siglip))
	if got := l.LastMarked(c.AreaRules); got <= files {
		t.Errorf("a rule deleted left the rules' mark at %d", got)
	}
}
