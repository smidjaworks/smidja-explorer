package libtest

import (
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The writes that mark nothing (0 in writeAreas) on the tables a count
// reads (files and folders, tags and aliases, faces): each must leave every
// count as it was. They run in groups, one after another on what the
// group made, so the counts read after one stand for the counts before the
// next. Every other write of 0 areas is called in unmarkedWrites
// (changes.go), or is in notRun with what it writes.

// quiet is what a group's writes are called on.
type quiet struct {
	file, other c.FileID // two rich files of /lib/m
	dir         c.DirID  // a folder of the library with a rich file
	tag         c.TagID  // a tag on file
	person      c.TagID  // a person, on file
	character   c.TagID
	series      c.TagID
}

// quietWrite is one write of a group.
type quietWrite struct {
	name string
	call func(t *testing.T, l Store, q quiet) error
}

// quietGroup is writes called one after another on what makeQuiet made
// for the group.
type quietGroup struct {
	name   string
	writes []quietWrite
}

// makeQuiet makes what the groups' writes are called on.
func makeQuiet(t *testing.T, l Store, s *marksSeed) quiet {
	t.Helper()
	q := quiet{file: s.file(t, l), other: s.file(t, l), tag: s.tags[0]}
	q.dir, _ = s.dir(t, l)
	n := s.n
	for _, tag := range []struct {
		id  *c.TagID
		typ c.TagType
	}{{&q.person, c.TagPerson}, {&q.character, c.TagCharacter}, {&q.series, c.TagSeries}} {
		id, err := l.PutTag(ctx, 0, c.Tag{Type: tag.typ, Name: fmt.Sprintf("%s %03d", tag.typ, n)})
		testkit.Must(t, err)
		*tag.id = id
	}
	testkit.Must(t, l.SetState(ctx, 0, one(q.file), q.person, c.TagConfirmed))
	return q
}

// quietGroups are the groups, by the tables they write.
var quietGroups = []quietGroup{
	{"files", quietFileWrites},
	{"folders", quietFolderWrites},
	{"tags", quietTagWrites},
	{"faces", quietFaceWrites},
}

var quietFileWrites = []quietWrite{
	{"SetMD5", func(t *testing.T, l Store, q quiet) error {
		_, err := l.SetMD5(ctx, fileOf(t, l, q.file), "md5-quiet")
		return err
	}},
	{"SetTurn", func(_ *testing.T, l Store, q quiet) error { return l.SetTurn(ctx, q.file, 1) }},
	{"SetVisible", func(_ *testing.T, l Store, q quiet) error { l.SetVisible(one(q.file)); return nil }},
	{"AddIdentityChoice", func(_ *testing.T, l Store, q quiet) error {
		return l.AddIdentityChoice(ctx, q.file, one(q.other))
	}},
	{"DismissLookalikes", func(_ *testing.T, l Store, q quiet) error {
		return l.DismissLookalikes(ctx, 0, q.file, one(q.other))
	}},
	{"AnswerCopy", func(_ *testing.T, l Store, q quiet) error {
		return l.AnswerCopy(ctx, 0, q.file, one(q.other), c.AnswerNotSame)
	}},
	{"SetNotDuplicate", func(_ *testing.T, l Store, q quiet) error {
		return l.SetNotDuplicate(ctx, 0, c.TagPair{A: q.tag, B: q.person})
	}},
	{"PutSource", func(_ *testing.T, l Store, _ quiet) error {
		_, err := l.PutSource(ctx, c.Source{Site: "twitter", PostURL: "https://x.com/quiet"})
		return err
	}},
	{"DeleteEvidence", func(t *testing.T, l Store, q quiet) error {
		testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{rawRow(q.file, c.ProducerTagger)}))
		return l.DeleteEvidence(ctx, q.file, c.ProducerTagger, "")
	}},
	{"PutEvidenceIfSame", func(t *testing.T, l Store, q quiet) error {
		read := c.VersionOf(fileOf(t, l, q.file))
		_, err := l.PutEvidenceIfSame(ctx, []c.Evidence{rawRow(q.file, c.ProducerTagger)}, []c.FileVersion{read})
		return err
	}},
	{"VectorsDropped", func(_ *testing.T, l Store, q quiet) error { return l.VectorsDropped(ctx, one(q.file)) }},
	{"DeleteEvidenceOf", func(_ *testing.T, l Store, q quiet) error {
		return l.DeleteEvidenceOf(ctx, []c.FileID{q.file, q.other}, c.ProducerSidecar, "")
	}},
	{"DropDescribedByExtension", func(_ *testing.T, l Store, _ quiet) error {
		_, err := l.DropDescribedByExtension(ctx, []string{"png"})
		return err
	}},
	{"MarkAllMergeDue", func(_ *testing.T, l Store, _ quiet) error { return l.MarkAllMergeDue(ctx) }},
	{"MergeDue", func(_ *testing.T, l Store, _ quiet) error { _, err := l.MergeDue(ctx, 100); return err }},
}

