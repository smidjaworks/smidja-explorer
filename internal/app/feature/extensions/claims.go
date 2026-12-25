package extensions

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"

	"reflib/internal/extensions"
	"reflib/internal/sites"
	"reflib/internal/sources"

	c "reflib/internal/contracts"
)

// The claims of source.find (step 2.3; docs/design/extensions.md §11),
// and those a files.command's or an action's reply makes: checked when they
// come, kept as the extension's results in one shape (keepResult), read
// by the sources' pass as sources.Extra, and written as the extension's
// evidence for the merge.

// mostClaims is how many claims of one answer are kept.
const mostClaims = 20

// checkClaims are the claims of an answer the app keeps: at most 20, a
// confidence of 0 to 1, addresses on http or https, each naming a site,
// a post, an artist or a name.
func checkClaims(in []extensions.Claim) []extensions.Claim {
	out := []extensions.Claim{}
	for _, cl := range in {
		if len(out) == mostClaims {
			break
		}
		if cl.Confidence < 0 || cl.Confidence > 1 || !webAddress(cl.PostURL) || !webAddress(cl.MediaURL) {
			continue
		}
		cl.Names = slices.DeleteFunc(slices.Clone(cl.Names), func(n extensions.ClaimName) bool { return strings.TrimSpace(n.Name) == "" })
		if cl.Site == "" && cl.PostURL == "" && cl.Artist == "" && len(cl.Names) == 0 {
			continue
		}
		out = append(out, cl)
	}
	return out
}

// keepResult keeps the answer rep of w's hook point (source.find's, or
// the claims of a files.command's or an action's reply) about file: its claims
// checked (checkClaims) and stored as a source.find reply stamped with the
// version of the manifest w goes by, the extension's evidence of
// the file written with its claims at every hook, and the file queued
// for its sources to be read again (readAgain). It gives how many
// claims were kept.
func (x *Extensions) keepResult(ctx context.Context, w *replyWriter, file c.FileID, rep extensions.SourceFindReply) (int, error) {
	rep.Claims = checkClaims(rep.Claims)
	payload, err := json.Marshal(rep)
	if err != nil {
		return 0, err
	}
	res := c.ExtensionResult{File: file, Extension: w.ext.ID, Hook: w.hook, Version: w.m.Version, Payload: payload, At: x.now()}
	if err := x.store.PutExtensionResult(ctx, res); err != nil {
		return 0, err
	}
	extra, err := x.evidenceExtra(ctx, res)
	if err == nil {
		err = x.writeEvidence(ctx, w.ext.ID, file, extra)
	}
	if err != nil {
		return 0, err
	}
	w.reread = append(w.reread, file)
	return len(rep.Claims), nil
}

// keepNothingFound keeps an answer of source.find without a claim, of the
// extension id's version: the file was asked about.
func (x *Extensions) keepNothingFound(ctx context.Context, id, version string, file c.FileID) error {
	payload, err := json.Marshal(extensions.SourceFindReply{Claims: []extensions.Claim{}})
	if err != nil {
		return err
	}
	return x.store.PutExtensionResult(ctx, c.ExtensionResult{
		File: file, Extension: id, Hook: extensions.HookSourceFind, Version: version, Payload: payload, At: x.now(),
	})
}

// claimsHook says whether a result of hook holds claims: source.find's,
// or those of a files.command's or an action's reply (a canvas's write is an
// action's).
func claimsHook(hook string) bool {
	return hook == extensions.HookSourceFind || hook == extensions.HookFilesCommand || hook == extensions.HookAction
}

// evidenceExtra is the result res as the sources weigh it, with the
// claims of its extension's results of the file at the other hooks: the
// extension's one row of evidence of the file holds them all.
func (x *Extensions) evidenceExtra(ctx context.Context, res c.ExtensionResult) (sources.Extra, error) {
	out := extraOf(res)
	all, err := x.store.ExtensionResultsFor(ctx, []c.FileID{res.File})
	if err != nil {
		return out, err
	}
	for _, o := range all[res.File] {
		if o.Extension == res.Extension && o.Hook != res.Hook && claimsHook(o.Hook) {
			out.Claims = append(out.Claims, extraOf(o).Claims...)
		}
	}
	return out, nil
}

// readAgain has the sources of the files whose results w kept read again,
// ctx cancelled or not.
func (x *Extensions) readAgain(ctx context.Context, w *replyWriter) {
	if len(w.reread) > 0 && x.Reread != nil {
		x.Reread(context.WithoutCancel(ctx), slices.Compact(slices.Sorted(slices.Values(w.reread))))
	}
}

