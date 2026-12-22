package exchanges

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/exchange"
	"reflib/internal/merge"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The vocabulary of an import (ADR 0046 §5), written in the import's step
// and never over what the library holds: tags by kind and name, made when
// missing, their aliases and descriptions added where free; the ignored
// names and the pairs not answered here; views and batches by name.
// Collections are settled once the files are matched (importwrite.go).

// importVocab is the vocabulary lines of an export, and what each of its
// IDs is here once settled.
type importVocab struct {
	tags        []exchange.Tag
	ignored     []exchange.Ignored
	notSame     []exchange.NotSame
	collections []exchange.Collection
	views       []exchange.View
	batches     []exchange.Batch
	roleRules   []exchange.RoleRule
	sequences   []exchange.Sequence
	pins        []exchange.Pin
	nsfw        []exchange.NsfwFolder

	tagHere   map[int]c.TagID
	batchHere map[int]c.BatchID
	// skipped are the other names not added here (ADR 0049 §3).
	skipped []api.SkippedAlias
}

// keep keeps a vocabulary line; one of a type this version does not know is
// passed over.
func (v *importVocab) keep(line exchange.Line) {
	switch {
	case line.Tag != nil:
		v.tags = append(v.tags, *line.Tag)
	case line.Ignored != nil:
		v.ignored = append(v.ignored, *line.Ignored)
	case line.NotSame != nil:
		v.notSame = append(v.notSame, *line.NotSame)
	case line.Collection != nil:
		v.collections = append(v.collections, *line.Collection)
	case line.View != nil:
		v.views = append(v.views, *line.View)
	case line.Batch != nil:
		v.batches = append(v.batches, *line.Batch)
	case line.RoleRule != nil:
		v.roleRules = append(v.roleRules, *line.RoleRule)
	case line.Sequence != nil:
		v.sequences = append(v.sequences, *line.Sequence)
	case line.Pin != nil:
		v.pins = append(v.pins, *line.Pin)
	case line.NsfwFolder != nil:
		v.nsfw = append(v.nsfw, *line.NsfwFolder)
	}
}

// settleVocab writes the vocabulary in the step.
func (k *Exchanges) settleVocab(ctx context.Context, step c.StepID, run *importRun) error {
	for _, settle := range []func(context.Context, c.StepID, *importRun) error{
		k.settleNsfw, k.settleTags, k.settleAliases, k.settleNames, k.settleViews, k.settleBatches, k.settleRoleRules,
	} {
		if err := settle(ctx, step, run); err != nil {
			return err
		}
	}
	return nil
}

// vocabKey is a tag as PutTag finds it: its kind and folded name.
type vocabKey struct {
	kind c.TagType
	name string
}

// settleTags finds or makes each tag; a new one takes its description,
// which files it is for and, once all are made, its series. A tag here
// takes the file's description and media where it has none of its own.
func (k *Exchanges) settleTags(ctx context.Context, step c.StepID, run *importRun) error {
	v := &run.vocab
	v.tagHere = map[int]c.TagID{}
	have, err := k.Lib.Tags(ctx, "")
	if err != nil {
		return err
	}
	byKey := map[vocabKey]c.Tag{}
	for _, t := range have {
		byKey[vocabKey{t.Type, tagkey.Fold(t.Name)}] = t
	}
	var made []exchange.Tag
	for _, t := range v.tags {
		old, exists := byKey[vocabKey{c.TagType(t.Kind), tagkey.Fold(t.Name)}]
		tag := c.Tag{Type: c.TagType(t.Kind), Name: t.Name, Description: t.Description, Media: mediaRead(t.Media)}
		id, err := k.Lib.PutTag(ctx, step, tag)
		if err != nil {
			return err
		}
		v.tagHere[t.ID] = id
		if !exists {
			made = append(made, t)
			old = c.Tag{ID: id, Type: tag.Type}
			if err := k.fillLinks(ctx, step, id, t.Links); err != nil {
				return err
			}
			err = k.fillByFace(ctx, step, old, t)
		} else {
			err = k.fillTag(ctx, step, old, t)
		}
		if err != nil {
			return err
		}
	}
	return k.settleSeries(ctx, step, v, made)
}

