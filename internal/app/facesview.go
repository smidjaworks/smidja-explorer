package app

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/tagkey"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The Faces view (ADR 0070 §2, board 151): every face found, by the set
// it is in. The sets are read from the census and the groups the job made
// last (FaceGroups.View); nothing here looks for a face.

// The page of FacesService.Faces.
const (
	facesPageLimit = 200
	facesPageMax   = 500
)

// FacesService is the Faces view's calls.
type FacesService struct{ core *Core }

var _ api.FacesAPI = (*FacesService)(nil)

func NewFacesService(core *Core) *FacesService { return &FacesService{core: core} }

// faceSets is a census and its groups by the set each face is in.
type faceSets struct {
	*facesMade
	// whole is what was made, the files hidden now among it: what an
	// answer for a group writes.
	whole    *facesMade
	inGroup  map[c.FaceRef]c.FaceRef // a face to its group's representative
	inHidden map[c.FaceRef]c.FaceRef // a face to its hidden group's representative
}

// sets reads what the view shows: nil while a face model is missing.
func (k *Core) faceSets(ctx context.Context) (*faceSets, FaceModels, error) {
	m, ok := k.faceModels()
	if !ok || k.FaceGroups == nil {
		return nil, m, nil
	}
	made, err := k.FaceGroups.View(ctx, m)
	if err != nil || made == nil {
		return nil, m, storeError(err, errNotBuilt())
	}
	whole := made
	if made, err = k.shownMade(ctx, made); err != nil {
		return nil, m, storeError(err, errNotBuilt())
	}
	s := &faceSets{facesMade: made, whole: whole, inGroup: membersOf(made.groups), inHidden: membersOf(conv.Map(made.hidden, func(h hiddenGroup) c.FaceGroup { return h.FaceGroup }))}
	return s, m, nil
}

// membersOf maps each face of the groups to its group's representative.
func membersOf(groups []c.FaceGroup) map[c.FaceRef]c.FaceRef {
	out := map[c.FaceRef]c.FaceRef{}
	for _, g := range groups {
		for _, f := range g.Members {
			out[f] = g.Face
		}
	}
	return out
}

// setOf is the set a face is in, and its tag or group.
func (s *faceSets) setOf(ref c.FaceRef) api.FaceSet {
	cen := s.census
	if p, ok := cen.person[ref]; ok {
		return api.FaceSet{Kind: api.FaceSetPerson, Tag: int64(p.Tag)}
	}
	if w, ok := cen.waiting[ref]; ok {
		return api.FaceSet{Kind: api.FaceSetWaiting, Tag: int64(w.Tag)}
	}
	if g, ok := s.inGroup[ref]; ok {
		return api.FaceSet{Kind: api.FaceSetGroup, Group: faceRefDTO(g)}
	}
	if g, ok := s.inHidden[ref]; ok {
		return api.FaceSet{Kind: api.FaceSetHidden, Group: faceRefDTO(g)}
	}
	_, read := cen.vecs[ref]
	_, failed := cen.failed[ref.File]
	switch {
	case read:
		return api.FaceSet{Kind: api.FaceSetLoose}
	case !cen.counts[ref]:
		return api.FaceSet{Kind: api.FaceSetSmall}
	case failed:
		return api.FaceSet{Kind: api.FaceSetFailed}
	}
	return api.FaceSet{Kind: api.FaceSetUnread}
}

// every is each face found, by picture and number.
func (fc *faceCensus) every() []c.FaceRef {
	var out []c.FaceRef
	for _, file := range fc.files {
		for i, f := range fc.found[file].Faces {
			if !f.Declined {
				out = append(out, c.FaceRef{File: file, Face: i + 1})
			}
		}
	}
	return out
}

func faceRefDTO(r c.FaceRef) api.FaceRef { return api.FaceRef{File: int64(r.File), Face: r.Face} }

func faceRefOf(r api.FaceRef) c.FaceRef { return c.FaceRef{File: c.FileID(r.File), Face: r.Face} }

