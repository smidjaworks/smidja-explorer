package memlib

import (
	"context"
	"slices"
	"sort"
	"time"

	"reflib/internal/conv"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// Tags lists the tags of one type sorted by name; an empty type lists all.
func (l *Library) Tags(_ context.Context, t c.TagType) ([]c.Tag, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.Tag{}
	for _, tag := range l.tags {
		if t == "" || tag.Type == t {
			tag.Series = l.seriesOf(tag.ID)
			out = append(out, tag)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (l *Library) TagsByID(_ context.Context, ids []c.TagID) (map[c.TagID]c.Tag, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[c.TagID]c.Tag{}
	for _, id := range ids {
		if t, ok := l.tags[id]; ok {
			t.Series = nil
			out[id] = t
		}
	}
	return out, nil
}

func (l *Library) TagNamed(_ context.Context, t c.TagType, name string) (c.TagID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if id, ok := l.named(t, name); ok {
		return id, nil
	}
	return 0, c.ErrNoRow
}

// PutTag creates a tag, or updates the one with the given ID. Creating a tag
// whose type and name already exist returns the existing ID.
func (l *Library) putTag(t c.Tag) (c.TagID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if t.ID != 0 {
		old, ok := l.tags[t.ID]
		if !ok {
			return 0, c.ErrNoRow
		}
		if old.Builtin != "" {
			return 0, c.ErrBuiltinTag
		}
		t.Builtin = ""
		if other, found := l.named(t.Type, t.Name); found && other != t.ID {
			return 0, c.ErrTagTaken
		}
		t.Description = old.Description // changed only by SetTagDescription
		t.Media = old.Media             // changed only by SetTagMedia
		t.ByFace = old.ByFace && t.Type == c.TagPerson
		t.Series = nil // changed only by SetSeries
		l.tags[t.ID] = t
		l.dropUnfitSeries(t)
		return t.ID, nil
	}
	if id, found := l.named(t.Type, t.Name); found {
		return id, nil
	}
	l.nextTag++
	t.ID, t.Series, t.ByFace = l.nextTag, nil, false
	t.Media, t.Builtin = t.Media.Or(), ""
	l.tags[t.ID] = t
	return t.ID, nil
}

// named finds the tag of a type with a name, in any case; the name of a tag
// that comes with the app is that tag whatever the type. The lock is held.
func (l *Library) named(t c.TagType, name string) (c.TagID, bool) {
	if id, ok := l.builtinNamed(tagkey.Fold(name)); ok {
		return id, true
	}
	for id, old := range l.tags {
		if old.Type == t && tagkey.Fold(old.Name) == tagkey.Fold(name) {
			return id, true
		}
	}
	return 0, false
}

// putAlias stores an alias; one another tag has is refused, not moved.
func (l *Library) putAlias(a c.Alias) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[a.Tag]; !ok {
		return c.ErrNoRow
	}
	if id, ok := l.builtinNamed(a.Text); ok {
		if id != a.Tag {
			return &c.AliasTakenError{Tag: id}
		}
		return nil // its own name
	}
	if old, ok := l.aliases[a.Text]; ok {
		if old.Tag != a.Tag {
			return &c.AliasTakenError{Tag: old.Tag}
		}
		return nil
	}
	a.CheckedAt = time.Time{}
	l.aliases[a.Text] = a
	return nil
}

// Resolve looks a raw tag up by tag name and by alias, which makes the
// library usable as a contracts.AliasResolver in tests.
func (l *Library) Resolve(raw c.RawTag) (c.Tag, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	text := tagkey.Alias(raw.Text)
	if a, ok := l.aliases[text]; ok {
		return l.tags[a.Tag], true
	}
	for _, t := range l.tags {
		if tagkey.Alias(t.Name) == text {
			return t, true
		}
	}
	return c.Tag{}, false
}

// Assignments returns a file's tags in every state, ordered by tag ID.
func (l *Library) Assignments(_ context.Context, file c.FileID) ([]c.TagAssignment, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.TagAssignment, 0, len(l.assigned[file]))
	for _, a := range l.assigned[file] {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Tag < out[j].Tag })
	return out, nil
}

func (l *Library) setState(files []c.FileID, tag c.TagID, s c.TagState) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[tag]; !ok {
		return c.ErrNoRow
	}
	now := l.Clock()
	for _, f := range files {
		if l.files[f] == nil {
			continue
		}
		on := l.assigned[f]
		if on == nil {
			on = map[c.TagID]c.TagAssignment{}
			l.assigned[f] = on
		}
		a, existed := on[tag]
		a.File, a.Tag, a.State, a.UpdatedAt = f, tag, s, now
		if existed {
			a.Producers = c.Answered(a.Producers, s)
		} else {
			a.Confidence, a.Producers = 1, []string{c.ProducerManual}
		}
		on[tag] = a
		if s == c.TagConfirmed {
			l.dropRuledMedia(f, tag)
		}
	}
	return nil
}

