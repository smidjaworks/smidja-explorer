# Tagging: how tags, kinds and other names work today

The owner's report (2026-11-30): artist names show under "Also known as" on a character's tag, such as Shenhe. A file can carry several characters and several artists; Shenhe is drawn by many artists. Being drawn by an artist is not being that artist.

This is the analysis of the code at `5b076b2`. The corrected model is [ADR 0049](adr/0049-tag-identity-aliases-and-relations.md), accepted by the owner on 2026-11-30 and built in phase 4b ([plan](plan.md#phase-4b-tag-identity)); the last section maps each faulty path to the part of the ADR that fixes it. Every flow marked **proved** was run as a throwaway test against the real `merge` package and the real `ReviewService` and `TagService` on `memlib`, then deleted. No owner data was read.

## 1. The model as built

### Tags and kinds

- **A tag** is `contracts.Tag` (`internal/contracts/tags.go:24-32`): ID, kind (`Type`), name, `Parent` (a character's one series), description. The kinds are `character`, `series`, `artist`, `general`, `medium`, `subject` (`tags.go:14-21`). There is no `meta` or `rating` kind: a raw `meta:` tag is read as general (`internal/merge/rules.go:136`), and a tagger's `rating` is never stored (ADR 0047 §3).
- **Names are unique per kind**: `UNIQUE (type, name_key)` (`internal/library/sqlitelib/migrations/20261123000001_init.tx.up.sql:130-137`). So an artist "Shenhe" and a character "Shenhe" can both exist.
- **`PutTag` with a kind and name that already exist returns the existing ID** without an error (`internal/library/sqlitelib/tags.go:28-45`).
- **A character has one series** at most (`Tag.Parent`). `SetKind` clears it when a character stops being one, and clears the characters of a series that stops being one (`internal/app/tagman.go:91-114`). A character in two series (a crossover, a franchise with several games) cannot be expressed.
- **A tag added by hand is General** (`internal/app/tags.go:141-155`, ADR 0034); its kind is changed later in the tag manager.

### Other names (aliases)

- **An alias** is `contracts.Alias{Text, Tag}` (`tags.go:34-39`), stored in `aliases (text PRIMARY KEY, tag_id)` (`init.tx.up.sql:140-143`). It has **no kind of its own, no origin, no site and no date**: nothing says how it was made or whether the owner ever looked at it.
- **Its key** is `tagkey.Alias`: NFKC, lower case, no leading `#`, `_` as a space, one space between words (`internal/tagkey/tagkey.go:17-23`). Hiragana and katakana stay apart; scripts are never folded into each other, so 申鶴, シェンヘ and Shenhe are three keys.
- **An alias text belongs to one tag in the whole library** (the primary key). The app checks the owner first (`internal/app/tagman.go:155-178`, `alias_taken`); the store's own `PutAlias` moves an alias silently (`ON CONFLICT (text) DO UPDATE`, `sqlitelib/tags.go:61-71`).
- **The tag manager shows them as "Also known as"** (`frontend/src/i18n/en.ts:678`, `:706`), with the hint "a file whose sidecar or site has one gets this tag suggested" (`en.ts:708-709`).

### Where names come from

| Source | Code | Kind it states |
|---|---|---|
| Sidecar tags (`.txt`, `.json`, `.yaml`) | `internal/sources/sidecar.go:64-219` | The namespace a key gives: `tag_string_artist` → artist, `tag_string_character`, `tag_string_copyright` (series), `tag_string_general`, `tag_string_meta` (general); a text sidecar's `artist:name` (`internal/merge/evidence.go:229-232`). A plain `tags` list (pixiv, gallery-dl, Twitter hashtags) states **no kind** |
| Sidecar artist field | `sidecar.go:94`, `:114`, `:133-150` | Artist, from the first of `artist`, `author`, `creator`, `user`, `uploader`, `owner`; an object gives its `name`, `nick`, `username` or `account` |
| File name | `internal/sites/sites.json` (pixiv `:12`, Danbooru `:90`, DeviantArt `:155`), `internal/sites/sites.go:127-140` | Danbooru's `drawn_by_<artist>` and DeviantArt's `_by_<artist>` give an artist; Danbooru's tag part is split later against known keys, any kind; Zerochan's one tag has no kind; a pixiv `ID_p0` gives the artwork only, no user |
| Recorded page | `sites.json:59`, `sites.go:199-212` | Twitter/X: the account in the URL as the artist |
| Embedded metadata | `internal/merge/evidence.go:280-302` | XMP/IPTC/EXIF creator → artist; keywords and subjects → no kind |
| Taggers | `internal/merge/models.go:352-393`, `internal/models/catalogue.json:180`, `:234` | PixAI: `character` → character, and each character's series from its labels file (`Label.Series`) at 0.9 of its score; WD: `character`, `copyright` → series; `general` is **not mapped**, so a general label "matches any kind" (`contracts/taggers.go:50-52`) |
| Classifier | `models.go:395-411` | A tag by its ID; no name is looked up |

`sources.Derive` (`internal/sources/derive.go:47-61`) turns these into evidence rows: one `SourceClaim` per producer (site, post, **one** `Artist` string, the Danbooru `Tags`, the Zerochan `Tag`) and the sidecars' raw tags.

### The merge

- **`observations`** (`evidence.go:203-218`) reads sidecar raw tags, source claims (the artist as `kind: artist`, `evidence.go:255-264`), metadata credits and model evidence.
- **`resolve`** (`internal/merge/merge.go:247-274`) looks each key up with `Vocabulary.Lookup` and gives a known tag or a New name. A New name without a stated kind is **General** (`merge.go:269-272`).
- **`Vocabulary.Lookup`** (`internal/merge/vocab.go:77-96`): with a kind, a tag of that kind by name; without, the only tag with the name; **then the alias, whatever the kind asked for** — the comment says so: "An alias is the owner's mapping and holds whatever the kind" (`vocab.go:78-79`, `:91-94`).
- **The Danbooru tag part** is split greedily against every known key, aliases of any kind among them (`vocab.go:98-128`, `Lookup(key, "")` at `:123`).
- **Confidence** is noisy-OR per rank, capped (`merge.go:283-307`, trust table `rules.go:106-123`).
- **Single-valued kinds** are artist and medium (`rules.go:126`). `settleSingle` (`decide.go:382-407`) keeps one artist per file, or makes a conflict of all of them when the runner-up reaches 0.5; `open` (`decide.go:365-380`) drops **every** other artist candidate once one artist is confirmed on the file.
- **Review items**: suggestion (≥ 0.6), unsure (0.3 to 0.6), conflict (single-valued kinds), New name (`decide.go:338-363`, `:409-438`).

### Review, the tag manager, import

- **New name** (board 4; `frontend/src/views/ReviewNames.tsx:53-101`): a name field prefilled with the name as found, a kind picker, "Create the tag", "Same as an existing tag" (a tag field over **every** tag of every kind, `ReviewNames.tsx:90-97`), "Not a tag", Later. Several picked: "Create as their kinds" (`reviewAnswers.ts:112-116`).
- **`ReviewService.MapName`** (`internal/app/review.go:199-209`) adds the key as an alias of any tag; **no kind check**.
- **`ReviewService.create`** (`review.go:236-258`) calls `PutTag`, then adds the key as an alias whenever the typed name's key differs from it (`review.go:252-256`). The API says "a name a tag of that kind has takes that tag" (`internal/api/review.go:180-182`).
- **The tag manager** (boards 32 and 38; `internal/app/tagman.go`): rename, kind, series, aliases, merge, delete, possible duplicates, names from sites, ignored names. **`Merge` checks no kinds** (`tagman.go:195-214`); the store gives `into` the name and aliases of `from` (`sqlitelib/tagman.go:56-78`, `mergeAliases` `:170-183`).
- **Possible duplicates** (`internal/tagalike/alike.go`): names alike, **the same name in two kinds** (always listed, `alike.go:117-131`), and **a tag's name that is another tag's alias** (`alike.go:133-150`). Each pair offers "Merge into …" both ways and "Not the same" (`frontend/src/views/TagManagerPairs.tsx:131-139`).
- **Names from sites** opens Review on New names that came with a site (`internal/app/review.go:97-102`); a name mapped there is "an alias like any other" (ADR 0045 §9).
- **Ignored names** drop a key in every kind (`vocab.go:59-60`, `merge.go:263`).
- **Import** (`internal/app/importvocab.go:117-140`) adds each alias of the export that no tag has here, to the tag of the same kind and name; no kind check beyond that.
- **Search** finds `tag:x` by name or alias, of any kind; `artist:x` filters by the kind of the tag the alias points at (`internal/app/search.go:117-150`).
- **"Identity choices"** (`internal/app/identity.go`, board 36) are about files (a moved file and its old row, ADR 0043), not tags; they play no part here.

## 2. Every path by which a name becomes an alias

| # | Path | Code | Can it tie one entity's name to another's tag? |
|---|---|---|---|
| A1 | Tag manager, "Add a name" | `tagman.go:147-178` | Yes, if the owner types it; no kind or evidence check |
| A2 | Review, "Same as an existing tag" | `review.go:199-209`, `ReviewNames.tsx:90-97` | **Yes**: the picker lists every kind; a name stated as an artist maps onto a character with no question (**proved**) |
| A3 | Review, "Create the tag" with the name changed | `review.go:236-258`, `ReviewNames.tsx:65`, `:76` | **Yes, silently**: when the typed name is an existing tag's, `PutTag` returns that tag and the raw key becomes its alias. Nothing is shown (**proved**: `CreateTags([{key: "xyz", name: "Shenhe", kind: "character"}])` returned the existing Shenhe, no error, and Shenhe gained the alias `xyz`) |
| A4 | Review, "Create the tag" with another kind than the one stated | the same | Yes: a key stated as `artist` becomes the alias of a new character tag |
| A5 | Tag manager, "Merge into" | `tagman.go:195-214`, `sqlitelib/tagman.go:170-183`, `TagManagerPanel.tsx:213` | **Yes**: no kind check; the artist's name becomes the character's alias (**proved**: merging artist `def` into Shenhe gave Shenhe the alias `def`) |
| A6 | Possible duplicates, "Same name, another kind" and "A name is another tag's other name" | `alike.go:117-150`, `TagManagerPairs.tsx:131-136` | **Yes, invited**: the pair is offered for a merge, so a wrong alias produces a "possible duplicate" whose one-click answer makes the wrong alias permanent |
| A7 | Import of an export | `importvocab.go:117-140` | Carries a wrong alias from the other library; no check |
| A8 | Store `PutAlias` upsert | `sqlitelib/tags.go:61-71` | Would move an alias from one tag to another silently; today only the app's check in A1 to A3 and the `taken` set in A7 guard it |
| A9 | Rename of a tag | `tagman.go:73-89` | No alias is made; listed for completeness |

### The flow the owner most likely met (A3, then the merge)

1. A pixiv or Danbooru file of Shenhe by artist `xyz` comes in. The artist claim (sidecar `user`, Danbooru `drawn_by_xyz`, or a `tag_string_artist`) is a New name "xyz", kind Artist, in Review; its files are all Shenhe pictures.
2. The owner looks at the thumbnails — every one shows Shenhe — and types "Shenhe" into the Tag field (perhaps also picking Character), then "Create the tag"; or opens "Same as an existing tag" and picks Shenhe.
3. `PutTag` finds the character Shenhe and returns it; `create` adds `xyz` as its alias (`review.go:252-256`). The New name disappears, which looks like success.
4. From then on, `Lookup("xyz", artist)` finds no artist named xyz and falls through to the alias (`vocab.go:91-94`): **every** file that names xyz as its artist — Raiden Shogun, Ganyu, an original character — gets **Shenhe suggested at 0.8** from a sidecar, 0.7 from a Danbooru name. **Proved**: a Danbooru name `__raiden_shogun_genshin_impact_drawn_by_xyz__<md5>` gave Shenhe as a **suggestion at 0.7** and Raiden Shogun only as an unsure item at 0.5.
5. The artist xyz never becomes a tag, so it is never suggested again, and "Shenhe" shows "Also known as: xyz, abc, …" for each artist the owner answered this way.
6. If the owner confirms those suggestions in bulk, the classifier ([0044](adr/0044-the-classifier-learns-rules-not-models.md)) learns Shenhe from pictures of other characters, and the error spreads to files with no sidecar at all.

### Other places where kind is ignored or wrong

| # | Fault | Code | Flow |
|---|---|---|---|
| K1 | **Alias resolution ignores the kind asked for** | `vocab.go:77-96` | An observation with `kind: artist` resolves to a character through an alias (**proved** for a namespaced `artist:xyz`, a JSON sidecar's artist field, and a Danbooru `drawn_by`) |
| K2 | A bare name takes an alias of any kind | `vocab.go:88-94` | A pixiv tag list's bare `xyz` (the artist's own name, often present) resolves to Shenhe (**proved**) |
| K3 | The Danbooru tag part matches aliases of any kind | `vocab.go:115-128` | A word run equal to a wrong alias adds that tag at 0.5 |
| K4 | A model's unmapped namespace matches any kind | `models.go:378-385`, `catalogue.json:180`, `:234` | A PixAI or WD `general` label resolves through any alias; with correct aliases this is harmless, with wrong ones it spreads them |
| K5 | **Artist is single-valued** | `rules.go:126`, `decide.go:365-407` | A collaboration with two artists is a conflict, and neither artist is suggested (**proved**: two `artist:` raw tags gave the conflict `,13,14,` and no artist suggestion; both characters were suggested). Once one artist is confirmed, the other is never offered again (**proved**) |
| K6 | One artist per claim | `contracts/sourceread.go:30`, `sites.json:90` | Danbooru's `drawn_by_a_and_b` (its spelling for two artists) is one artist named "a and b" |
| K7 | The uploader read as the artist | `sidecar.go:94` | `uploader` and `owner` (Gelbooru's `owner` is the uploader) are in the artist keys; a booru sidecar without an `artist` key names the uploader |
| K8 | A site account read as the artist | `sites.json:59` | The account in a Twitter/X URL is the poster, who may be a repost account, at referrer trust 0.9 |
| K9 | A New name with no stated kind is General, shown as if stated | `merge.go:269-272`, `ReviewNames.tsx:55`, `:60` | Review shows "General" for a pixiv character name the same way as for a Danbooru `tag_string_general`; nothing says it is a guess |
| K10 | A tag added by hand is General | `tags.go:141-155` | An artist typed in the viewer is a General tag; when the artist later comes as a New name the two meet only as "Same name, another kind" (A6), whose offered answer is a merge |
| K11 | Search through an alias of another kind | `search.go:142-150` | `xyz` finds Shenhe's files; `artist:xyz` finds nothing ("unknown tag") |

### Many characters, many artists, and "co-occurs with" against "is the same as"

- **Many characters per file**: yes. Character is not single-valued; two characters on one file are both suggested (**proved**).
- **Many series per file**: yes. **Many series per character**: no (`Tag.Parent`).
- **Many artists per file**: **no** (K5, K6).
- **Is co-occurrence stored or computed as identity anywhere?** Not by code: no table or job links tags by co-occurrence, `tagalike` compares names only, and the look-alike groups ([0047 §7](adr/0047-phase-4-fast-models.md)) are about files. The conflation is in the **workflow**: Review shows a New name with the files it came on, those files share a character, and the only two answers that keep the files' tag are "Same as an existing tag" (an alias) and "Create the tag" with a name that silently becomes one (A2, A3). The screen has no answer for "this is the artist who drew these". The tag manager then shows the result as identity ("Also known as") and Possible duplicates invites a merge on it (A6).

## 3. Where the ADRs and the code differ

| ADR | Says | Code |
|---|---|---|
| [0010](adr/0010-typed-tags-and-character-identification.md) | "An alias table maps other-language names and misspellings to one tag": aliases are other spellings of the same thing | Any name the owner maps; cross-kind accepted and resolved (K1) |
| 0010 | "A character belongs to a series" | One series at most (`Tag.Parent`); no crossovers |
| [0012](adr/0012-evidence-and-merge-pipeline.md), [0045 §1, §2](adr/0045-phase-3-merge-review-and-search.md) | Artist and medium are single-valued | As written, and wrong for collaborations (K5) |
| 0045 §3 | "The key is looked up in the tags' own names (by kind when the namespace gives one…) and in the alias table" | The alias table is consulted whatever the kind, after the name (`vocab.go:91`); the ADR does not say the alias may cross kinds, the code comment does |
| 0045 §4 | "Same as an existing tag" adds an alias | It does, of any kind; and "Create the tag" also adds one when the name exists (A3), which the ADR does not mention |
| [0034](adr/0034-tags-added-by-hand.md) | Merge A into B: A's name and aliases become B's | No kind rule in either |
| 0045 §9 | "Two tags of different kinds with the same name are always listed" as possible duplicates | Listed with "Merge into" as the first answer (A6) |
| [0047 §3](adr/0047-phase-4-fast-models.md) | `general` "any kind with a single match"; "A match through the alias table is the canonical tag" | As written; no rule keeps an alias within its kind |
| [0043](adr/0043-sources-batches-and-file-identity.md) | Sites give "the artist" | One string; Danbooru's multi-artist spelling and booru uploaders not handled (K6, K7) |

## 4. How ADR 0049 fixes each

| Fault | Fix (ADR 0049 section) |
|---|---|
| A2 | `MapName` refuses a name whose kind a source stated when the tag is of another kind (`alias_kind_mismatch`), with "Create as artist" offered; the picker lists the name's kind first and marks the others (§3, §9) |
| A3, A4 | `CreateTags` never takes an existing tag: a taken name is refused with `tag_name_taken`, and Review asks "Another name for Shenhe (character)?" as its own answer; a new tag keeps the raw key as its other name only when it is shown and ticked, and only in the stated kind (§3, §9) |
| A5 | `Merge` refuses two kinds (`tag_merge_kind`); "Change the kind first" is offered (§3) |
| A6 | Pairs of two kinds offer "Not the same" and "Change the kind and merge", never a one-click merge; a cross-kind "alias is a name" pair goes to Other names to check (§7, §10) |
| A7 | Import skips an alias whose tag here is of another kind than in the export, or that is the name of a tag of another kind here, and counts and lists what it skipped (§3, §10) |
| A8 | `PutAlias` refuses an alias another tag has (`ErrAliasTaken`) instead of moving it (§11) |
| K1 to K4 | `Lookup` is by kind family: a stated kind finds names and aliases of that kind only; a bare name finds any kind, and a bare name in two kinds is Not sure for each, never a suggestion; an alias under suspicion never makes a suggestion alone (§5, §8) |
| K5 | Artist is no longer single-valued; only medium is (§8) |
| K6 | `drawn_by_a_and_b` is two artists when both parts are known artist keys (§5) |
| K7, K8 | `uploader` and `owner` are no longer artist keys; each site states the role of its account, Twitter/X's at trust 0.7, and Review names it as the account that posted (§5) |
| K9, K10 | Every New name has a stated or guessed kind, shown as such; the guess has rules and a confidence; the tag field takes a kind prefix (`artist:name`, `person:name`, …) with the keys search takes (§5, §6, §9) |
| K11 | Follows from the repair: once the alias is a separate artist tag, `artist:xyz` finds it (§7) |
| Existing wrong aliases | "This is a different tag" in the tag manager, one undo step; Other names to check, found by the stated kinds of each key across the library; files carrying the tag merged again, confirmed ones asked again (§7) |
| Co-occurrence shown as identity | "Drawn by" (and "Draws", "Cosplayed by", "Appears with") computed from confirmed tags, never stored and never an alias (§4) |
| One series per character | A character's series stored many to many (`character_series`), several proposed from PixAI's map (§4, §11) |
| No kind for a real person on a photo | The kind person, beside artist: who is shown against who made it (§1, §5) |