// fillTag gives a tag here the file's description, media, links and
// switch Recognise by face where it has none of its own. A link this version does not take is left out.
func (k *Exchanges) fillTag(ctx context.Context, step c.StepID, old c.Tag, t exchange.Tag) error {
	if err := k.fillLinks(ctx, step, old.ID, t.Links); err != nil {
		return err
	}
	if old.Description == "" && t.Description != "" {
		if err := k.Lib.SetTagDescription(ctx, step, old.ID, t.Description); err != nil {
			return err
		}
	}
	if m := mediaRead(t.Media); old.Media.Or() == c.TagForAny && m != c.TagForAny {
		if err := k.Lib.SetTagMedia(ctx, step, old.ID, m); err != nil {
			return err
		}
	}
	return k.fillByFace(ctx, step, old, t)
}

// fillByFace switches Recognise by face on for a person the file has it
// on for (ADR 0065 §6); a tag here that has it on keeps it.
func (k *Exchanges) fillByFace(ctx context.Context, step c.StepID, old c.Tag, t exchange.Tag) error {
	if !t.ByFace || old.ByFace || old.Type != c.TagPerson {
		return nil
	}
	return k.Lib.SetTagByFace(ctx, step, old.ID, true)
}

// fillLinks gives a tag the file's links when it has none (board 111, D4).
func (k *Exchanges) fillLinks(ctx context.Context, step c.StepID, tag c.TagID, from []exchange.Link) error {
	if len(from) == 0 {
		return nil
	}
	have, err := k.Lib.TagLinks(ctx, []c.TagID{tag})
	if err != nil || len(have[tag]) > 0 {
		return err
	}
	var links []c.TagLink
	for _, l := range from {
		if c.WebAddress(strings.TrimSpace(l.URL)) && len(links) < c.MaxTagLinks {
			links = append(links, c.TagLink{URL: l.URL, Title: l.Title})
		}
	}
	return k.Lib.SetTagLinks(ctx, step, tag, links)
}

// mediaRead is which files a tag of the file is for: any when it says
// nothing or what this version does not know.
func mediaRead(s string) c.TagMedia {
	if m := c.TagMedia(s); m.Valid() {
		return m
	}
	return c.TagForAny
}

// settleSeries gives each character made its series of the file, those
// that are series here; the old single series is read as one (exchange.Tag).
func (k *Exchanges) settleSeries(ctx context.Context, step c.StepID, v *importVocab, made []exchange.Tag) error {
	for _, t := range made {
		var series []c.TagID
		for _, s := range t.AllSeries() {
			if id, ok := v.tagHere[s]; ok {
				series = append(series, id)
			}
		}
		if len(series) == 0 || c.TagType(t.Kind) != c.TagCharacter {
			continue
		}
		if err := k.Lib.SetSeries(ctx, step, v.tagHere[t.ID], series); err != nil && !errors.Is(err, c.ErrNoRow) {
			return err
		}
	}
	return nil
}

// settleAliases adds each alias no tag has here and that names no tag of
// another kind here; the others are counted as skipped (ADR 0049 §3).
func (k *Exchanges) settleAliases(ctx context.Context, step c.StepID, run *importRun) error {
	g, err := k.aliasGateNow(ctx)
	if err != nil {
		return err
	}
	v := &run.vocab
	v.skipped = []api.SkippedAlias{}
	for _, t := range v.tags {
		if err := k.settleTagAliases(ctx, step, &g, v, t); err != nil {
			return err
		}
	}
	return nil
}

// aliasGateNow is the gate over the aliases and tags stored now.
func (k *Exchanges) aliasGateNow(ctx context.Context) (aliasGate, error) {
	g := aliasGate{owner: map[string]c.TagID{}, named: map[string][]c.Tag{}, kinds: map[c.TagID]c.TagType{}}
	have, err := k.Lib.Aliases(ctx)
	if err != nil {
		return g, err
	}
	tags, err := k.Lib.Tags(ctx, "")
	if err != nil {
		return g, err
	}
	for _, a := range have {
		g.owner[a.Text] = a.Tag
	}
	for _, t := range tags {
		g.named[tagkey.Alias(t.Name)] = append(g.named[tagkey.Alias(t.Name)], t)
		g.kinds[t.ID] = t.Type
	}
	return g, nil
}

