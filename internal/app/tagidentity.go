package app

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/merge"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The tag manager's repairs of ADR 0049 §7: "This is a different tag",
// Other names to check and "It is the same"; and the relations of §4.

// keyAliasChecks is the setting that keeps, by alias text, the count of
// its reason when the owner answered "It is the same": it is listed again
// once that count doubles.
const keyAliasChecks = "tags.aliasChecks"

// relationMax is the most tags one relation lists.
const relationMax = 50

// AliasesToCheck lists Other names to check, by tag and text: the aliases
// the merge holds under suspicion.
func (s *TagService) AliasesToCheck() ([]api.AliasCheck, error) {
	checks, err := s.checks(context.Background())
	if err != nil {
		return nil, err
	}
	return conv.Map(checks, func(ch merge.AliasCheck) api.AliasCheck {
			return api.AliasCheck{
				Text: ch.Text, Tag: int64(ch.Tag), Reason: ch.Reason, Kind: string(ch.Kind),
				Count: ch.Count, Other: int64(ch.Other),
			}
		}),

		nil
}

// checks are the other names to check now.
func (s *TagService) checks(ctx context.Context) ([]merge.AliasCheck, error) {
	tags, err := s.core.Lib.Tags(ctx, "")
	if err != nil {
		return nil, tagError(err)
	}
	aliases, err := s.core.Lib.Aliases(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	checks, err := aliasChecks(ctx, s.core.Lib, tags, aliases)
	return checks, tagError(err)
}

// aliasChecks are the aliases under suspicion (ADR 0049 §7): one list for
// the merge, the census and the tag manager.
func aliasChecks(ctx context.Context, lib vocabularyStores, tags []c.Tag, aliases []c.Alias) ([]merge.AliasCheck, error) {
	in, err := aliasCheckInput(ctx, lib, tags, aliases)
	if err != nil {
		return nil, err
	}
	return merge.AliasChecks(in), nil
}

// aliasCheckInput reads what the alias checks need beside the vocabulary:
// the census's stated kinds of the aliases' texts, the site accounts and
// authors the sources recorded, and the counts kept by "It is the same".
func aliasCheckInput(ctx context.Context, lib vocabularyStores, tags []c.Tag, aliases []c.Alias) (merge.AliasCheckInput, error) {
	in := merge.AliasCheckInput{Tags: tags, Aliases: aliases, Accounts: map[string]bool{}}
	var err error
	if in.Stated, err = lib.NameKinds(ctx, conv.Map(aliases, func(a c.Alias) string { return a.Text })); err != nil {
		return in, err
	}
	authors, err := lib.SourceAuthors(ctx)
	if err != nil {
		return in, err
	}
	for _, a := range authors {
		in.Accounts[tagkey.Alias(a)] = true
	}
	in.Kept, err = keptChecks(ctx, lib)
	return in, err
}

// keptChecks is the count of each alias's reason when the owner kept it.
func keptChecks(ctx context.Context, lib c.SettingsStore) (map[string]int, error) {
	out, err := readSetting[map[string]int](ctx, lib, keyAliasChecks) // a value that does not read lists each again
	if out == nil {
		out = map[string]int{}
	}
	return out, err
}

// KeepAlias is "It is the same": the alias is checked, in one step, and
// the count of its reason kept so it is listed again once that doubles.
func (s *TagService) KeepAlias(tag int64, alias string) error {
	ctx := context.Background()
	text := tagkey.Alias(alias)
	if owner, err := s.aliasOwner(text); err != nil || owner != c.TagID(tag) {
		return cmpErr(err, errAliasUnknown(text))
	}
	count, err := s.checkCount(ctx, text)
	if err != nil {
		return err
	}
	info := s.core.tagStep(ctx, "tag.keepAlias", 0, tagArg{api.ValueTag, c.TagID(tag)})
	info.Args["alias"] = text
	err = s.core.InStep(ctx, info, func(step c.StepID) error {
		return s.vocabularyChanged(s.core.Lib.CheckAlias(ctx, step, text), c.TagID(tag), text)
	})
	if err != nil {
		return err
	}
	return s.keepCount(ctx, text, count)
}

// cmpErr is err, or the other error when err is nil.
func cmpErr(err, other error) error {
	if err != nil {
		return err
	}
	return other
}

// checkCount is the count of an alias's reason to check now; 0 if none.
func (s *TagService) checkCount(ctx context.Context, text string) (int, error) {
	checks, err := s.checks(ctx)
	if err != nil {
		return 0, err
	}
	for _, ch := range checks {
		if ch.Text == text {
			return ch.Count, nil
		}
	}
	return 0, nil
}

// keepCount stores the count an alias was kept at.
func (s *TagService) keepCount(ctx context.Context, text string, count int) error {
	kept, err := keptChecks(ctx, s.core.Lib)
	if err != nil {
		return tagError(err)
	}
	kept[text] = count
	return tagError(writeSetting(ctx, s.core.Lib, keyAliasChecks, kept))
}

// split is "This is a different tag" as asked: the old tag, the alias,
// and the new tag's kind and name.
type split struct {
	from c.Tag
	text string
	kind c.TagType
	name string
}

// SplitAlias is "This is a different tag", one step (ADR 0049 §7).
func (s *TagService) SplitAlias(tag int64, alias, kind, name string) (api.Tag, error) {
	ctx := context.Background()
	sp, err := s.splitOf(tag, alias, kind, name)
	if err != nil {
		return api.Tag{}, err
	}
	before, err := readVocabulary(ctx, s.core.Lib)
	if err != nil {
		return api.Tag{}, tagError(err)
	}
	carriers, confirmed, err := s.carriers(ctx, sp.from.ID)
	if err != nil {
		return api.Tag{}, err
	}
	info := s.core.tagStep(ctx, stepSplit, 0, tagArg{api.ValueTag, sp.from.ID})
	info.Args["alias"], info.Args["name"] = sp.text, sp.name
	info.Args[argSplitTag], info.Args[argSplitKind] = strconv.FormatInt(int64(sp.from.ID), 10), string(sp.kind)
	unsent, err := s.core.splitUnsent(ctx, sp)
	if err != nil {
		return api.Tag{}, err
	}
	if unsent {
		info.Args[argState] = stateNeverSent
	}
	var made c.TagID
	err = s.core.InStepPartly(ctx, info, func(step c.StepID) error {
		made, err = s.splitIn(ctx, step, sp)
		return err
	}, func() { logError("tags: a split that failed half way", s.splitTold(ctx, sp, made, carriers)) })
	if err != nil {
		return api.Tag{}, err
	}
	lost := s.recheckLost(ctx, before, sp, confirmed) // the split stands: it is told whatever became of this
	if err := cmp.Or(lost, s.splitTold(ctx, sp, made, carriers)); err != nil {
		return api.Tag{}, err
	}
	return s.tag(made)
}

// splitTold tells what a split changed: every view reads its tags again, and
// the files that carry the old tag are merged again with the vocabulary now.
func (s *TagService) splitTold(ctx context.Context, sp split, made c.TagID, carriers []c.FileID) error {
	s.core.TagsChanged.Reset()
	due := tagError(s.core.Lib.MarkMergeDue(ctx, carriers, true))
	return cmp.Or(s.core.vocabularyChanged(ctx, []c.TagID{sp.from.ID, made}, []string{sp.text}), due)
}

// splitOf checks what a split asks for: an alias of the tag, a kind and a
// name, the alias as typed when none; the name of a tag to be made is no
// tag's other name but the alias split off.
func (s *TagService) splitOf(tag int64, alias, kind, name string) (split, error) {
	sp := split{text: tagkey.Alias(alias), kind: c.TagType(kind), name: tagName(name)}
	if sp.name == "" {
		sp.name = tagName(alias)
	}
	switch {
	case sp.text == "":
		return sp, errAliasEmpty()
	case !knownKind(sp.kind):
		return sp, errTagKindUnknown(kind)
	}
	vocab, err := s.vocabulary()
	if err != nil {
		return sp, err
	}
	var ok bool
	if sp.from, ok = vocab[c.TagID(tag)]; !ok {
		return sp, errTagUnknown()
	}
	owner, err := s.aliasOwner(sp.text)
	if err != nil || owner != sp.from.ID {
		return sp, cmpErr(err, errAliasUnknown(sp.text))
	}
	if _, found := kindNamed(vocab, sp.kind, sp.name); found || tagkey.Alias(sp.name) == sp.text {
		return sp, nil
	}
	return sp, s.notAnOtherName(vocab, sp.name, 0)
}

// carriers are the library files that carry a tag in any state, and those
// that have it confirmed.
func (s *tagVocab) carriers(ctx context.Context, tag c.TagID) (all, confirmed []c.FileID, err error) {
	q := c.Query{WholeLibrary: true, ShowHidden: true, AnyTags: []c.TagID{tag}}
	q.TagStates = []c.TagState{c.TagConfirmed, c.TagSuggested, c.TagRejected}
	if all, err = s.core.Lib.QueryIDs(ctx, q); err != nil {
		return nil, nil, storeError(err, errTagUnknown())
	}
	q.TagStates = []c.TagState{c.TagConfirmed}
	confirmed, err = s.core.Lib.QueryIDs(ctx, q)
	return all, confirmed, storeError(err, errTagUnknown())
}

// splitIn takes the alias off its tag and makes or finds the tag of the
// kind and name, with the alias as its other name when the name's key
// differs. The tag is never sent when the old one is not, before any file
// has it. It returns the tag.
func (s *TagService) splitIn(ctx context.Context, step c.StepID, sp split) (c.TagID, error) {
	if err := s.core.Lib.DeleteAlias(ctx, step, sp.text); err != nil {
		return 0, tagError(err)
	}
	id, err := s.core.Lib.PutTag(ctx, step, c.Tag{Type: sp.kind, Name: sp.name})
	if err != nil {
		return 0, tagError(err)
	}
	if _, err := s.core.unsentToo(ctx, []c.TagID{sp.from.ID}, id); err != nil {
		return id, err
	}
	if tagkey.Alias(sp.name) == sp.text {
		return id, nil
	}
	err = s.core.Lib.PutAlias(ctx, step, c.Alias{Text: sp.text, Tag: id, Origin: c.AliasSplit})
	return id, tagError(err)
}

// recheckLost writes Check again where the old tag is confirmed and the
// evidence gave it with the old vocabulary but not with the new one.
func (s *tagVocab) recheckLost(ctx context.Context, before *merge.Vocabulary, sp split, confirmed []c.FileID) error {
	if len(confirmed) == 0 {
		return nil
	}
	after, err := readVocabulary(ctx, s.core.Lib)
	if err != nil {
		return tagError(err)
	}
	inputs, err := s.core.Lib.MergeInputs(ctx, confirmed)
	if err != nil {
		return tagError(err)
	}
	rules := s.core.mergeRules()
	var items []c.ReviewItem
	for _, in := range inputs {
		if slices.Contains(merge.Lost(in.Evidence, before, after, rules), sp.from.ID) {
			items = append(items, recheckItem(in.File, sp))
		}
	}
	return tagError(s.core.Lib.PutRecheck(ctx, items))
}

// stepSplit is the action of a split's step.
const stepSplit = "tag.split"

// The arguments of a split's step that hold the old tag's ID and the new
// one's kind, for its redo.
const (
	argSplitTag  = "tagID"
	argSplitKind = "splitKind"
)

// splitRedone brings Check again back when a split is done again: the
// vocabulary before it is the one now with the other name on its old tag.
func (k *Core) splitRedone(ctx context.Context, st c.Step) error {
	id, text, ok := splitArgs(st)
	if !ok {
		return nil
	}
	vocab, err := k.Vocabulary(ctx)
	if err != nil {
		return err
	}
	from, ok := vocab[id]
	if !ok {
		return nil
	}
	before, err := vocabularyWith(ctx, k.Lib, &c.Alias{Text: text, Tag: from.ID})
	if err != nil {
		return err
	}
	tags := k.tagVocab()
	_, confirmed, err := tags.carriers(ctx, from.ID)
	if err != nil {
		return err
	}
	if err := tags.recheckLost(ctx, before, split{from: from, text: text}, confirmed); err != nil {
		return err
	}
	return nil
}

// splitArgs are the old tag and the other name of a split's step; ok is
// false for a step that does not say them.
func splitArgs(st c.Step) (c.TagID, string, bool) {
	id, err := strconv.ParseInt(st.Args[argSplitTag], 10, 64)
	text := st.Args["alias"]
	return c.TagID(id), text, err == nil && text != ""
}

// recheckItem is Check again for the split's tag on a file.
func recheckItem(file c.FileID, sp split) c.ReviewItem {
	return c.ReviewItem{
		File: file, Kind: c.ReviewRecheck, Type: sp.from.Type, Key: c.ReviewKey([]c.TagID{sp.from.ID}), Score: 1,
		Candidates: []c.TagAssignment{{File: file, Tag: sp.from.ID, State: c.TagConfirmed, Confidence: 1}},
		Raw:        []c.RawTag{{Text: sp.text, Score: 1}},
	}
}

// dropStaleRechecks removes the Check again items whose other name is its
// tag's again: the split was undone.
func (k *Core) dropStaleRechecks(ctx context.Context) error {
	items, err := k.Lib.ReviewItems(ctx, c.ReviewRecheck, -1)
	if err != nil || len(items) == 0 {
		return err
	}
	aliases, err := k.Lib.Aliases(ctx)
	if err != nil {
		return err
	}
	owner := keyed(aliases, func(a c.Alias) string { return a.Text })
	for _, item := range items {
		tags := c.ReviewKeyTags(item.Key)
		if len(item.Raw) == 0 || len(tags) != 1 || owner[item.Raw[0].Text].Tag != tags[0] {
			continue
		}
		if err := k.Lib.ResolveReview(ctx, item.ID); err != nil && !errors.Is(err, c.ErrNoRow) {
			return err
		}
	}
	return nil
}

// relationsOf are the relations a tag of each kind lists (ADR 0049 §4):
// the relation's code and the kind of the other tags.
var relationsOf = map[c.TagType][]relationKind{
	c.TagCharacter: {{"series", c.TagSeries}, {"drawn_by", c.TagArtist}, {"cosplayed_by", c.TagPerson}, {"appears_with", c.TagCharacter}},
	c.TagSeries:    {{"characters", c.TagCharacter}, {"drawn_by", c.TagArtist}},
	c.TagArtist:    {{"draws", c.TagCharacter}, {"draws", c.TagSeries}},
	c.TagPerson:    {{"cosplays", c.TagCharacter}, {"photographed_by", c.TagArtist}},
}

// relationKind is one relation: its code and the kind of its tags.
type relationKind struct {
	code string
	kind c.TagType
}

// Related lists a tag's relations: the stored series and characters, the
// others from the confirmed tags of the library's files.
func (s *TagService) Related(tag int64) ([]api.Relation, error) {
	ctx := context.Background()
	vocab, err := s.vocabulary()
	if err != nil {
		return nil, err
	}
	t, ok := vocab[c.TagID(tag)]
	if !ok {
		return nil, errTagUnknown()
	}
	co, err := s.core.Lib.Related(ctx, t.ID, s.core.Nsfw())
	if err != nil {
		return nil, tagError(err)
	}
	stored, err := s.storedRelation(ctx, t)
	if err != nil {
		return nil, err
	}
	out := []api.Relation{}
	for _, r := range relationsOf[t.Type] {
		list := relatedOfKind(vocab, co, r.kind)
		if r.code == "series" || r.code == "characters" {
			list = withStored(co, stored)
		}
		out = append(out, relation(r, list))
	}
	return out, nil
}

// storedRelation is a character's series or a series' characters.
func (s *TagService) storedRelation(ctx context.Context, t c.Tag) ([]c.TagID, error) {
	switch t.Type {
	case c.TagCharacter:
		return t.Series, nil
	case c.TagSeries:
		chars, err := s.core.Lib.Characters(ctx, t.ID)
		return chars, tagError(err)
	}
	return nil, nil
}

// relatedOfKind are the co-occurring tags of one kind, the most files first.
func relatedOfKind(vocab map[c.TagID]c.Tag, co []c.TagCooccurrence, kind c.TagType) []api.Related {
	out := []api.Related{}
	for _, r := range co {
		if vocab[r.Tag].Type == kind {
			out = append(out, api.Related{Tag: int64(r.Tag), Files: r.Files})
		}
	}
	return out
}

// withStored lists the stored tags with the files they share, the most
// first, then by ID.
func withStored(co []c.TagCooccurrence, stored []c.TagID) []api.Related {
	files := keyed(co, func(r c.TagCooccurrence) c.TagID { return r.Tag })
	out := conv.Map(stored, func(id c.TagID) api.Related {
		return api.Related{Tag: int64(id), Files: files[id].Files}
	})

	slices.SortFunc(out, func(a, b api.Related) int {
		if a.Files != b.Files {
			return b.Files - a.Files
		}
		return int(a.Tag - b.Tag)
	})
	return out
}

// relation is one relation, at most relationMax of its tags.
func relation(r relationKind, list []api.Related) api.Relation {
	return api.Relation{
		Relation: r.code, Kind: string(r.kind), Tags: list[:min(len(list), relationMax)],
		More: max(len(list)-relationMax, 0),
	}
}

func errAliasUnknown(alias string) error {
	return fail(api.APINotFound, api.ReasonAliasUnknown, alias+" is no longer an other name of the tag", map[string]string{api.ValueAlias: alias})
}
