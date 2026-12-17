package memlib

import (
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// The tables the undo log tracks, the same as sqlitelib's: each is read
// whole as a map from key to row, and a row is written back or removed by
// its key. Every method here runs with mu held.

// undoTable is one tracked table, whatever its key and row are.
type undoTable interface {
	name() string
	snap(l *Library) map[any]any
	// put writes the row under key; nil removes it.
	put(l *Library, key, row any)
	files(key any) []c.FileID
	// soft says a row is the merge's own; nil is no row.
	soft(row any) bool
}

// table is an undoTable with keys K and rows V.
type table[K comparable, V any] struct {
	tbl    string
	rows   func(l *Library) map[K]V
	set    func(l *Library, k K, v *V) // nil removes
	fileOf func(k K) []c.FileID        // nil: the rows are of no file
	softOf func(v *V) bool             // nil: no row is the merge's own
}

func (t table[K, V]) name() string { return t.tbl }

func (t table[K, V]) snap(l *Library) map[any]any {
	rows := t.rows(l)
	out := make(map[any]any, len(rows))
	for k, v := range rows {
		out[k] = v
	}
	return out
}

func (t table[K, V]) put(l *Library, key, row any) {
	k, ok := key.(K)
	if !ok {
		return
	}
	if v, ok := row.(V); ok {
		t.set(l, k, &v)
		return
	}
	t.set(l, k, nil)
}

func (t table[K, V]) files(key any) []c.FileID {
	k, ok := key.(K)
	if !ok || t.fileOf == nil {
		return nil
	}
	return t.fileOf(k)
}

func (t table[K, V]) soft(row any) bool {
	if t.softOf == nil {
		return false
	}
	if v, ok := row.(V); ok {
		return t.softOf(&v)
	}
	return t.softOf(nil)
}

// setIn is the set of a table kept as one map of the library.
func setIn[K comparable, V any](m func(l *Library) map[K]V) func(l *Library, k K, v *V) {
	return func(l *Library, k K, v *V) {
		if v == nil {
			delete(m(l), k)
			return
		}
		m(l)[k] = *v
	}
}

// fileTag is the key of a tag on a file.
type fileTag struct {
	file c.FileID
	tag  c.TagID
}

var undoTables = []undoTable{
	table[fileTag, c.TagAssignment]{
		tbl: "file_tags", rows: assignedRows, set: setAssigned,
		fileOf: func(k fileTag) []c.FileID { return []c.FileID{k.file} },
		softOf: func(v *c.TagAssignment) bool { return v == nil || v.State == c.TagSuggested },
	},
	table[c.TagID, c.Tag]{tbl: "tags", rows: func(l *Library) map[c.TagID]c.Tag { return maps.Clone(l.tags) }, set: setIn(func(l *Library) map[c.TagID]c.Tag { return l.tags })},
	table[faceKey, c.FaceAnswer]{
		tbl: "tag_faces", rows: func(l *Library) map[faceKey]c.FaceAnswer { return maps.Clone(l.tagFaces) },
		set:    setIn(func(l *Library) map[faceKey]c.FaceAnswer { return l.tagFaces }),
		fileOf: func(k faceKey) []c.FileID { return []c.FileID{k.file} },
	},
	table[c.FaceApart, bool]{
		tbl: "face_apart", rows: func(l *Library) map[c.FaceApart]bool { return maps.Clone(l.facesApart) },
		set:    setIn(func(l *Library) map[c.FaceApart]bool { return l.facesApart }),
		fileOf: func(k c.FaceApart) []c.FileID { return []c.FileID{k.A.File, k.B.File} },
	},
	table[c.FaceSpot, bool]{
		tbl: "face_hidden", rows: func(l *Library) map[c.FaceSpot]bool { return maps.Clone(l.facesHid) },
		set:    setIn(func(l *Library) map[c.FaceSpot]bool { return l.facesHid }),
		fileOf: func(k c.FaceSpot) []c.FileID { return []c.FileID{k.File} },
	},
	table[markKey, markVal]{
		tbl: "face_marks", rows: func(l *Library) map[markKey]markVal { return maps.Clone(l.faceMarks) },
		set:    setIn(func(l *Library) map[markKey]markVal { return l.faceMarks }),
		fileOf: func(k markKey) []c.FileID { return []c.FileID{k.file} },
	},
	table[string, c.Alias]{tbl: "aliases", rows: func(l *Library) map[string]c.Alias { return maps.Clone(l.aliases) }, set: setIn(func(l *Library) map[string]c.Alias { return l.aliases })},
	table[c.TagID, []c.TagLink]{tbl: "tag_links", rows: func(l *Library) map[c.TagID][]c.TagLink { return maps.Clone(l.tagLinks) }, set: setIn(func(l *Library) map[c.TagID][]c.TagLink { return l.tagLinks })},
	table[c.TagID, c.TagPicture]{tbl: "tag_pictures", rows: func(l *Library) map[c.TagID]c.TagPicture { return maps.Clone(l.tagPics) }, set: setIn(func(l *Library) map[c.TagID]c.TagPicture { return l.tagPics })},
	table[seriesKey, bool]{tbl: "character_series", rows: func(l *Library) map[seriesKey]bool { return maps.Clone(l.charSeries) }, set: setIn(func(l *Library) map[seriesKey]bool { return l.charSeries })},
	table[string, c.IgnoredName]{tbl: "ignored_names", rows: func(l *Library) map[string]c.IgnoredName { return maps.Clone(l.ignoredNames()) }, set: setIn(func(l *Library) map[string]c.IgnoredName { return l.ignoredNames() })},
	table[c.DuplicatePair, c.DuplicateAnswer]{
		tbl: "duplicate_answers", rows: func(l *Library) map[c.DuplicatePair]c.DuplicateAnswer { return maps.Clone(l.answers) },
		set:    setIn(func(l *Library) map[c.DuplicatePair]c.DuplicateAnswer { return l.answers }),
		fileOf: func(k c.DuplicatePair) []c.FileID { return []c.FileID{k.A, k.B} },
	},
	table[c.TagPair, bool]{tbl: "tag_not_duplicates", rows: func(l *Library) map[c.TagPair]bool { return maps.Clone(l.notDupes) }, set: setIn(func(l *Library) map[c.TagPair]bool { return l.notDupes })},
	table[c.CollectionID, memCollection]{tbl: "collections", rows: func(l *Library) map[c.CollectionID]memCollection { return maps.Clone(l.collections) }, set: setIn(func(l *Library) map[c.CollectionID]memCollection { return l.collections })},
	table[member, memberRow]{
		tbl: "collection_files", rows: func(l *Library) map[member]memberRow { return maps.Clone(l.inColl) },
		set:    setIn(func(l *Library) map[member]memberRow { return l.inColl }),
		fileOf: func(k member) []c.FileID { return []c.FileID{k.file} },
	},
	table[c.ViewID, memView]{tbl: "saved_views", rows: func(l *Library) map[c.ViewID]memView { return maps.Clone(l.views) }, set: setIn(func(l *Library) map[c.ViewID]memView { return l.views })},
	table[c.FileID, string]{tbl: "files", rows: noteRows, set: setNote, fileOf: func(k c.FileID) []c.FileID { return []c.FileID{k} }},
	table[c.DirID, bool]{tbl: "dirs", rows: dirMarks, set: setDirMark},
	table[c.BatchID, string]{tbl: "batches", rows: labelRows, set: setLabel},
	table[roleKey, c.RoleMode]{
		tbl: "role_rules", rows: func(l *Library) map[roleKey]c.RoleMode { return maps.Clone(l.roleRules) },
		set: setIn(func(l *Library) map[roleKey]c.RoleMode { return l.roleRules }),
	},
	table[c.LookalikePair, bool]{
		tbl: "lookalike_dismissed", rows: func(l *Library) map[c.LookalikePair]bool { return maps.Clone(l.lookalikes) },
		set:    setIn(func(l *Library) map[c.LookalikePair]bool { return l.lookalikes }),
		fileOf: func(k c.LookalikePair) []c.FileID { return []c.FileID{k.File, k.Anchor} },
	},
	table[c.SequenceID, memSequence]{
		tbl: "sequences", rows: func(l *Library) map[c.SequenceID]memSequence { return maps.Clone(l.sequences) },
		set: setIn(func(l *Library) map[c.SequenceID]memSequence { return l.sequences }),
	},
	table[c.FileID, memSeqStep]{
		tbl: "sequence_steps", rows: func(l *Library) map[c.FileID]memSeqStep { return maps.Clone(l.seqSteps) },
		set:    setIn(func(l *Library) map[c.FileID]memSeqStep { return l.seqSteps }),
		fileOf: func(k c.FileID) []c.FileID { return []c.FileID{k} },
	},
	table[c.DuplicatePair, bool]{
		tbl: "sequence_not", rows: func(l *Library) map[c.DuplicatePair]bool { return maps.Clone(l.seqNot) },
		set:    setIn(func(l *Library) map[c.DuplicatePair]bool { return l.seqNot }),
		fileOf: func(k c.DuplicatePair) []c.FileID { return []c.FileID{k.A, k.B} },
	},
	table[groupKey, memPart]{
		tbl: "file_group_parts", rows: partRows, set: setPart,
		fileOf: func(k groupKey) []c.FileID { return []c.FileID{k.Lead, k.File} },
	},
	table[groupKey, bool]{
		tbl: "file_ungrouped", rows: func(l *Library) map[groupKey]bool { return maps.Clone(l.apart) },
		set:    setIn(func(l *Library) map[groupKey]bool { return l.apart }),
		fileOf: func(k groupKey) []c.FileID { return []c.FileID{k.Lead, k.File} },
	},
	table[labelKey, c.SequenceLabel]{
		tbl: "sequence_labels", rows: func(l *Library) map[labelKey]c.SequenceLabel { return maps.Clone(l.seqLabels) },
		set:    setIn(func(l *Library) map[labelKey]c.SequenceLabel { return l.seqLabels }),
		fileOf: func(k labelKey) []c.FileID { return []c.FileID{k.a, k.b} },
	},
	table[c.FileID, c.OwnCaption]{
		tbl: "evidence", rows: ownRows, set: setOwn,
		fileOf: func(k c.FileID) []c.FileID { return []c.FileID{k} },
	},
	table[c.FileID, c.BatchID]{
		tbl: "batch_files", rows: func(l *Library) map[c.FileID]c.BatchID { return maps.Clone(l.inBatch) },
		set:    setIn(func(l *Library) map[c.FileID]c.BatchID { return l.inBatch }),
		fileOf: func(k c.FileID) []c.FileID { return []c.FileID{k} },
	},
}

// assignedRows are the tags on files, one row each, their producers copied.
func assignedRows(l *Library) map[fileTag]c.TagAssignment {
	out := map[fileTag]c.TagAssignment{}
	for f, on := range l.assigned {
		for t, a := range on {
			a.Producers = slices.Clone(a.Producers)
			out[fileTag{f, t}] = a
		}
	}
	return out
}

func setAssigned(l *Library, k fileTag, v *c.TagAssignment) {
	if v == nil {
		delete(l.assigned[k.file], k.tag)
		return
	}
	if l.assigned[k.file] == nil {
		l.assigned[k.file] = map[c.TagID]c.TagAssignment{}
	}
	l.assigned[k.file][k.tag] = *v
}

// ownRows are the owner's own descriptions, the only rows of evidence a
// step logs.
func ownRows(l *Library) map[c.FileID]c.OwnCaption {
	out := map[c.FileID]c.OwnCaption{}
	for _, e := range l.evidence {
		if own := c.OwnCaptionOf(e); own.Text != "" {
			out[e.File] = own
		}
	}
	return out
}

func setOwn(l *Library, k c.FileID, v *c.OwnCaption) {
	if v != nil {
		l.putEvidence([]c.Evidence{c.OwnCaptionEvidence(k, *v)})
		return
	}
	l.evidence = slices.DeleteFunc(l.evidence, func(e c.Evidence) bool { return e.File == k && c.OwnCaptionOf(e).Text != "" })
}

func noteRows(l *Library) map[c.FileID]string {
	out := make(map[c.FileID]string, len(l.files))
	for id, f := range l.files {
		out[id] = f.Note
	}
	return out
}

// setNote writes a note back; a file's row is never added or removed here.
func setNote(l *Library, k c.FileID, v *string) {
	if f := l.files[k]; f != nil && v != nil {
		f.Note = *v
	}
}

// dirMarks are the folders' marks NSFW (ADR 0079).
func dirMarks(l *Library) map[c.DirID]bool {
	out := make(map[c.DirID]bool, len(l.dirs))
	for id, d := range l.dirs {
		out[id] = d.Nsfw
	}
	return out
}

// setDirMark writes a mark back; a folder's row is never added or removed
// here.
func setDirMark(l *Library, k c.DirID, v *bool) {
	if d := l.dirs[k]; d != nil && v != nil {
		d.Nsfw = *v
	}
}

func labelRows(l *Library) map[c.BatchID]string {
	out := make(map[c.BatchID]string, len(l.batches))
	for id, b := range l.batches {
		out[id] = b.Label
	}
	return out
}

func setLabel(l *Library, k c.BatchID, v *string) {
	if b, ok := l.batches[k]; ok && v != nil {
		b.Label = *v
		l.batches[k] = b
	}
}

// ignoredNames is the map of ignored names, made on first use.
func (l *Library) ignoredNames() map[string]c.IgnoredName {
	if l.ignored == nil {
		l.ignored = map[string]c.IgnoredName{}
	}
	return l.ignored
}