// settleTagAliases stores the aliases of one imported tag the gate lets
// on, and notes those it skips, with why.
func (k *Exchanges) settleTagAliases(ctx context.Context, step c.StepID, g *aliasGate, v *importVocab, t exchange.Tag) error {
	here := v.tagHere[t.ID]
	for _, text := range t.Aliases {
		text = tagkey.Alias(text)
		reason, add := g.admit(text, here)
		if reason != "" {
			v.skipped = append(v.skipped, api.SkippedAlias{Text: text, Tag: int64(here), Kind: string(g.kinds[here]), Reason: reason})
		}
		if !add {
			continue
		}
		g.owner[text] = here
		if err := k.Lib.PutAlias(ctx, step, c.Alias{Text: text, Tag: here, Origin: c.AliasImport}); err != nil {
			return err
		}
	}
	return nil
}

// aliasGate says which aliases of an import go on: the owner of each text
// here, the tags by the key of their name, and each tag's kind.
type aliasGate struct {
	owner map[string]c.TagID
	named map[string][]c.Tag
	kinds map[c.TagID]c.TagType
}

// admit says whether an alias of the tag goes on, and the reason it is
// skipped when it names another thing; an empty text, or one the tag has,
// is passed over without one.
func (g aliasGate) admit(text string, tag c.TagID) (reason string, add bool) {
	if owner, ok := g.owner[text]; text == "" || owner == tag {
		return "", false
	} else if ok {
		return api.ReasonAliasTaken, false
	}
	for _, other := range g.named[text] {
		if other.Type != g.kinds[tag] && !merge.Roles(other.Type, g.kinds[tag]) {
			return api.ReasonAliasIsTag, false
		}
	}
	return "", true
}

// settleNames adds the ignored names and the pairs not answered here.
func (k *Exchanges) settleNames(ctx context.Context, step c.StepID, run *importRun) error {
	have, err := k.Lib.IgnoredNames(ctx)
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, n := range have {
		known[n.Key] = true
	}
	for _, n := range run.vocab.ignored {
		if !known[n.Key] {
			if err := k.Lib.SetIgnored(ctx, step, n.Key, n.Ignored); err != nil {
				return err
			}
		}
	}
	for _, p := range run.vocab.notSame {
		a, okA := run.vocab.tagHere[p.Tags[0]]
		b, okB := run.vocab.tagHere[p.Tags[1]]
		if okA && okB && a != b {
			if err := k.Lib.SetNotDuplicate(ctx, step, c.NewTagPair(a, b)); err != nil && !errors.Is(err, c.ErrNoRow) {
				return err
			}
		}
	}
	return nil
}

// settleViews saves each view: one of the same name and the same search is
// there already; one of the same name with another is saved as "name
// (imported)", unless that is taken too. The rest of an import adds none.
func (k *Exchanges) settleViews(ctx context.Context, step c.StepID, run *importRun) error {
	if run.job.header.Rest {
		return nil
	}
	have, err := k.Lib.Views(ctx)
	if err != nil {
		return err
	}
	byName := map[string]c.SavedView{}
	for _, view := range have {
		byName[tagkey.Fold(view.Name)] = view
	}
	for _, line := range run.vocab.views {
		view := c.SavedView{Name: line.Name, Query: line.Query, Path: run.job.folderHere(line.Root, line.Path)}
		if old, ok := byName[tagkey.Fold(view.Name)]; ok {
			if reflect.DeepEqual(old.Query, view.Query) && c.PathKey(old.Path) == c.PathKey(view.Path) {
				continue
			}
			view.Name = importedName(view.Name)
			if _, taken := byName[tagkey.Fold(view.Name)]; taken {
				continue
			}
		}
		saved, err := k.Lib.SaveView(ctx, step, view)
		if err != nil {
			return err
		}
		byName[tagkey.Fold(saved.Name)] = saved
	}
	return nil
}