// Overview is the view's heading and its list (board 151).
func (s *FacesService) Overview() (api.FacesOverview, error) {
	ctx := context.Background()
	k := s.core
	out := api.FacesOverview{State: api.FacesViewNoModel, People: []api.FacePerson{}, Groups: []api.FaceGroupRow{}, Hidden: []api.FaceGroupRow{}}
	asked, err := facesLookedFor(ctx, k.Lib)
	if err != nil {
		return out, storeError(err, errNotBuilt())
	}
	out.Asked = asked
	sets, m, err := k.faceSets(ctx)
	if err != nil || sets == nil {
		return out, err
	}
	if err := s.heading(ctx, m, asked, sets, &out); err != nil {
		return out, err
	}
	counts := map[string]int{}
	people := map[int64]*api.FacePerson{}
	for _, ref := range sets.census.every() {
		set := sets.setOf(ref)
		counts[set.Kind]++
		if set.Kind == api.FaceSetPerson || set.Kind == api.FaceSetWaiting {
			countFor(people, set)
		}
	}
	out.Waiting, out.Loose, out.Small = counts[api.FaceSetWaiting], counts[api.FaceSetLoose], counts[api.FaceSetSmall]
	out.Unread, out.Failed = counts[api.FaceSetUnread], counts[api.FaceSetFailed]
	if out.NotFaces, err = k.notFaceCount(ctx, m); err != nil {
		return out, err
	}
	if out.People, err = k.facePeople(ctx, sets, people, func(c.TagID) bool { return true }); err != nil {
		return out, err
	}
	if out.Groups, err = k.faceGroupRows(ctx, sets, sets.groups); err != nil {
		return out, err
	}
	out.Hidden, err = k.faceGroupRows(ctx, sets, conv.Map(sets.hidden, func(h hiddenGroup) c.FaceGroup { return h.FaceGroup }))
	for i, h := range sets.hidden {
		if i < len(out.Hidden) {
			out.Hidden[i].Since = h.since
		}
	}
	return out, err
}

// heading fills the state and the counts of the heading.
func (s *FacesService) heading(ctx context.Context, m FaceModels, asked bool, sets *faceSets, out *api.FacesOverview) error {
	var totals api.FaceScoring
	if err := s.core.faceTotals(ctx, m, asked, &totals); err != nil {
		return storeError(err, errNotBuilt())
	}
	out.Looked, out.Due, out.ToRead = totals.Looked, totals.Due, totals.ToRead
	out.Photos = len(sets.census.files)
	out.Faces = len(sets.census.every())
	switch {
	case out.Faces > 0 && asked:
		out.State = api.FacesViewReady
	case out.Faces > 0:
		out.State = api.FacesViewStopped
	case asked:
		out.State = api.FacesViewLooking
	default:
		out.State = api.FacesViewOff
	}
	return nil
}

// countFor counts a person's face, or one that waits under the person.
func countFor(people map[int64]*api.FacePerson, set api.FaceSet) {
	p, ok := people[set.Tag]
	if !ok {
		p = &api.FacePerson{Tag: set.Tag}
		people[set.Tag] = p
	}
	if set.Kind == api.FaceSetPerson {
		p.Faces++
	} else {
		p.Waiting++
	}
}

// facePeople are the tags with the switch on and those with it off that
// the owner named faces for, those want keeps, by name, each with its
// counts and a face of its own to show: one the owner said is the person
// first, else the first by picture and number.
func (k *Core) facePeople(ctx context.Context, sets *faceSets, counted map[int64]*api.FacePerson, want func(c.TagID) bool) ([]api.FacePerson, error) {
	vocab, err := k.Vocabulary(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	cen := sets.census
	first := map[c.TagID]c.FaceRef{}
	photos := map[c.TagID]map[c.FileID]bool{}
	for ref, p := range cen.person {
		if !want(p.Tag) || !cen.listed(ref) {
			continue
		}
		if had, has := first[p.Tag]; !has || firstOwn(cen, ref, had) {
			first[p.Tag] = ref
		}
		if photos[p.Tag] == nil {
			photos[p.Tag] = map[c.FileID]bool{}
		}
		photos[p.Tag][ref.File] = true
	}
	shown, err := k.shownFaces(ctx, sets, slices.Collect(maps.Values(first)))
	if err != nil {
		return nil, err
	}
	out := []api.FacePerson{}
	for _, tag := range slices.Concat(cen.tags, cen.off) {
		if !want(tag) {
			continue
		}
		p := api.FacePerson{Tag: int64(tag), Name: vocab[tag].Name, ByFace: byFace(vocab[tag]), Photos: len(photos[tag])}
		if n, ok := counted[int64(tag)]; ok {
			p.Faces, p.Waiting = n.Faces, n.Waiting
		}
		if f, ok := shown[first[tag]]; ok {
			p.Face = &f
		}
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b api.FacePerson) int {
		return cmp.Or(cmp.Compare(tagkey.Fold(a.Name), tagkey.Fold(b.Name)), cmp.Compare(a.Tag, b.Tag))
	})
	return out, nil
}