var quietFolderWrites = []quietWrite{
	{"EnsureDir", func(_ *testing.T, l Store, _ quiet) error { _, err := l.EnsureDir(ctx, p("/lib/quiet")); return err }},
	{"EnsureDirs", func(_ *testing.T, l Store, _ quiet) error {
		_, err := l.EnsureDirs(ctx, []string{p("/lib/quiet/below"), p("/elsewhere/quiet")})
		return err
	}},
	{"VisitDir", func(_ *testing.T, l Store, q quiet) error { return l.VisitDir(ctx, q.dir, true) }},
	{"SetDirOrder", func(_ *testing.T, l Store, q quiet) error {
		return l.SetDirOrder(ctx, q.dir, []c.SortBy{{Key: c.SortName, Ascending: true}})
	}},
	{"SetDirShows", func(_ *testing.T, l Store, q quiet) error { return l.SetDirShows(ctx, q.dir, "videos") }},
	{"SetDirsModified", func(_ *testing.T, l Store, q quiet) error {
		return l.SetDirsModified(ctx, map[c.DirID]time.Time{q.dir: t0})
	}},
	{"SetRoleRule", func(_ *testing.T, l Store, q quiet) error {
		return l.SetRoleRule(ctx, 0, q.dir, c.RoleTaggerImagePhoto, c.RoleNever)
	}},
}

var quietTagWrites = []quietWrite{
	{"PutAutoRule", func(_ *testing.T, l Store, q quiet) error {
		return l.PutAutoRule(ctx, c.AutoRule{Tag: q.tag, Percent: 95, On: true})
	}},
	{"DeleteAutoRule", func(_ *testing.T, l Store, q quiet) error { return l.DeleteAutoRule(ctx, q.tag) }},
	{"SetTagDescription", func(_ *testing.T, l Store, q quiet) error {
		return l.SetTagDescription(ctx, 0, q.tag, "a quiet tag")
	}},
	{"SetTagLinks", func(_ *testing.T, l Store, q quiet) error {
		return l.SetTagLinks(ctx, 0, q.tag, []c.TagLink{{URL: "https://example.test/quiet", Title: "quiet"}})
	}},
	{"SetTagPicture", func(_ *testing.T, l Store, q quiet) error {
		return l.SetTagPicture(ctx, 0, cutFrom(q.tag, q.file, "quiet"))
	}},
	{"ClearTagPicture", func(_ *testing.T, l Store, q quiet) error { return l.ClearTagPicture(ctx, 0, q.tag) }},
	{"SetTagMedia", func(_ *testing.T, l Store, q quiet) error { return l.SetTagMedia(ctx, 0, q.tag, c.TagForImage) }},
	{"SetSeries", func(_ *testing.T, l Store, q quiet) error {
		return l.SetSeries(ctx, 0, q.character, []c.TagID{q.series})
	}},
	{"PutAlias", func(_ *testing.T, l Store, q quiet) error {
		return l.PutAlias(ctx, 0, c.Alias{Text: "quiet alias", Tag: q.tag, Origin: c.AliasManual})
	}},
	{"CheckAlias", func(_ *testing.T, l Store, _ quiet) error { return l.CheckAlias(ctx, 0, "quiet alias") }},
	{"DeleteAlias", func(_ *testing.T, l Store, _ quiet) error { return l.DeleteAlias(ctx, 0, "quiet alias") }},
	{"PutNameKinds", func(_ *testing.T, l Store, q quiet) error {
		return l.PutNameKinds(ctx, []c.NameKind{{Key: "neko", Kind: c.TagCharacter, Files: 3}}, c.NamesDue{Tags: []c.TagID{q.tag}, Keys: []string{"neko"}})
	}},
	{"ReplaceCensus", func(_ *testing.T, l Store, q quiet) error {
		return l.ReplaceCensus(ctx, map[string]int{"neko": 5}, []c.FileID{q.file})
	}},
	{"PutConditionScores", func(_ *testing.T, l Store, q quiet) error {
		return l.PutConditionScores(ctx, q.tag, siglip, map[c.FileID]float32{q.file: 0.5})
	}},
	{"MarkMergeDueFor", func(_ *testing.T, l Store, q quiet) error {
		return l.MarkMergeDueFor(ctx, []c.TagID{q.tag}, []string{"neko"})
	}},
}

