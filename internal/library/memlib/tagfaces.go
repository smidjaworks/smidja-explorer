package memlib

import (
	"cmp"
	"context"
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// A person recognised by face (ADR 0065 §6): the tag's switch, and the
// owner's answers for a face (board 147).

// faceKey is one answered face: the file, the tag and the box as stored.
type faceKey struct {
	file c.FileID
	tag  c.TagID
	box  c.FaceBox
}

func (l *Library) SetTagByFace(_ context.Context, step c.StepID, tag c.TagID, on bool) error {
	return l.inStep(step, func() error { return l.setTagByFace(tag, on) })
}

func (l *Library) SetTagFace(_ context.Context, step c.StepID, f c.TagFace) error {
	return l.inStep(step, func() error { return l.setTagFace(f) })
}

func (l *Library) ClearTagFace(_ context.Context, step c.StepID, file c.FileID, tag c.TagID, box c.FaceBox) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.dropSameFaces(faceKey{file, tag, box})
		return nil
	})
}

// setTagByFace switches Recognise by face on or off for a tag.
func (l *Library) setTagByFace(tag c.TagID, on bool) error {
	l.mu.Lock()
	t, ok := l.tags[tag]
	l.mu.Unlock()
	if !ok {
		return c.ErrNoRow
	}
	if on && t.Type != c.TagPerson {
		return c.ErrTagNotPerson
	}
	return editValue(l, l.tags, tag, func(t *c.Tag) { t.ByFace = on })
}

// TagsByFace lists the tags with Recognise by face on, by ID.
func (l *Library) TagsByFace(_ context.Context) ([]c.TagID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.TagID{}
	for id, t := range l.tags {
		if t.ByFace {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out, nil
}

func (l *Library) TagsSaidByFace(_ context.Context) ([]c.TagID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.TagID{}
	for k, a := range l.tagFaces {
		if a == c.FaceYes {
			out = append(out, k.tag)
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// setTagFace stores the owner's answer for a face, in place of the
// answers for the same face.
func (l *Library) setTagFace(f c.TagFace) error {
	if !f.Box.Valid() || !f.Answer.Valid() {
		return c.ErrBadTagFace
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[f.Tag]; !ok || l.files[f.File] == nil {
		return c.ErrNoRow
	}
	k := faceKey{f.File, f.Tag, f.Box.Rounded()}
	l.dropSameFaces(k)
	l.tagFaces[k] = f.Answer
	return nil
}

// dropSameFaces deletes the answers of the key's file and tag for the
// face of its box. The lock is held.
func (l *Library) dropSameFaces(k faceKey) {
	maps.DeleteFunc(l.tagFaces, func(o faceKey, _ c.FaceAnswer) bool {
		return o.file == k.file && o.tag == k.tag && o.box.SameFace(k.box)
	})
}

// TagFaces lists the answers of a tag, by file and then by box.
func (l *Library) TagFaces(_ context.Context, tag c.TagID) ([]c.TagFace, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.facesWhere(func(k faceKey) bool { return k.tag == tag }), nil
}

// FileTagFaces lists the answers of a file, by tag and then by box.
func (l *Library) FileTagFaces(_ context.Context, file c.FileID) ([]c.TagFace, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.facesWhere(func(k faceKey) bool { return k.file == file }), nil
}

// TagFacesOf lists the answers of the files given, by file.
func (l *Library) TagFacesOf(_ context.Context, files []c.FileID) (map[c.FileID][]c.TagFace, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	want := map[c.FileID]bool{}
	for _, f := range files {
		want[f] = true
	}
	out := map[c.FileID][]c.TagFace{}
	for _, f := range l.facesWhere(func(k faceKey) bool { return want[k.file] }) {
		out[f.File] = append(out[f.File], f)
	}
	return out, nil
}

// facesWhere are the answers the test holds for, by file, tag and box
// (y, then x). The lock is held.
func (l *Library) facesWhere(keep func(faceKey) bool) []c.TagFace {
	out := []c.TagFace{}
	for k, a := range l.tagFaces {
		if keep(k) {
			out = append(out, c.TagFace{File: k.file, Tag: k.tag, Box: k.box, Answer: a})
		}
	}
	slices.SortFunc(out, func(a, b c.TagFace) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Tag, b.Tag),
			cmp.Compare(a.Box.Y, b.Box.Y), cmp.Compare(a.Box.X, b.Box.X))
	})
	return out
}

// moveTagFaces gives the answers one key names to the key to makes of
// it; one for a face that key has an answer for already is dropped. A
// merge of tags and a fold of files share it. The lock is held.
func (l *Library) moveTagFaces(moves func(faceKey) bool, to func(faceKey) faceKey) {
	for k, a := range maps.Clone(l.tagFaces) {
		if !moves(k) {
			continue
		}
		delete(l.tagFaces, k)
		into := to(k)
		taken := false
		for o := range l.tagFaces {
			taken = taken || (o.file == into.file && o.tag == into.tag && o.box.SameFace(into.box))
		}
		if !taken {
			l.tagFaces[into] = a
		}
	}
}

// mergeTagFaces gives into the answers for faces of from, and from's
// switch when into is a person too. The lock is held.
func (l *Library) mergeTagFaces(src, dst c.Tag) {
	l.moveTagFaces(func(k faceKey) bool { return k.tag == src.ID }, func(k faceKey) faceKey {
		k.tag = dst.ID
		return k
	})
	if now := l.tags[dst.ID]; src.ByFace && !now.ByFace && now.Type == c.TagPerson {
		now.ByFace = true
		l.tags[dst.ID] = now
	}
}

// foldTagFaces gives the file into the answers for faces of from. The
// lock is held.
func (l *Library) foldTagFaces(from, into c.FileID) {
	l.moveTagFaces(func(k faceKey) bool { return k.file == from }, func(k faceKey) faceKey {
		k.file = into
		return k
	})
}