// firstOwn says whether a person's face comes before the one held as the
// face to show: one the owner said first, then by picture and number.
func firstOwn(cen *faceCensus, ref, had c.FaceRef) bool {
	said, hadSaid := cen.person[ref].Said, cen.person[had].Said
	if said != hadSaid {
		return said
	}
	return ref.Compare(had) < 0
}

// listed says whether the face is among those the census found: its
// picture is listed and the face not declined.
func (fc *faceCensus) listed(ref c.FaceRef) bool {
	ff, ok := fc.found[ref.File]
	return ok && ref.Face >= 1 && ref.Face <= len(ff.Faces) && !ff.Faces[ref.Face-1].Declined
}

// People are the rows of the persons of the tags, as Overview lists
// them, and nothing else of the list (FacesAPI.People): what an answer
// changed, read without the heading, the groups and the counts of every
// face. A tag that is no person of the list is left out.
func (s *FacesService) People(tags []int64) ([]api.FacePerson, error) {
	ctx := context.Background()
	sets, _, err := s.core.faceSets(ctx)
	if err != nil || sets == nil {
		return []api.FacePerson{}, err
	}
	want := map[c.TagID]bool{}
	for _, t := range tags {
		want[c.TagID(t)] = true
	}
	keep := func(t c.TagID) bool { return want[t] }
	return s.core.facePeople(ctx, sets, sets.census.countedFor(keep), keep)
}

// countedFor counts the faces of the persons keep keeps, and those that
// wait under each, as Overview counts them: a person's face counts as
// the person's, not as waiting.
func (fc *faceCensus) countedFor(keep func(c.TagID) bool) map[int64]*api.FacePerson {
	out := map[int64]*api.FacePerson{}
	for ref, p := range fc.person {
		if keep(p.Tag) && fc.listed(ref) {
			countFor(out, api.FaceSet{Kind: api.FaceSetPerson, Tag: int64(p.Tag)})
		}
	}
	for ref, w := range fc.waiting {
		if _, named := fc.person[ref]; !named && keep(w.Tag) && fc.listed(ref) {
			countFor(out, api.FaceSet{Kind: api.FaceSetWaiting, Tag: int64(w.Tag)})
		}
	}
	return out
}

// faceGroupRows are the groups, in their order, each with its
// representative.
func (k *Core) faceGroupRows(ctx context.Context, sets *faceSets, groups []c.FaceGroup) ([]api.FaceGroupRow, error) {
	shown, err := k.shownFaces(ctx, sets, conv.Map(groups, func(g c.FaceGroup) c.FaceRef { return g.Face }))
	if err != nil {
		return nil, err
	}
	out := make([]api.FaceGroupRow, 0, len(groups))
	for _, g := range groups {
		photos := map[c.FileID]bool{}
		for _, f := range g.Members {
			photos[f.File] = true
		}
		out = append(out, api.FaceGroupRow{Group: faceRefDTO(g.Face), Faces: g.Size, Photos: len(photos), Face: shown[g.Face]})
	}
	return out, nil
}

// shownFaces are the faces as the view shows them, those whose picture is
// still in the library.
func (k *Core) shownFaces(ctx context.Context, sets *faceSets, refs []c.FaceRef) (map[c.FaceRef]api.ShownFace, error) {
	files := slices.Compact(slices.Sorted(slices.Values(conv.Map(refs, func(r c.FaceRef) c.FileID { return r.File }))))
	rows, err := k.Rows(ctx, files)
	if err != nil {
		return nil, err
	}
	byID := keyed(rows, func(r api.FileRow) int64 { return r.ID })
	out := map[c.FaceRef]api.ShownFace{}
	cen := sets.census
	own := cen.ownFaces()
	for _, ref := range refs {
		row, ok := byID[int64(ref.File)]
		box, found := cen.box(ref)
		if !ok || !found {
			continue
		}
		ff := cen.found[ref.File]
		f := api.ShownFace{File: row, Number: ref.Face, Box: api.FaceBox(box), Width: ff.Width, Height: ff.Height, Drawn: ff.Faces[ref.Face-1].Drawn}
		if p, named := cen.person[ref]; named {
			f.Tag, f.Said = int64(p.Tag), p.Said
		}
		if w, waits := cen.waiting[ref]; waits {
			f.Tag, f.Score, f.Sure, f.Like = int64(w.Tag), w.Score, w.Sure, own.likeOwn(ref, w.Tag)
		}
		f.Reason = cen.failed[ref.File]
		out[ref] = f
	}
	return out, nil
}

