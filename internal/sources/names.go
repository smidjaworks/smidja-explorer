package sources

import (
	"strings"

	"reflib/internal/sites"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// The kinds of incoming names (ADR 0049 §5): what each source states, and
// the one guess a read can make on its own, a bare tag that is the file's
// stated artist.

// The fields of an object that name the people of a post. The first
// artist key present wins; uploader and owner are not among them: they are
// whoever uploaded the file to a booru.
var (
	artistKeys = []string{"artist", "author", "creator", "user"}
	personKeys = []string{"cosplayer", "model", "person", "people", "performer"}
	// accountKeys are what gallery-dl's pixiv user object holds beside its
	// name: the account and its number, other names of the same artist.
	accountKeys = []string{"account", "id"}
	// generationKeys mark a sidecar of a generated image, whose model is
	// the model that made it, not a person.
	generationKeys = []string{"prompt", "negative_prompt", "sampler", "steps", "seed", "cfg_scale", "cfgscale"}
)

// namespaceKinds are the namespaces a sidecar's tag may carry that state
// its kind: copyright is a series; cosplayer, model and person a person.
var namespaceKinds = map[string]c.TagType{
	"artist":    c.TagArtist,
	"character": c.TagCharacter,
	"copyright": c.TagSeries,
	"series":    c.TagSeries,
	"general":   c.TagGeneral,
	"meta":      c.TagMeta,
	"cosplayer": c.TagPerson,
	"model":     c.TagPerson,
	"person":    c.TagPerson,
}

// fieldNames are the artists and people an object's fields name.
func fieldNames(obj map[string]any) []c.RawTag {
	out := artistNames(obj)
	generated := isGenerated(obj)
	for _, k := range personKeys {
		if k == "model" && generated {
			continue
		}
		out = append(out, stated(values(obj[k], true), c.TagPerson, c.FromPersonField)...)
	}
	return dedupe(out)
}

// artistNames are the names of the first artist key present: a name, a
// list of names or an object's name. gallery-dl's pixiv user object
// proposes its account and number as other names of its name.
func artistNames(obj map[string]any) []c.RawTag {
	for _, k := range artistKeys {
		names := stated(values(obj[k], false), c.TagArtist, c.FromArtistField)
		if len(names) == 0 {
			continue
		}
		if user, ok := obj[k].(map[string]any); ok && k == "user" {
			names = append(names, accounts(user, names[0].Text)...)
		}
		return names
	}
	return nil
}

// accounts are the account and number of a user object, proposed as other
// names of its name.
func accounts(user map[string]any, of string) []c.RawTag {
	var out []c.RawTag
	for _, k := range accountKeys {
		if t := text(user[k]); t != "" && !strings.EqualFold(t, of) {
			out = append(out, c.RawTag{Text: t, Kind: c.TagArtist, KindSource: c.KindStated, From: c.FromAccount, Of: of})
		}
	}
	return out
}

// isGenerated says whether an object is the record of a generated image:
// it has the generation's settings, or is from Civitai.
func isGenerated(obj map[string]any) bool {
	for _, k := range generationKeys {
		if _, ok := obj[k]; ok {
			return true
		}
	}
	site, ok := sites.Lookup(firstText(obj, siteKeys))
	return ok && site.ID == "civitai"
}

// values is a field's names: a text (split at commas when commas is
// true), a list's texts, or an object's name.
func values(v any, commas bool) []string {
	switch v := v.(type) {
	case []any:
		var out []string
		for _, x := range v {
			out = append(out, values(x, commas)...)
		}
		return out
	case string:
		if commas {
			return nonEmpty(strings.Split(v, ","))
		}
	}
	return nonEmpty([]string{text(v)})
}

// nonEmpty is the texts trimmed, without the empty ones.
func nonEmpty(texts []string) []string {
	var out []string
	for _, t := range texts {
		if t = strings.TrimSpace(t); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// stated makes names of a kind their source states.
func stated(texts []string, kind c.TagType, from c.NameFrom) []c.RawTag {
	out := make([]c.RawTag, 0, len(texts))
	for _, t := range texts {
		out = append(out, c.RawTag{Text: t, Kind: kind, KindSource: c.KindStated, From: from})
	}
	return out
}

// withKinds gives each sidecar tag where it came from and the kind its
// namespace states. A tag with no namespace may carry one in its text, as a
// text sidecar's "artist:name"; an unknown prefix stays part of the text.
func withKinds(tags []c.RawTag) []c.RawTag {
	for i, t := range tags {
		if prefix, rest, ok := strings.Cut(t.Text, ":"); ok && t.Namespace == "" {
			if _, known := namespaceKinds[strings.ToLower(prefix)]; known && strings.TrimSpace(rest) != "" {
				t.Namespace, t.Text = strings.ToLower(prefix), strings.TrimSpace(rest)
			}
		}
		t.From = c.FromSidecarTag
		if kind, ok := namespaceKinds[strings.ToLower(t.Namespace)]; ok {
			t.Kind, t.KindSource = kind, c.KindStated
		}
		tags[i] = t
	}
	return dedupe(tags)
}

// withRole reads a sidecar's field name against the account role of the
// sidecar's site: on a site whose accounts are whoever posted, the artist
// field is a bare account; on one whose accounts are people shown, a
// person. A person field and a sidecar of no known site keep their kind.
// The name's score is the claim's confidence, capped at the site's trust.
func withRole(n c.RawTag, site string, conf float64) c.RawTag {
	if n.From == c.FromPersonField {
		n.Score = score(conf, 0)
		return n
	}
	a := sites.AccountOf(site)
	n.Score = score(conf, a.Trust)
	if site == "" {
		return n
	}
	n.Site = site
	if a.Role == "" {
		n.Kind, n.KindSource, n.From = "", "", c.FromAccount
	} else {
		n.Kind = a.Role
	}
	return n
}

// account is the account a page address names, with its site's role.
func account(site, name string, conf float64) c.RawTag {
	a := sites.AccountOf(site)
	t := c.RawTag{Text: name, From: c.FromAccount, Site: site, Score: score(conf, a.Trust)}
	if a.Role != "" {
		t.Kind, t.KindSource = a.Role, c.KindStated
	}
	return t
}

// score is a confidence capped at a site's trust, 0 for no cap.
func score(conf, trust float64) float32 {
	if trust > 0 && conf > trust {
		conf = trust
	}
	return float32(conf)
}

// nameArtists are the artists a file name's artist part states: two or
// more when it joins known artists with "_and_" (Danbooru's
// drawn_by_a_and_b), else the part whole.
func nameArtists(part string, known map[string]bool, conf float64) []c.RawTag {
	if part == "" {
		return nil
	}
	names := []string{part}
	if !known[tagkey.Alias(part)] {
		if split, ok := knownParts(strings.Split(part, "_and_"), known); ok {
			names = split
		}
	}
	out := stated(names, c.TagArtist, c.FromNameArtist)
	for i := range out {
		out[i].Score = float32(conf)
	}
	return out
}

// knownParts splits parts, joined by "_and_", into known artists, the
// shortest first; ok is false when they cannot all be. An artist whose
// name holds "_and_" is a run of parts.
func knownParts(parts []string, known map[string]bool) ([]string, bool) {
	if len(parts) == 0 {
		return nil, true
	}
	for i := 1; i <= len(parts); i++ {
		head := strings.Join(parts[:i], "_and_")
		if !known[tagkey.Alias(head)] {
			continue
		}
		if rest, ok := knownParts(parts[i:], known); ok {
			return append([]string{head}, rest...), true
		}
	}
	return nil, false
}

// statedArtists are the keys of the artists the claims state.
func statedArtists(claims []claim) map[string]bool {
	out := map[string]bool{}
	for _, cl := range claims {
		for _, n := range cl.Names {
			if n.Kind == c.TagArtist && n.KindSource == c.KindStated {
				out[tagkey.Alias(n.Text)] = true
			}
		}
	}
	return out
}

// sameFileArtist guesses a bare tag that is an artist the file's claims
// state to be that artist (ADR 0049 §5, rule 1): pixiv lists the artist's
// name among the tags.
func sameFileArtist(tags []c.RawTag, artists map[string]bool) []c.RawTag {
	for i, t := range tags {
		if t.Kind == "" && artists[tagkey.Alias(t.Text)] {
			tags[i].Kind, tags[i].KindSource, tags[i].Rule = c.TagArtist, c.KindGuessed, c.RuleSameFileArtist
		}
	}
	return tags
}

// KnownArtists are the keys of the artist tags' names and of their other
// names, as Input.Artists takes them.
func KnownArtists(tags []c.Tag, aliases []c.Alias) map[string]bool {
	out := map[string]bool{}
	artist := map[c.TagID]bool{}
	for _, t := range tags {
		if t.Type == c.TagArtist {
			artist[t.ID] = true
			out[tagkey.Alias(t.Name)] = true
		}
	}
	for _, a := range aliases {
		if artist[a.Tag] {
			out[tagkey.Alias(a.Text)] = true
		}
	}
	return out
}
