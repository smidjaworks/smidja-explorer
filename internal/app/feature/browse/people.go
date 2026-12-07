package browse

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// A person searched by name (board 159, ADR 0065 §7): person:, and the
// other keys of the person kind (cosplayer:, model:), finds the pictures
// where the tag is confirmed or where the match by face suggests it, while
// a tag of the name has Recognise by face on and the face models are
// there. Otherwise, and always for the assistants and rl (ADR 0065 §1),
// the tag alone, as tag: finds it.

// faceSearch is how far a search may find people by face.
type faceSearch int

const (
	facesNever    faceSearch = iota // the tag alone, and nothing said: MCP and rl
	facesNoModels                   // the tag alone, and the state says why
	facesReady                      // by face where a tag's switch is on
)

// faceSearch is how far the window's search may find people by face now.
func (k *Browser) faceSearch() faceSearch {
	if k.FacesReady != nil && k.FacesReady() {
		return facesReady
	}
	return facesNoModels
}

// tags is the tags a term names, of its kind when it gives one, by ID.
func (t TagKeys) tags(term search.TagTerm) []c.Tag {
	var out []c.Tag
	for _, tag := range t[tagKey(term.Name)] {
		if (term.Type == "" || tag.Type == term.Type) && !slices.ContainsFunc(out, func(x c.Tag) bool { return x.ID == tag.ID }) {
			out = append(out, tag)
		}
	}
	slices.SortFunc(out, func(a, b c.Tag) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// isPersonTerm says a term names the person kind: person:, cosplayer:,
// model:. tag: is any kind, and stays the confirmed tag alone.
func isPersonTerm(term search.TagTerm) bool { return term.Type == c.TagPerson }

// applyPerson puts a person term into the query: as a person, found by
// face too, when one of its tags has the switch on and the models are
// there; else as the tag. A term without a minus is told in the state.
func applyPerson(q *c.Query, term search.TagTerm, tags []c.Tag, faces faceSearch, state *api.SearchState) {
	ids := idsOf(tags)
	how := personFaces(tags, faces)
	switch {
	case how == api.PersonFacesOn && term.Negated:
		q.NoPeople = append(q.NoPeople, ids...)
	case how == api.PersonFacesOn:
		q.People = append(q.People, ids)
	case term.Negated:
		q.NoTags = append(q.NoTags, ids...)
	default:
		q.TagSets = append(q.TagSets, ids)
	}
	if faces == facesNever || term.Negated {
		return
	}
	shown := tags[0]
	if i := slices.IndexFunc(tags, func(t c.Tag) bool { return t.ByFace }); i >= 0 {
		shown = tags[i]
	}
	state.People = append(state.People, api.PersonSearch{Tag: int64(shown.ID), Name: shown.Name, Faces: how})
}

// personFaces is how a person's tags are found: by face, or by the tag
// alone and why.
func personFaces(tags []c.Tag, faces faceSearch) string {
	switch {
	case !slices.ContainsFunc(tags, func(t c.Tag) bool { return t.ByFace }):
		return api.PersonFacesOff
	case faces != facesReady:
		return api.PersonNoModels
	}
	return api.PersonFacesOn
}

func idsOf(tags []c.Tag) []c.TagID {
	out := make([]c.TagID, len(tags))
	for i, t := range tags {
		out[i] = t.ID
	}
	return out
}

// PersonCounts fills, for each person searched by face, how many of the
// found files are tagged and how many by face alone, how many more have a
// Not sure item by face, and how many photos the face models have still
// to read (board 159's strip and banner). found is how many files the
// query matched.
func (k *Browser) PersonCounts(ctx context.Context, q c.Query, found int, state *api.SearchState) error {
	for i := range state.People {
		p := &state.People[i]
		set := slices.IndexFunc(q.People, func(ids []c.TagID) bool { return slices.Contains(ids, c.TagID(p.Tag)) })
		if p.Faces != api.PersonFacesOn || set < 0 {
			continue
		}
		if err := k.countPerson(ctx, q, set, found, p); err != nil {
			return err
		}
	}
	return nil
}

// countPerson counts one person, the query's People[set].
func (k *Browser) countPerson(ctx context.Context, q c.Query, set, found int, p *api.PersonSearch) error {
	ids := q.People[set]
	others := q
	others.Order = nil
	others.People = slices.Delete(slices.Clone(q.People), set, set+1)
	tagged := others
	tagged.TagSets = append(slices.Clone(q.TagSets), ids)
	n, err := k.Lib.QueryIDs(ctx, tagged)
	if err != nil {
		return err
	}
	p.Tagged, p.ByFace = len(n), max(0, found-len(n))
	unsure := others
	unsure.NoPeople = append(slices.Clone(q.NoPeople), ids...)
	unsure.FaceUnsure = ids
	if n, err = k.Lib.QueryIDs(ctx, unsure); err != nil {
		return err
	}
	p.Unsure = len(n)
	if k.FacesLeft != nil {
		p.Looking, err = k.FacesLeft(ctx)
	}
	return err
}

// FacePeople are the tags of each person the text asks for by face, in
// the order typed, without those with a minus: whose rows on screen say
// how they were found (board 159). None while the face models are not
// there.
func (k *Browser) FacePeople(ctx context.Context, text string) ([][]c.TagID, error) {
	p := search.Parse(text)
	faces := k.faceSearch()
	if faces != facesReady || !slices.ContainsFunc(p.Tags, isPersonTerm) {
		return nil, nil
	}
	named, err := k.TagsByKey(ctx)
	if err != nil {
		return nil, err
	}
	var out [][]c.TagID
	for _, term := range p.Tags {
		tags := named.tags(term)
		if isPersonTerm(term) && !term.Negated && len(tags) > 0 && personFaces(tags, faces) == api.PersonFacesOn {
			out = append(out, idsOf(tags))
		}
	}
	return out, nil
}