// Faces is a page of a set's faces (FacesPage).
func (s *FacesService) Faces(set api.FaceSet, offset, limit int) (api.FacesPage, error) {
	ctx := context.Background()
	if set.Kind == api.FaceSetNotFace {
		return s.core.notFacesPage(ctx, offset, limit)
	}
	out := api.FacesPage{Faces: []api.ShownFace{}}
	sets, _, err := s.core.faceSets(ctx)
	if err != nil || sets == nil {
		return out, err
	}
	refs := sets.inSet(set)
	out.Total = len(refs)
	page := conv.Window(refs, max(offset, 0), pageLimit(limit, facesPageLimit, facesPageMax))
	shown, err := s.core.shownFaces(ctx, sets, page)
	if err != nil {
		return out, err
	}
	for _, ref := range page {
		if f, ok := shown[ref]; ok {
			out.Faces = append(out.Faces, f)
		}
	}
	return out, nil
}

// inSet are the faces of a set in the view's order: those that wait
// under a person (or under every person, Tag 0), by person and the surest
// first; a person's confirmed faces, a group's and the others' by picture
// and number. A person's suggested and confirmed faces are two sets, each
// with its own count and pages (board 163).
func (s *faceSets) inSet(set api.FaceSet) []c.FaceRef {
	var out []c.FaceRef
	for _, ref := range s.census.every() {
		of := s.setOf(ref)
		waits := set.Kind == api.FaceSetWaiting && of.Kind == api.FaceSetWaiting && (set.Tag == 0 || of.Tag == set.Tag)
		if waits || set.Kind != api.FaceSetWaiting && of == set {
			out = append(out, ref)
		}
	}
	if set.Kind == api.FaceSetWaiting {
		w := s.census.waiting
		slices.SortStableFunc(out, func(a, b c.FaceRef) int {
			return cmp.Or(cmp.Compare(w[a].Tag, w[b].Tag), cmp.Compare(w[b].Score, w[a].Score))
		})
	}
	return out
}

// ownFaces are the people's faces read, widened once for a page of faces
// and let go with it: the census holds them at half precision.
type ownFaces struct {
	fc    *faceCensus
	byTag map[c.TagID][][]float32
	buf   []float32
}

// ownFaces widens the people's faces as a page asks for them.
func (fc *faceCensus) ownFaces() *ownFaces {
	return &ownFaces{fc: fc, byTag: map[c.TagID][][]float32{}}
}

// of are the person's faces read, as float32 numbers.
func (o *ownFaces) of(tag c.TagID) [][]float32 {
	if vecs, ok := o.byTag[tag]; ok {
		return vecs
	}
	vecs := [][]float32{}
	for other, p := range o.fc.person {
		if h, read := o.fc.vecs[other]; p.Tag == tag && read {
			vecs = append(vecs, vectors.WidenAll(h))
		}
	}
	o.byTag[tag] = vecs
	return vecs
}

// likeOwn is how many of the person's confirmed faces read the face is
// as alike as two faces of one group: at the recogniser's cut or more.
func (o *ownFaces) likeOwn(ref c.FaceRef, tag c.TagID) int {
	h, ok := o.fc.vecs[ref]
	if !ok || o.fc.cut <= 0 {
		return 0
	}
	o.buf = widen(o.buf, h)
	n := 0
	for _, v := range o.of(tag) {
		if vectors.Dot32(o.buf, v) >= o.fc.cut {
			n++
		}
	}
	return n
}

// SetOf is the set a face is in: what All faces in the viewer opens the
// view on.
func (s *FacesService) SetOf(face api.FaceRef) (api.FaceSet, error) {
	sets, _, err := s.core.faceSets(context.Background())
	if err != nil {
		return api.FaceSet{}, err
	}
	if sets == nil {
		return api.FaceSet{}, errNoFaceModels()
	}
	ref := faceRefOf(face)
	if !sets.census.has(ref) {
		return api.FaceSet{}, errFaceGone()
	}
	return sets.setOf(ref), nil
}

// Found is how many faces the view's sets hold now (FacesAPI.Found): as
// the groups were last made, so it moves when faces.changed is sent.
func (s *FacesService) Found() (int, error) {
	sets, _, err := s.core.faceSets(context.Background())
	if err != nil || sets == nil {
		return 0, err
	}
	return len(sets.census.every()), nil
}