// ReviewItems returns open items of one kind, oldest first; an empty kind
// returns every kind.
func (l *Library) ReviewItems(_ context.Context, kind c.ReviewKind, limit int) ([]c.ReviewItem, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.ReviewItem{}
	for _, item := range l.reviews {
		if kind == "" || item.Kind == kind {
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	out = conv.First(out, limit)
	return out, nil
}

func (l *Library) ResolveReview(_ context.Context, id c.ReviewID) (err error) {
	defer l.changes.Told(c.AreaReview, &err)
	return remove(l, l.reviews, id)
}

func (l *Library) PutRecheck(_ context.Context, items []c.ReviewItem) (err error) {
	defer l.changes.Told(c.AreaReview, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, item := range items {
		if l.files[item.File] == nil {
			continue
		}
		for id, had := range l.reviews {
			if had.File == item.File && had.Kind == c.ReviewRecheck && had.Key == item.Key {
				delete(l.reviews, id)
			}
		}
		l.nextRev++
		item.ID, item.Kind = l.nextRev, c.ReviewRecheck
		l.reviews[item.ID] = item
	}
	return nil
}

func (l *Library) ResolveRecheck(_ context.Context, files []c.FileID, tag c.TagID) (err error) {
	defer l.changes.Told(c.AreaReview, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	key := c.ReviewKey([]c.TagID{tag})
	for id, item := range l.reviews {
		if item.Kind == c.ReviewRecheck && item.Key == key && slices.Contains(files, item.File) {
			delete(l.reviews, id)
		}
	}
	return nil
}

// TakeOff is the owner taking a tag off files by hand (ADR 0034).
func (l *Library) takeOff(files []c.FileID, tag c.TagID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[tag]; !ok {
		return c.ErrNoRow
	}
	now := l.Clock()
	for _, f := range files {
		a, ok := l.assigned[f][tag]
		switch {
		case !ok:
		case c.OnlyTheOwner(a.Producers):
			delete(l.assigned[f], tag)
		default:
			a.State, a.UpdatedAt = c.TagRejected, now
			l.assigned[f][tag] = a
		}
	}
	return nil
}

// countConfirmed counts the confirmed tags of the files. The lock is held.
func (l *Library) countConfirmed(files []c.FileID) map[c.TagID]int {
	out := map[c.TagID]int{}
	seen := map[c.FileID]bool{}
	for _, f := range files {
		if seen[f] {
			continue
		}
		seen[f] = true
		for id, a := range l.assigned[f] {
			if a.State == c.TagConfirmed {
				out[id]++
			}
		}
	}
	return out
}

// CountTags says, for each tag, how many of the files carry it confirmed.
func (l *Library) CountTags(_ context.Context, files []c.FileID) (map[c.TagID]int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.countConfirmed(files), nil
}

// CountTagsIn counts the confirmed tags over the files a query matches.
func (l *Library) CountTagsIn(ctx context.Context, q c.Query) (map[c.TagID]int, error) {
	ids, err := l.matchingIDs(ctx, q)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.countConfirmed(ids), nil
}

// CountTagUsesIn counts, per tag, the files a query matches that have it
// confirmed, and those that have it only suggested or Not sure.
func (l *Library) CountTagUsesIn(ctx context.Context, q c.Query) (map[c.TagID]c.TagUse, error) {
	ids, err := l.matchingIDs(ctx, q)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	in := make(map[c.FileID]bool, len(ids))
	out := map[c.TagID]c.TagUse{}
	for _, f := range ids {
		in[f] = true
		for id, a := range l.assigned[f] {
			use := out[id]
			switch a.State {
			case c.TagConfirmed:
				use.Confirmed++
			case c.TagSuggested:
				use.Suggested++
			default:
				continue
			}
			out[id] = use
		}
	}
	l.countUnsure(in, out)
	return out, nil
}

// countUnsure adds the Not sure items of the files to the suggested
// counts, but for a tag the file has a row of. The lock is held.
func (l *Library) countUnsure(in map[c.FileID]bool, out map[c.TagID]c.TagUse) {
	for _, r := range l.reviews {
		tag, ok := unsureTag(r)
		if !ok || !in[r.File] {
			continue
		}
		if _, has := l.assigned[r.File][tag]; has {
			continue
		}
		use := out[tag]
		use.Suggested++
		out[tag] = use
	}
}

// unsureTag is the tag of a Not sure item.
func unsureTag(r c.ReviewItem) (c.TagID, bool) {
	tags := c.ReviewKeyTags(r.Key)
	if r.Kind != c.ReviewUnsure || len(tags) != 1 {
		return 0, false
	}
	return tags[0], true
}

// CountAnswered counts, per tag type, the files not deleted with a tag of
// it confirmed or rejected.
func (l *Library) CountAnswered(_ context.Context) (map[c.TagType]int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[c.TagType]int{}
	for f, tags := range l.assigned {
		if file := l.files[f]; file == nil || !file.DeletedAt.IsZero() {
			continue
		}
		seen := map[c.TagType]bool{}
		for id, a := range tags {
			typ := l.tags[id].Type
			if (a.State == c.TagConfirmed || a.State == c.TagRejected) && !seen[typ] {
				seen[typ] = true
				out[typ]++
			}
		}
	}
	return out, nil
}

// FilesAnswered lists, by ID, the files not deleted with a tag of type t
// confirmed or rejected.
func (l *Library) FilesAnswered(_ context.Context, t c.TagType) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.FileID{}
	for f, tags := range l.assigned {
		if file := l.files[f]; file == nil || !file.DeletedAt.IsZero() {
			continue
		}
		for id, a := range tags {
			if l.tags[id].Type == t && (a.State == c.TagConfirmed || a.State == c.TagRejected) {
				out = append(out, f)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

// AnsweredBy lists the tags confirmed or rejected on files not deleted
// whose producers include the producer, by file and then tag.
func (l *Library) AnsweredBy(_ context.Context, producer string) ([]c.TagAssignment, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.TagAssignment{}
	for f, tags := range l.assigned {
		if file := l.files[f]; file == nil || !file.DeletedAt.IsZero() {
			continue
		}
		for _, a := range tags {
			if (a.State == c.TagConfirmed || a.State == c.TagRejected) && !c.RuleMade(a) && slices.Contains(a.Producers, producer) {
				a.Producers = slices.Clone(a.Producers)
				out = append(out, a)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Tag < out[j].Tag
	})
	return out, nil
}

// Aliases lists every alias, by text.
func (l *Library) Aliases(_ context.Context) ([]c.Alias, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.Alias, 0, len(l.aliases))
	for _, a := range l.aliases {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Text < out[j].Text })
	return out, nil
}

// SetTagDescription stores what an image with the tag shows.
func (l *Library) setTagDescription(tag c.TagID, text string) error {
	return editValue(l, l.tags, tag, func(t *c.Tag) { t.Description = text })
}

// SetTagMedia stores which files the tag is for.
func (l *Library) setTagMedia(tag c.TagID, media c.TagMedia) error {
	if !media.Valid() {
		return c.ErrBadTagMedia
	}
	return editValue(l, l.tags, tag, func(t *c.Tag) { t.Media = media })
}

// TagsOf lists the confirmed tags of each file, by tag ID.
func (l *Library) TagsOf(_ context.Context, files []c.FileID) (map[c.FileID][]c.TagID, error) {
	return l.tagsIn(files, c.TagConfirmed), nil
}

// SuggestedTagsOf lists the suggested tags of each file, by tag ID.
func (l *Library) SuggestedTagsOf(_ context.Context, files []c.FileID) (map[c.FileID][]c.TagID, error) {
	return l.tagsIn(files, c.TagSuggested), nil
}

// tagsIn lists the tags of each file in one state, by tag ID.
func (l *Library) tagsIn(files []c.FileID, state c.TagState) map[c.FileID][]c.TagID {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[c.FileID][]c.TagID{}
	for _, f := range files {
		if _, done := out[f]; done {
			continue
		}
		var on []c.TagID
		for id, a := range l.assigned[f] {
			if a.State == state {
				on = append(on, id)
			}
		}
		if len(on) > 0 {
			sort.Slice(on, func(i, j int) bool { return on[i] < on[j] })
			out[f] = on
		}
	}
	return out
}
