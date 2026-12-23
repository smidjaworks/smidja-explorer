package extensions

import (
	"context"
	"errors"
	"slices"

	"reflib/internal/conv"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// What the events leave out for every extension (ADR 0072): a file the
// never-send rules hold back, and the tags they name. Each change is
// judged after its write, as the file is then; a file removed is
// judged before it (its row tells nothing after), and a move also as the
// file was before. It is judged again when its batch is sent (stillTold),
// which names nothing once one of its changes may not be told. A tag gone
// is still named by the rule that holds it. When the rules cannot be read
// nothing is named: the events are told as resets.

// tell tells the extensions the changes, less what is held back.
func (w *Watched) tell(ctx context.Context, changes ...Change) {
	x := w.x.Load()
	if x == nil || len(changes) == 0 {
		return
	}
	var files []c.FileID
	named := false
	for _, ch := range changes {
		named = named || !ch.Reset
		if !ch.Reset && ch.Ref != 0 && ch.Event != extensions.EventFilesRemoved {
			files = append(files, ch.Ref)
		}
	}
	if named {
		held, tags, err := x.heldBack(ctx, files)
		if err != nil {
			changes = resetsOf(changes)
		} else {
			changes = lessHeld(changes, held, tags)
		}
	}
	x.Tell(ctx, changes)
}

// stillTold says whether every change b names may still be told to the
// extension id: in its folders as they are now, its file held back by
// nothing, a file removed apart (its row tells nothing), and no tag of it
// one never named. False when it cannot be read; a reset names nothing.
func (x *Extensions) stillTold(ctx context.Context, id string, b *batch) bool {
	if b.reset {
		return true
	}
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return false
	}
	var files []c.FileID
	if b.event != extensions.EventFilesRemoved && b.event != extensions.EventVocabularyChanged {
		files = conv.Distinct(conv.Map(b.seen, func(ch Change) c.FileID { return ch.Ref }))
	}
	held, tags, err := x.heldBack(ctx, files)
	if err != nil {
		return false
	}
	if len(files) == 0 {
		held = nil
	}
	see := sightOf(ScopeOf(e.Scope), x.libraryRoots(ctx))
	return !slices.ContainsFunc(b.seen, func(ch Change) bool { return held[ch.Ref] || !see.stillSees(ch) || names(ch, tags) })
}

// stillSees says whether every path a change names is in sight.
func (s sight) stillSees(ch Change) bool {
	if ch.Event == extensions.EventVocabularyChanged {
		return true
	}
	return s.sees(ch.Path) && (ch.From == "" || s.sees(ch.From))
}

// names says whether a change names one of tags.
func names(ch Change, tags map[c.TagID]bool) bool {
	in := func(t TagNamed) bool { return tags[t.ID] }
	return in(ch.Tag) || in(ch.To) || slices.ContainsFunc(ch.Added, in) || slices.ContainsFunc(ch.Removed, in)
}

// errNoRules says no assembly told what is held back.
var errNoRules = errors.New("the never-send rules are not known")

// heldBack asks the assembly what is held back; an error when it cannot
// tell.
func (x *Extensions) heldBack(ctx context.Context, files []c.FileID) (held map[c.FileID]bool, tags map[c.TagID]bool, err error) {
	if x.HeldBack == nil {
		return nil, nil, errNoRules
	}
	held, tags, err = x.HeldBack(context.WithoutCancel(ctx), files)
	if err != nil {
		logger.Error("events: read what is held back; told as resets", "err", err)
	}
	return held, tags, err
}

// heldNow are those of files held back before a write; every one when the
// rules cannot be read.
func (w *Watched) heldNow(ctx context.Context, files []c.FileID) map[c.FileID]bool {
	if x := w.x.Load(); x != nil {
		if held, _, err := x.heldBack(ctx, files); err == nil {
			return held
		}
	}
	all := map[c.FileID]bool{}
	for _, f := range files {
		all[f] = true
	}
	return all
}

// resetsOf is one reset of each event among changes, in their order.
func resetsOf(changes []Change) []Change {
	var out []Change
	for _, ch := range changes {
		if !slices.ContainsFunc(out, func(r Change) bool { return r.Event == ch.Event }) {
			out = append(out, Change{Event: ch.Event, Reset: true})
		}
	}
	return out
}

// lessHeld are changes with the files held back marked so and the tags
// never named left out, a change with nothing left to tell with them.
func lessHeld(changes []Change, held map[c.FileID]bool, tags map[c.TagID]bool) []Change {
	out := make([]Change, 0, len(changes))
	for _, ch := range changes {
		ch.Held = ch.Held || held[ch.Ref]
		switch {
		case ch.Reset:
		case ch.Event == extensions.EventTagsChanged:
			ch.Added, ch.Removed = lessTags(ch.Added, tags), lessTags(ch.Removed, tags)
			if len(ch.Added)+len(ch.Removed) == 0 {
				continue
			}
		case ch.Event == extensions.EventVocabularyChanged:
			if tags[ch.Tag.ID] {
				continue
			}
			if tags[ch.To.ID] { // into a tag never named: gone, as far as an extension knows
				ch.Kind, ch.To = VocabularyRemoved, TagNamed{}
			}
		}
		out = append(out, ch)
	}
	return out
}

// lessTags is list less the tags never named.
func lessTags(list []TagNamed, never map[c.TagID]bool) []TagNamed {
	return slices.DeleteFunc(slices.Clone(list), func(t TagNamed) bool { return never[t.ID] })
}