// webAddress says whether s is empty or an http or https address.
func webAddress(s string) bool {
	if s == "" {
		return true
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// claimOf is a claim as the sources weigh it: its site one of the site
// list's, else the site of its post's address, else none (the post and the
// artist kept); its names with their roles stated.
func claimOf(cl extensions.Claim) c.SourceClaim {
	out := c.SourceClaim{PostURL: cl.PostURL, MediaURL: cl.MediaURL, Artist: cl.Artist, Confidence: cl.Confidence}
	if site, ok := sites.Lookup(cl.Site); ok {
		out.Site = site.ID
	} else {
		out.Site = sites.OnSite(cl.PostURL)
	}
	if cl.Artist != "" && !slices.ContainsFunc(cl.Names, func(n extensions.ClaimName) bool { return n.Role == "artist" }) {
		cl.Names = append([]extensions.ClaimName{{Name: cl.Artist, Role: "artist"}}, cl.Names...)
	}
	for _, n := range cl.Names {
		out.Names = append(out.Names, nameOf(n, out.Site))
	}
	return out
}

// nameOf is a claim's name: its role a kind stated, a role the app does
// not know a bare name.
func nameOf(n extensions.ClaimName, site string) c.RawTag {
	t := c.RawTag{Text: strings.TrimSpace(n.Name), Site: site}
	switch kind := c.TagType(n.Role); kind {
	case c.TagArtist, c.TagCharacter, c.TagSeries, c.TagPerson, c.TagGeneral:
		t.Kind, t.KindSource, t.Namespace = kind, c.KindStated, n.Role
	}
	return t
}

// resultClaims are the claims a stored result of source.find holds; none
// when it does not read.
func resultClaims(r c.ExtensionResult) []extensions.Claim {
	var rep extensions.SourceFindReply
	if json.Unmarshal(r.Payload, &rep) != nil {
		return nil
	}
	return rep.Claims
}

// extraOf is a result as the sources read it, at the default cap: the
// owner raises no extension's cap yet.
func extraOf(r c.ExtensionResult) sources.Extra {
	claims := resultClaims(r)
	out := sources.Extra{Model: sources.ExtraModel(r.Extension, r.Version)}
	for _, cl := range claims {
		out.Claims = append(out.Claims, claimOf(cl))
	}
	return out
}

// Extra are the extensions' claims of the files, kept as their results of
// source.find, files.command and action, by file: what the sources' pass
// weighs (sources.Reader's Extra), each at the default cap.
func (x *Extensions) Extra(ctx context.Context, files []c.FileID) (map[c.FileID][]sources.Extra, error) {
	results, err := x.store.ExtensionResultsFor(ctx, files)
	if err != nil || len(results) == 0 {
		return nil, err
	}
	out := make(map[c.FileID][]sources.Extra, len(results))
	for file, rs := range results {
		for _, r := range rs {
			if claimsHook(r.Hook) {
				out[file] = append(out[file], extraOf(r))
			}
		}
	}
	return out, nil
}

// SourceVersions are the extensions that serve source.find, each
// "<id>@<version>": folded into the sources' version (sources.Reader's
// Versions), so one added, updated or removed has the files read again.
func (x *Extensions) SourceVersions(ctx context.Context) ([]string, error) {
	rows, err := x.store.Extensions(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range rows {
		if slices.Contains(x.manifestOf(e).Hooks, extensions.HookSourceFind) {
			out = append(out, sources.ExtraModel(e.ID, e.Version))
		}
	}
	return out, nil
}

// writeEvidence replaces the extension id's evidence of file with the one
// row of its result now; none when the result claims nothing.
func (x *Extensions) writeEvidence(ctx context.Context, id string, file c.FileID, extra sources.Extra) error {
	drops, err := x.evidenceDrops(ctx, id, []c.FileID{file})
	if err != nil {
		return err
	}
	var put []c.Evidence
	if ev, ok := sources.ExtraEvidence(file, extra); ok {
		put = append(put, ev)
	}
	if len(put) == 0 && len(drops) == 0 {
		return nil
	}
	return x.store.RewriteEvidence(ctx, put, drops)
}

// dropEvidence deletes the extension id's evidence of the files, of every
// version: its results went.
func (x *Extensions) dropEvidence(ctx context.Context, id string, files []c.FileID) error {
	drops, err := x.evidenceDrops(ctx, id, files)
	if err != nil || len(drops) == 0 {
		return err
	}
	return x.store.RewriteEvidence(ctx, nil, drops)
}

// evidenceDrops are the extension id's evidence rows of the files, of
// every version, as drops.
func (x *Extensions) evidenceDrops(ctx context.Context, id string, files []c.FileID) ([]c.EvidenceDrop, error) {
	byFile, err := x.store.EvidenceOf(ctx, c.ProducerExtension, files)
	if err != nil {
		return nil, err
	}
	var out []c.EvidenceDrop
	for file, rows := range byFile {
		for _, ev := range rows {
			if sources.ExtraOf(ev.Model, id) {
				out = append(out, c.EvidenceDrop{File: file, Producer: c.ProducerExtension, Model: ev.Model})
			}
		}
	}
	return out, nil
}
