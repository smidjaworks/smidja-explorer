package app

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// PrivacyService is api.PrivacyAPI: the never-send rules and the sent
// list (board 106).
type PrivacyService struct{ core *Core }

var _ api.PrivacyAPI = (*PrivacyService)(nil)

func NewPrivacyService(k *Core) *PrivacyService { return &PrivacyService{core: k} }

// NeverSend is the rules, each with the files it covers, and how many
// library files they keep from an assistant.
func (s *PrivacyService) NeverSend() (api.NeverSend, error) {
	k := s.core
	ctx := k.Browse()
	rules, err := k.neverSendRules(ctx)
	if err != nil {
		return api.NeverSend{}, err
	}
	scope, err := k.scope(ctx, false)
	if err != nil {
		return api.NeverSend{}, err
	}
	out := api.NeverSend{Folders: []api.NeverSendFolder{}, Tags: []api.NeverSendTag{}}
	if out.Folders, err = s.folders(ctx, scope, rules.Folders); err != nil {
		return api.NeverSend{}, err
	}
	if out.Tags, err = s.tags(ctx, rules.Tags); err != nil {
		return api.NeverSend{}, err
	}
	out.Files, err = s.kept(ctx, scope)
	return out, err
}

// inLibrary is the query of the library's files an assistant could see
// but for the rules.
func inLibrary(q c.Query) c.Query {
	q.Recursive, q.InLibrary = true, true
	return q
}

// folders are the never-send folders with their files.
func (s *PrivacyService) folders(ctx context.Context, scope *assistantScope, paths []string) ([]api.NeverSendFolder, error) {
	out := []api.NeverSendFolder{}
	hidden := s.core.HiddenPaths(ctx, paths...)
	for _, path := range paths {
		if hidden[path] {
			continue // the rule holds; its folder is not named
		}
		row := api.NeverSendFolder{Path: path, Shown: filepath.FromSlash(scope.shown(path)), Missing: s.core.Gone(ctx, path)}
		if d, err := s.core.Lib.DirByPath(ctx, path); err == nil {
			n, err := s.core.Lib.CountQuery(ctx, inLibrary(c.Query{Dirs: []c.DirID{d.ID}, Nsfw: s.core.Nsfw()}))
			if err != nil {
				return nil, err
			}
			row.Files = n
		}
		out = append(out, row)
	}
	return out, nil
}

// tags are the never-send tags with the files that carry them; a tag
// merged away (the tag that stayed is listed, keepUnsent) or deleted is
// left out.
func (s *PrivacyService) tags(ctx context.Context, ids []c.TagID) ([]api.NeverSendTag, error) {
	vocab, err := s.core.Vocabulary(ctx)
	if err != nil {
		return nil, err
	}
	out := []api.NeverSendTag{}
	for _, id := range ids {
		t, ok := vocab[id]
		if !ok {
			continue
		}
		roots, err := s.core.Lib.LibraryDirs(ctx)
		if err != nil {
			return nil, err
		}
		q := inLibrary(c.Query{Dirs: conv.Map(roots, func(d c.Dir) c.DirID { return d.ID }), AllTags: []c.TagID{id}, Nsfw: s.core.Nsfw()})
		if t.Builtin == c.TagNsfw && !s.core.HidesNsfw() {
			q.AllTags, q.Nsfw = nil, c.NsfwOnly // the files of marked folders are kept too
		}
		files, err := s.core.Lib.CountQuery(ctx, q)
		if err != nil {
			return nil, err
		}
		out = append(out, api.NeverSendTag{Tag: int64(id), Name: t.Name, Kind: string(t.Type), Files: files})
	}
	return out, nil
}

// kept is how many library files the rules keep from an assistant.
func (s *PrivacyService) kept(ctx context.Context, scope *assistantScope) (int, error) {
	all := scope.base
	all.NotUnder, all.NoTags, all.Nsfw = nil, nil, s.core.Nsfw()
	every, err := s.core.Lib.CountQuery(ctx, all)
	if err != nil {
		return 0, err
	}
	seen, err := s.core.Lib.CountQuery(ctx, scope.base)
	return every - seen, err
}

// changeRules changes the never-send rules; the next call of an
// assistant reads them.
func (k *Core) changeRules(ctx context.Context, change func(r *neverSend)) error {
	k.edits.Lock()
	defer k.edits.Unlock()
	r, err := k.neverSendRules(ctx)
	if err != nil {
		return err
	}
	change(&r)
	return k.Put(ctx, keyNeverSend, r)
}