var quietFaceWrites = []quietWrite{
	{"SetTagByFace", func(_ *testing.T, l Store, q quiet) error { return l.SetTagByFace(ctx, 0, q.person, true) }},
	{"SetTagFace", func(_ *testing.T, l Store, q quiet) error {
		return l.SetTagFace(ctx, 0, c.TagFace{File: q.file, Tag: q.person, Box: faceLeft, Answer: c.FaceYes})
	}},
	{"ClearTagFace", func(_ *testing.T, l Store, q quiet) error {
		return l.ClearTagFace(ctx, 0, q.file, q.person, faceLeft)
	}},
	{"SetFacesHidden", func(_ *testing.T, l Store, q quiet) error {
		return l.SetFacesHidden(ctx, 0, []c.FaceSpot{spot(q.file, faceRight)})
	}},
	{"ClearFacesHidden", func(_ *testing.T, l Store, q quiet) error {
		return l.ClearFacesHidden(ctx, 0, []c.FaceSpot{spot(q.file, faceRight)})
	}},
	{"SetFacesApart", func(_ *testing.T, l Store, q quiet) error {
		return l.SetFacesApart(ctx, 0, []c.FaceApart{{A: spot(q.file, faceLeft), B: spot(q.file, faceRight)}})
	}},
	{"SetFaceMark", func(_ *testing.T, l Store, q quiet) error { return l.SetFaceMark(ctx, 0, notFace(q.file, faceLeft)) }},
	{"ClearFaceMark", func(_ *testing.T, l Store, q quiet) error {
		return l.ClearFaceMark(ctx, 0, q.file, c.FaceNotFace, faceLeft)
	}},
}

// notRun are the writes of 0 areas that are not called, by what they
// write: tables no count reads, or what is held in memory only.
var notRun = map[string][]string{
	"the queue's jobs": {
		"Ensure", "Take", "Complete", "Fail", "Retry", "Postpone", "Release", "RequeueAfterCrash", "ResetRunning",
		"RetryFailed", "SetAsideFailed", "RetrySetAside", "RetryFailedByExtension", "CancelJobs", "CancelJobsBelow",
	},
	"the models and their roles": {
		"AcceptLicence", "DeleteModel", "PutModel", "SetActive", "SetDownload", "SetModelState", "QueueModel",
		"SetPending", "PromotePending",
	},
	"the settings":                   {"PutSetting"},
	"the collections":                {"AddToCollection", "CreateCollection", "DeleteCollection", "MoveCollection", "RemoveFromCollection", "RenameCollection", "ReorderCollection"},
	"the pins":                       {"AddPin", "MovePin", "RemovePin", "UpdatePin"},
	"the saved views":                {"DeleteView", "MoveView", "SaveView", "UpdateView"},
	"the steps of undo":              {"NewStep", "DropSteps", "SetStepState", "AddPaths"},
	"the sent log":                   {"RecordSent", "RecordSents", "PruneSent"},
	"the search index":               {"ResetSearch", "SaveSearch"},
	"the classifier's due tags":      {"ClearClassifierDue", "MarkClassifierDue"},
	"an import's results and copies": {"PutImportResult", "PutImportTaggings", "DropImportTaggings"},
	"the metadata files written":     {"RecordWritten", "KeepHeld", "ForgetWritten", "RepathWritten"},
	"the extensions and their results": {
		"InsertExtension", "SetExtensionAgreed", "SetExtensionVersion", "SetExtensionOn", "SetExtensionGrant",
		"SetExtensionScope", "SetExtensionSeen", "SetExtensionServed", "SetExtensionSource", "SetExtensionLevel",
		"RemoveExtension", "DropExtensionResults",
	},
	"the folders the sequence finders looked at, and the owner's labelled pairs": {"LookedAtSequences", "RecordSequenceLabels"},
}

// notRunNames are the names in notRun.
func notRunNames() map[string]bool {
	out := map[string]bool{}
	for _, names := range notRun {
		for _, n := range names {
			out[n] = true
		}
	}
	return out
}

// calledWrites are the writes the tests of the marks call.
func calledWrites() map[string]bool {
	out := map[string]bool{}
	for _, w := range markedWrites {
		out[w.name] = true
	}
	for _, g := range quietGroups {
		for _, w := range g.writes {
			out[w.name] = true
		}
	}
	return out
}

// checkEveryQuietWriteIsRunOrSaidWhy fails for a write of 0 areas that is
// neither called nor in notRun, or both, and for a name in notRun that is
// not such a write.
func checkEveryQuietWriteIsRunOrSaidWhy(t *testing.T) {
	t.Helper()
	called, skipped := calledWrites(), notRunNames()
	for _, name := range slices.Sorted(maps.Keys(writeAreas)) {
		if writeAreas[name] != 0 {
			continue
		}
		if called[name] == skipped[name] {
			t.Errorf("%s marks nothing: it is called in unmarkedWrites or quietGroups, or listed in notRun with what it writes; not both", name)
		}
	}
	for name := range skipped {
		if areas, ok := writeAreas[name]; !ok || areas != 0 {
			t.Errorf("%s is in notRun but is not a write of 0 areas", name)
		}
	}
}

// runQuietGroups calls every group's writes after the make; after each
// write, check is told what it was.
func runQuietGroups(t *testing.T, l Store, s *marksSeed, made func(), check func(name string)) {
	t.Helper()
	for _, g := range quietGroups {
		q := makeQuiet(t, l, s)
		made()
		for _, w := range g.writes {
			if err := w.call(t, l, q); err != nil {
				t.Fatalf("%s (%s): %v", w.name, g.name, err)
			}
			check(w.name)
		}
	}
}
