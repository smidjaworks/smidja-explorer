package app

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"slices"

	"reflib/internal/api"
	"reflib/internal/merge"
	"reflib/internal/tagalike"
	"reflib/internal/tagkey"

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

// AliasesToCheck lists Other names to check, by tag and text.
func (s *TagService) AliasesToCheck() ([]api.AliasCheckDTO, error) {
	checks, err := s.checks(context.Background())
	if err != nil {
		return nil, err
	}
	return mapSlice(checks, func(ch tagalike.Check) api.AliasCheckDTO {
		return api.AliasCheckDTO{
			Text: ch.Alias.Text, Tag: int64(ch.Alias.Tag), Reason: ch.Reason, Kind: string(ch.Kind),
			Count: ch.Count, Other: int64(ch.Other),
		}
	}), nil
}

// checks are the other names to check now.
func (s *TagService) checks(ctx context.Context) ([]tagalike.Check, error) {
	in, err := s.checkInput(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	return tagalike.Checks(in), nil
}

// checkInput reads what the checks need.
func (s *TagService) checkInput(ctx context.Context) (tagalike.CheckInput, error) {
	var in tagalike.CheckInput
	var err error
	if in.Tags, err = s.core.Lib.Tags(ctx, ""); err != nil {
		return in, err
	}
	if in.Aliases, err = s.core.Lib.Aliases(ctx); err != nil {
		return in, err
	}
	texts := mapSlice(in.Aliases, func(a c.Alias) string { return a.Text })
	if in.Census, err = s.core.Lib.NameKinds(ctx, texts); err != nil {
		return in, err
	}
	authors, err := s.core.Lib.SourceAuthors(ctx)
	if err != nil {
		return in, err
	}
	in.Accounts = map[string]bool{}
	for _, a := range authors {
		in.Accounts[tagkey.Alias(a)] = true
	}
	in.Kept, err = s.keptChecks(ctx)
	return in, err
}

// keptChecks is the count of each alias's reason when the owner kept it.
func (s *TagService) keptChecks(ctx context.Context) (map[string]int, error) {
	out := map[string]int{}
	raw, ok, err := s.core.Lib.Setting(ctx, keyAliasChecks)
	if err != nil || !ok {
		return out, err
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		log.Printf("the kept other names are not read, so each is listed again: %v", err)
		out = map[string]int{}
	}
	return out, nil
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
	info := s.core.tagStep(ctx, "tag.keepAlias", 0, tagArg{"tag", c.TagID(tag)})
	info.Args["alias"] = text
	err = s.core.inStep(ctx, info, func(step c.StepID) error {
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
		if ch.Alias.Text == text {
			return ch.Count, nil
		}
	}
	return 0, nil
}

// keepCount stores the count an alias was kept at.
func (s *TagService) keepCount(ctx context.Context, text string, count int) error {
	kept, err := s.keptChecks(ctx)
	if err != nil {
		return tagError(err)
	}
	kept[text] = count
	raw, err := json.Marshal(kept)
	if err != nil {
		return tagError(err)
	}
	return tagError(s.core.Lib.PutSetting(ctx, keyAliasChecks, string(raw)))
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
func (s *TagService) SplitAlias(tag int64, alias, kind, name string) (api.TagDTO, error) {
	ctx := context.Background()
	sp, err := s.splitOf(tag, alias, kind, name)
	if err != nil {
		return api.TagDTO{}, err
	}
	before, err := readVocabulary(ctx, s.core.Lib)
	if err != nil {
		return api.TagDTO{}, tagError(err)
	}
	carriers, confirmed, err := s.carriers(ctx, sp.from.ID)
	if err != nil {
		return api.TagDTO{}, err
	}
	info := s.core.tagStep(ctx, "tag.split", 0, tagArg{"tag", sp.from.ID})
	info.Args["alias"], info.Args["name"] = sp.text, sp.name
	made, err := asStep(ctx, s.core, info, func(step c.StepID) (c.TagID, error) { return s.splitIn(ctx, step, sp) })
	if err != nil {
		return api.TagDTO{}, err
	}
	if err := s.recheckLost(ctx, before, sp, confirmed); err != nil {
		return api.TagDTO{}, err
	}
	s.core.TagsChanged.Reset()
	if err := s.core.Lib.MarkMergeDue(ctx, carriers, true); err != nil {
		return api.TagDTO{}, tagError(err)
	}
	if err := s.core.vocabularyChanged(ctx, []c.TagID{sp.from.ID, made}, []string{sp.text}); err != nil {
		return api.TagDTO{}, err
	}
	s.core.sendReviewCount(ctx)
	return s.tag(made)
}

// splitOf checks what a split asks for: an alias of the tag, a kind and a
// name, the alias as typed when none.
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
	return sp, nil
}

// carriers are the library files that carry a tag in any state, and those
// that have it confirmed.
func (s *TagService) carriers(ctx context.Context, tag c.TagID) (all, confirmed []c.FileID, err error) {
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
// differs. It returns the tag.
func (s *TagService) splitIn(ctx context.Context, step c.StepID, sp split) (c.TagID, error) {
	if err := s.core.Lib.DeleteAlias(ctx, step, sp.text); err != nil {
		return 0, tagError(err)
	}
	id, err := s.core.Lib.PutTag(ctx, step, c.Tag{Type: sp.kind, Name: sp.name})
	if err != nil {
		return 0, tagError(err)
	}
	if tagkey.Alias(sp.name) == sp.text {
		return id, nil
	}
	err = s.core.Lib.PutAlias(ctx, step, c.Alias{Text: sp.text, Tag: id, Origin: c.AliasSplit})
	return id, tagError(err)
}

// recheckLost writes Check again where the old tag is confirmed and the
// evidence gave it with the old vocabulary but not with the new one.
func (s *TagService) recheckLost(ctx context.Context, before *merge.Vocabulary, sp split, confirmed []c.FileID) error {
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
		if slices.Contains(lostTags(in.Evidence, before, after, rules), sp.from.ID) {
			items = append(items, recheckItem(in.File, sp))
		}
	}
	return tagError(s.core.Lib.PutRecheck(ctx, items))
}

// lostTags are the tags a file's evidence gives with one vocabulary and
// not with another (merge.Lost of ADR 0049 §8, for the split).
func lostTags(evidence []c.Evidence, before, after *merge.Vocabulary, rules merge.Rules) []c.TagID {
	now := map[c.TagID]bool{}
	for _, cand := range merge.Candidates(evidence, after, rules) {
		now[cand.Tag] = true
	}
	var out []c.TagID
	for _, cand := range merge.Candidates(evidence, before, rules) {
		if cand.Tag != 0 && !now[cand.Tag] {
			out = append(out, cand.Tag)
		}
	}
	return out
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
	items, err := k.Lib.ReviewItems(ctx, c.ReviewRecheck, 0)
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
func (s *TagService) Related(tag int64) ([]api.RelationDTO, error) {
	ctx := context.Background()
	vocab, err := s.vocabulary()
	if err != nil {
		return nil, err
	}
	t, ok := vocab[c.TagID(tag)]
	if !ok {
		return nil, errTagUnknown()
	}
	co, err := s.core.Lib.Related(ctx, t.ID)
	if err != nil {
		return nil, tagError(err)
	}
	stored, err := s.storedRelation(ctx, t)
	if err != nil {
		return nil, err
	}
	out := []api.RelationDTO{}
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
func relatedOfKind(vocab map[c.TagID]c.Tag, co []c.TagCooccurrence, kind c.TagType) []api.RelatedDTO {
	out := []api.RelatedDTO{}
	for _, r := range co {
		if vocab[r.Tag].Type == kind {
			out = append(out, api.RelatedDTO{Tag: int64(r.Tag), Files: r.Files})
		}
	}
	return out
}

// withStored lists the stored tags with the files they share, the most
// first, then by ID.
func withStored(co []c.TagCooccurrence, stored []c.TagID) []api.RelatedDTO {
	files := keyed(co, func(r c.TagCooccurrence) c.TagID { return r.Tag })
	out := mapSlice(stored, func(id c.TagID) api.RelatedDTO {
		return api.RelatedDTO{Tag: int64(id), Files: files[id].Files}
	})
	slices.SortFunc(out, func(a, b api.RelatedDTO) int {
		if a.Files != b.Files {
			return b.Files - a.Files
		}
		return int(a.Tag - b.Tag)
	})
	return out
}

// relation is one relation, at most relationMax of its tags.
func relation(r relationKind, list []api.RelatedDTO) api.RelationDTO {
	return api.RelationDTO{
		Relation: r.code, Kind: string(r.kind), Tags: list[:min(len(list), relationMax)],
		More: max(len(list)-relationMax, 0),
	}
}