// settleRoleRules gives each folder of the export found here its rule for
// a conditional role, unless the folder has one for that role already. A
// folder not here, or a mode this version does not know, is passed over.
// The rest of an import adds none.
func (k *Exchanges) settleRoleRules(ctx context.Context, step c.StepID, run *importRun) error {
	if run.job.header.Rest || len(run.vocab.roleRules) == 0 {
		return nil
	}
	have, err := k.Lib.RoleRules(ctx)
	if err != nil {
		return err
	}
	ruled := map[string]bool{}
	for _, r := range have {
		ruled[c.PathKey(r.Path)+"|"+string(r.Role)] = true
	}
	for _, line := range run.vocab.roleRules {
		mode := c.RoleMode(line.Mode)
		folder := run.job.folderHere(line.Root, line.Path)
		if folder == "" || (mode != c.RoleAlways && mode != c.RoleNever) || ruled[c.PathKey(folder)+"|"+line.Role] {
			continue
		}
		d, err := k.Lib.DirByPath(ctx, folder)
		if errors.Is(err, c.ErrNoRow) {
			continue
		}
		if err != nil {
			return err
		}
		if err := k.Lib.SetRoleRule(ctx, step, d.ID, c.ModelRole(line.Role), mode); err != nil {
			return err
		}
		ruled[c.PathKey(folder)+"|"+line.Role] = true
	}
	return nil
}

// stepFiles are the files of the steps, in their order.
func stepFiles(steps []c.SequenceStep) []c.FileID {
	return conv.Map(steps, func(st c.SequenceStep) c.FileID { return st.File })
}

// importedName is the name of a view or collection whose name is taken
// here by one with other content.
func importedName(name string) string { return name + " (imported)" }

// folderHere is a folder of the export as it is here: below a chosen root,
// or the path as it was; "" for none.
func (job importJob) folderHere(root int, path string) string {
	if root == 0 {
		return path
	}
	here, ok := job.here[root]
	if !ok {
		return ""
	}
	return filepath.Join(here, filepath.FromSlash(path))
}

// settleBatches finds each batch by site, label and start, or makes it,
// its label written in the step.
func (k *Exchanges) settleBatches(ctx context.Context, step c.StepID, run *importRun) error {
	v := &run.vocab
	v.batchHere = map[int]c.BatchID{}
	have, err := k.Lib.Batches(ctx)
	if err != nil {
		return err
	}
	type batchKey struct {
		site, label string
		start       int64
	}
	byKey := map[batchKey]c.BatchID{}
	for _, b := range have {
		byKey[batchKey{b.Site, b.Label, b.StartedAt.UnixMilli()}] = b.ID
	}
	for _, line := range v.batches {
		if id, ok := byKey[batchKey{line.Site, line.Label, line.StartedAt}]; ok {
			v.batchHere[line.ID] = id
			continue
		}
		id, err := k.makeBatch(ctx, step, run.job, line)
		if err != nil {
			return err
		}
		v.batchHere[line.ID] = id
	}
	return nil
}

// makeBatch makes a batch of the export here, with its folder when that
// has a row.
func (k *Exchanges) makeBatch(ctx context.Context, step c.StepID, job importJob, line exchange.Batch) (c.BatchID, error) {
	b := c.Batch{Site: line.Site, StartedAt: time.UnixMilli(line.StartedAt), EndedAt: time.UnixMilli(line.EndedAt)}
	if dir := job.folderHere(line.Root, line.Path); dir != "" {
		if d, err := k.Lib.DirByPath(ctx, dir); err == nil {
			b.Dir = d.ID
		}
	}
	id, err := k.Lib.CreateBatch(ctx, b, nil)
	if err != nil || line.Label == "" {
		return id, err
	}
	return id, k.Lib.LabelBatch(ctx, step, id, line.Label)
}