// neverSendFollows has the never-send folders follow one the app renamed or
// moved. Merged into a folder that was there, the rule holds for all of it:
// too much is kept from an assistant rather than too little.
func (k *Core) neverSendFollows(ctx context.Context, w browse.Went) error {
	rules, err := k.neverSendRules(ctx)
	if err != nil {
		return err
	}
	if _, changed := w.Paths(rules.Folders); !changed {
		return nil
	}
	return k.changeRules(ctx, func(r *neverSend) { r.Folders, _ = w.Paths(r.Folders) })
}

// AddNeverSendFolder adds a library folder, or a folder inside one.
func (s *PrivacyService) AddNeverSendFolder(path string) error {
	ctx := context.Background()
	if !filepath.IsAbs(path) {
		return errPathNotFull()
	}
	path = c.CleanDirPath(path)
	if s.core.Importing.LibraryRootOf(ctx, path) == "" {
		return errNotInLibrary(path)
	}
	return s.core.changeRules(ctx, func(r *neverSend) {
		if !slices.ContainsFunc(r.Folders, func(p string) bool { return c.PathKey(p) == c.PathKey(path) }) {
			r.Folders = append(r.Folders, path)
		}
	})
}

// RemoveNeverSendFolder takes a folder off the list.
func (s *PrivacyService) RemoveNeverSendFolder(path string) error {
	return s.core.changeRules(context.Background(), func(r *neverSend) {
		r.Folders = slices.DeleteFunc(r.Folders, func(p string) bool { return c.PathKey(p) == c.PathKey(path) })
	})
}

// AddNeverSendTag adds a tag the library has.
func (s *PrivacyService) AddNeverSendTag(tag int64) error {
	ctx := context.Background()
	t, err := s.core.knownTag(ctx, tag)
	if err != nil {
		return err
	}
	nsfw := t.Builtin == c.TagNsfw
	return s.core.changeRules(ctx, func(r *neverSend) { r.addTag(c.TagID(tag), nsfw) })
}

// addTag puts a tag on the list, once; nsfw says it is the tag NSFW.
func (r *neverSend) addTag(tag c.TagID, nsfw bool) {
	r.NsfwSent = r.NsfwSent && !nsfw
	if !slices.Contains(r.Tags, tag) {
		r.Tags = append(r.Tags, tag)
	}
}

// RemoveNeverSendTag takes a tag off the list.
func (s *PrivacyService) RemoveNeverSendTag(tag int64) error {
	ctx := context.Background()
	nsfw, err := s.core.Lib.NsfwTag(ctx)
	if err != nil {
		return tagError(err)
	}
	return s.core.changeRules(ctx, func(r *neverSend) {
		r.NsfwSent = r.NsfwSent || c.TagID(tag) == nsfw
		r.Tags = slices.DeleteFunc(r.Tags, func(t c.TagID) bool { return t == c.TagID(tag) })
	})
}

// SentSummary is the files sent to each assistant, and given to each
// extension, in the last SentDays (ADR 0072): the assistants first.
func (s *PrivacyService) SentSummary() (api.SentSummary, error) {
	ctx := context.Background()
	since := time.Now().AddDate(0, 0, -api.SentDays)
	sent, err := s.sentHosts(ctx, ProducerMCP, since)
	if err != nil {
		return api.SentSummary{}, err
	}
	given, err := s.sentHosts(ctx, c.ProducerExtension, since)
	hosts := slices.Concat(sent, given)
	return api.SentSummary{Days: api.SentDays, Most: api.SentRequestsMost, Hosts: hosts, Requests: s.core.Sent.Since(since)}, err
}

// sentHosts is one producer's counts per host; an extension's host is its ID.
func (s *PrivacyService) sentHosts(ctx context.Context, producer string, since time.Time) ([]api.SentHost, error) {
	counts, err := s.core.Lib.SentSummary(ctx, producer, since)
	ext := producer == c.ProducerExtension
	return conv.Map(counts, func(n c.SentCount) api.SentHost {
		return api.SentHost{Host: n.Host, Files: n.Files, Extension: ext}
	}), err
}

// sentLines are what assistants were sent of a file, and what extensions
// were given, newest first.
func (k *Core) sentLines(ctx context.Context, file c.FileID) ([]api.SentLine, error) {
	rows, err := k.Lib.SentFor(ctx, file)
	if err != nil {
		return nil, err
	}
	out := []api.SentLine{}
	for _, r := range slices.Backward(rows) {
		if r.Producer == ProducerMCP || r.Producer == c.ProducerExtension {
			out = append(out, api.SentLine{
				Host: r.Host, AtMs: r.At.UnixMilli(), What: splitWhat(r.What), Extension: r.Producer == c.ProducerExtension,
			})
		}
	}
	return out, nil
}

// splitWhat is a sent row's parts: none for an empty one.
func splitWhat(what string) []string {
	if what == "" {
		return []string{}
	}
	return strings.Split(what, ",")
}
