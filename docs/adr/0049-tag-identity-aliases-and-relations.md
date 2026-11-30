# 0049: Tag identity, other names and relations

Status: Proposed

## Context

The owner: "Some images can have multiple tags, sometimes the tag is the name of a character, sometimes the name of the artist who drew it… so showing also known as author name with character doesn't make sense. For example the Shenhe character can have multiple artists, as multiple artists drew her."

The analysis is [tagging-analysis.md](../tagging-analysis.md). In short:

- An other name (alias, "Also known as") is any text the owner mapped to any tag; nothing keeps it within one kind or one entity. Review makes one **silently** when "Create the tag" is given an existing tag's name (`internal/app/review.go:252-256`), and "Same as an existing tag" and the tag manager's merge accept two kinds.
- The merge then resolves an artist, stated as an artist by its source, to a character through that alias, whatever the kind asked for (`internal/merge/vocab.go:91-94`): every picture by that artist gets the character suggested, at 0.7 to 0.8.
- Artist is single-valued (`internal/merge/rules.go:126`): a collaboration is a conflict, and a second artist is never offered once one is confirmed.
- Review has no answer for "this name is the artist who drew these files", so co-occurrence ends up stored as identity.

This ADR corrects the model. It changes [0010](0010-typed-tags-and-character-identification.md), [0034](0034-tags-added-by-hand.md), [0045](0045-phase-3-merge-review-and-search.md) §1 to §4 and §9, and [0047](0047-phase-4-fast-models.md) §3 where they speak of aliases, single-valued kinds and merging tags; once accepted those ADRs are edited in place to match.

## Decision

### 1. A tag names one thing of one kind

A tag is one entity, of one kind, with one name to show, other names for the same entity, and relations to other tags. The kinds fall in two families.

**Identity kinds**: each tag is a particular named thing; two of them are never the same thing because they co-occur.

| Kind | A tag is | On a file | Examples |
|---|---|---|---|
| Character | A fictional (or mascot) person or creature | Any number | Shenhe; Raiden Shogun; Hatsune Miku; an original character the owner names |
| Series | A work or franchise (Danbooru's *copyright*) | Any number | Genshin Impact; Vocaloid; Fate/Grand Order |
| Artist | A person or circle who **made** the image: illustrator, photographer, 3D artist | Any number (collaborations, a circle and its member) | `xyz` on pixiv; a photographer on a cosplay photo |

**Descriptive kinds**: what the image shows or is; the same word can be stated by different sources as any of them.

| Kind | A tag is | On a file | Examples |
|---|---|---|---|
| General | Something visible | Any number | long hair; snow; spear; smile |
| Subject | What the image is about (ADR 0013) | Any number | cosplay; portrait; landscape |
| Medium | What the image is (ADR 0013) | **One** | photo; illustration; sketch; 3D render |
| Meta | About the file, not its content (open question 5) | Any number | official art; comic; scan; AI-generated |

**Rating** is not a tag ([0047 §3](0047-phase-4-fast-models.md)); it stays out.

**Names are unique per kind**, as now (`UNIQUE (type, name_key)`): an artist "Shenhe" and the character Shenhe are two tags, and nothing joins them.

### 2. The owner's world, worked through

- **Shenhe**: one character tag, series Genshin Impact. Other names: `shenhe (genshin impact)` (Danbooru), 申鶴 (pixiv, Japanese and Chinese), シェンヘ (katakana), `shenhe_genshin` (a typo the owner meets). **No artist is an other name of Shenhe.** The tag manager shows, computed: "Drawn by: xyz 34 files, abc 12, def 9, …".
- **One image, two characters, one artist, several general tags**: `__shenhe_ganyu_(genshin_impact)_genshin_impact_drawn_by_xyz__<md5>.png` with a Danbooru JSON sidecar. Characters Shenhe and Ganyu (both suggested), series Genshin Impact, artist xyz, general tags from `tag_string_general` and the taggers. Nothing is a conflict.
- **A collaboration**: two `tag_string_artist` entries, or `drawn_by_a_and_b` with `a` and `b` both known artists: two artists, both suggested.
- **A cosplay photo**: medium photo, subject cosplay, character Shenhe (the character portrayed), series Genshin Impact, artist the photographer (EXIF creator). The cosplayer is a person who did not make the image; until open question 4 is answered they are an artist tag if the owner wants them searchable.
- **The same artist on three sites**: pixiv user name `xyz`, pixiv account `xyz_art`, Twitter handle `xyz_draws`: **other names of the one artist tag**, all artist-stated, same entity.

### 3. Other names: the same entity, of the same kind, never made silently

- **An other name names the same entity as its tag**: another language, script or romanisation (申鶴, シェンヘ, Shenhe), a site's spelling (`shenhe_(genshin_impact)`), an account or handle of the same artist, a misspelling. It is **never** a name of something that co-occurs with the tag: an artist, a series, a costume.
- **It has the kind of its tag.** A name whose kind a source **stated** (§5) becomes an other name only of a tag of that kind, or of the same family for the descriptive kinds (a booru `general` name may be the other name of the owner's subject "cosplay").
- **Only the owner makes one, and always by an answer that says so.** The paths:

| Path | Rule |
|---|---|
| Tag manager, "Add a name" | As now; refused when the text is the name of a tag of another kind (`alias_is_tag`, "That is the name of the artist xyz"), or when the library's sources state the text as another kind on files (`alias_kind_stated`, with the count: "Named as an artist on 34 files"); "Add it anyway" is the explicit override for the second |
| Review, "Another name for…" (was "Same as an existing tag") | Refused when the name's kind is stated and differs (`alias_kind_mismatch`), with the answers "Create xyz as an artist" and "Not a tag"; a guessed kind is no obstacle, but the panel says "xyz becomes another name of Shenhe (character)" before the button |
| Review, "Create the tag" | **Never takes an existing tag.** A name a tag of that kind has is refused (`tag_name_taken`, naming it); the panel shows this before the click, the button turning into "Another name for Shenhe?" as its own answer. A new tag keeps the raw key as its other name only when the key differs, the kind is the stated one or a guess, and the line "Keep “shenhe (genshin impact)” as another name" is ticked (ticked by default only then) |
| Tag manager, Merge | Only two tags of one kind (`tag_merge_kind`); "Change the kind first" is offered. A merge stays the one place where a tag's name becomes another's other name |
| Import | An alias of the export goes on only when its tag here has the export's kind and the text is no tag's name in another kind here; the import's summary counts the others as skipped |

- **Romanisations and scripts**: kept as other names; `tagkey` never folds one script into another (hiragana and katakana stay apart). The owner maps each once; the most common come through pixiv's translated tags.
- **Pixiv's translated tags**: a pixiv sidecar that gives a tag with its translation (gallery-dl's `tags` as objects `{name, translated_name}`, or `translated-tags`) gives both as bare names (§5), linked as a pair. When the owner answers one of them in Review, the other is offered on the same panel: "申鶴 came with it on 41 files: another name for Shenhe too?" One click, shown, never silent.
- **Where an other name came from** is kept with it (§10): typed in the tag manager, answered in Review, kept by a merge, imported, made before this ADR. The tag manager shows it, and the check of §6 uses it.

### 4. Relations are computed, not other names

- **Character → series** stays stored (`Tag.Parent`): it is a fact of the fiction the owner sets once, used to propose the series with the character, and it does not change with the files. One series per character for now (open question 2).
- **Every other relation is derived** from the files' confirmed tags, at the moment it is shown, and never stored:
  - a character's or series' **Drawn by**: the artists confirmed on the files that have it confirmed, most files first ("Drawn by: xyz 34, abc 12, def 9, and 14 more");
  - an artist's **Draws**: the characters, and the series, on their files;
  - a character's **Appears with**: other characters on the same files.
- **Why nothing more is stored**: co-occurrence changes with every confirmation, so a stored copy would go stale and need its own upkeep and undo; it is one indexed self-join of `file_tags` (`file_tags_tag (tag_id, state)` exists) over at most a few thousand rows for one tag; and storing it as a link would invite treating it as identity again.
- A relation row opens the files with both tags (the search line `character:"Shenhe" artist:xyz`).

### 5. The kind of an incoming name

Every name the merge reads has a kind that is **stated** by its source, or **guessed**, with the reason.

| Source | Kind | Stated or guessed |
|---|---|---|
| Sidecar tag with a namespace (`tag_string_artist`, `artist:`, `character`, `copyright`, `general`, `meta`) | That kind | Stated |
| Sidecar `artist`, `author`, `creator`, `user` field (gallery-dl's pixiv `user` object: `name`, and `account` and `id` as its other names proposed with it) | Artist | Stated; `uploader` and `owner` are **no longer read** as the artist (they are the person who uploaded to a booru) |
| Danbooru name `drawn_by_<artist>` | Artist; `a_and_b` is two artists when both are known artist keys, else one name | Stated |
| DeviantArt name `_by_<artist>` | Artist | Stated |
| Twitter/X page account | Artist, shown in Review as "the account that posted it" | Stated, at trust 0.7 (open question 9) |
| XMP/IPTC/EXIF creator | Artist | Stated |
| Tagger namespaces in the catalogue (`character`, `copyright`) and PixAI's series map | That kind | Stated; a namespace the catalogue does not map stays bare |
| Pixiv and other plain tag lists, XMP subjects, IPTC keywords, a Zerochan name, a Danbooru name's tag part | None | Bare: guessed below |

**Guessing a bare name**, in this order, the first rule that holds:

1. Its key is an artist stated on the **same file** (pixiv lists the artist's name among the tags): artist, 0.9.
2. Its key is known in one kind only, by name or other name: that kind, 0.8.
3. Sources elsewhere in the library state the key as one kind on at least 3 files (the name census of §10): that kind, 0.7.
4. It has the form `name (series)` and `series` is a known series key: character, with that series proposed, 0.7.
5. A tagger has it as a label of a kind: that kind, 0.6.
6. Otherwise general, 0.3.

A guess decides only what Review proposes; Review shows it as a guess ("Character — a guess: Shenhe (Genshin Impact) has a series in brackets"), never as stated.

### 6. Repairing other names that are wrong

Nothing made before this ADR is deleted or changed without the owner. Three parts:

- **"This is a different tag"**, on each other name in the tag manager (a menu on its chip). A small dialog: the name (the other name as spelled), the kind (preset to the kind the sources state most, else Artist), "Make it a separate tag". In **one undo step**:
  1. the other name comes off the tag;
  2. a tag of that kind and name is made, or found if the library has it; when its name's key differs from the text, the text becomes its other name;
  3. every file that carries the old tag in any state is due for the merge, at the front ([0045 §6](0045-phase-3-merge-review-and-search.md)): suggestions that came through the other name go, and the new tag is suggested where its evidence says so;
  4. where the old tag is **confirmed** and the merge with the old vocabulary gave it a candidate that the new vocabulary does not (`merge.Lost`, §7), a review item **Check again** is written: "Shenhe was confirmed while xyz was its other name". Keep, or Take off; grouped by tag, nothing ticked first. The owner's confirmation is never taken back without asking.
- **Other names to check**: a row under the tag manager's "Needs attention", with a count. An other name is listed when:
  - sources state its text as another kind on library files (`stated_kind`: "Named as an artist on 34 files"), from the name census;
  - its text is the name of a tag of another kind (`other_kind_name`);
  - its text is a site account or author the sources recorded (`site_account`, `sources.author`);
  - it was made before this ADR and its tag is a character or series while the census states it as an artist (`legacy`).

  Each row: the other name, its tag and kind, the reason with its count, "This is a different tag" (the dialog above, its kind preset), and **"It is the same"**, which keeps the answer with the other name (`checked_at`) so it is not listed again until the reason's count doubles. Both are one undo step.
- **While an other name is listed**, it is under suspicion: what it resolves can be Not sure but never a suggestion (§7). So the wrong suggestions stop as soon as this ships, before the owner answers anything.

No migration rewrites the vocabulary. The new merge rules have a new version, so every library file is merged again in the background ([0045 §6](0045-phase-3-merge-review-and-search.md)); the census runs once over the evidence to fill the stated kinds.

### 7. The merge

- **`Vocabulary.Lookup` by kind family**: an observation with a stated identity kind finds a tag of that kind by name, then an other name whose tag is of that kind; nothing else. A stated descriptive kind finds the descriptive kinds the same way, its own kind first. A bare name finds the one tag of its name in any kind, else the other name in any kind. A stated name that finds nothing is a New name **of the stated kind**, even when another kind has that name or other name.
- **A bare name in two kinds** (a tag or other name in each) gives each at most Not sure: its piece is capped under the suggestion threshold (`Suggest − 0.01`), so the owner sees both and nothing is put on alone.
- **A bare name equal to the file's stated artist** is read as that artist (§5 rule 1) and is not proposed again as a general name.
- **An other name under suspicion** (§6) gives at most Not sure in the same way, until the owner answers.
- **Single-valued kinds: medium only.** Artist, character and series take any number. The conflict item remains for medium; the 0045 example "alpha or beta" becomes two artist suggestions. `open` drops other candidates of a kind only for medium.
- **The Danbooru tag part** is split as now, against every key; a known artist key in it is left out (the artist part of the name says who drew it).
- **New names carry their kind source**: `ReviewItem.KindSource` (`stated`, `guessed`) and the reason code of the guess.
- **`merge.Lost(evidence, before, after, rules)`**: the tags a file's evidence gave with one vocabulary and not with another, for §6.
- **Trust** stays as in 0045 and 0047, except the account in a page address (0.7, open question 9). `merge.Version` goes to `2`.

### 8. Review (board 4)

The **New name** panel:

- **Heading**: the name as found, its files, and where it came from in words: "the artist field of a pixiv sidecar", "a pixiv tag", "Danbooru's artist part of the name".
- **Kind line**: "Artist — stated by the sidecar" or "Character — a guess: …", with the kind picker beside it. Changing a stated kind shows "The sidecar says artist" under the picker.
- **Three answers, each saying what it does**:
  - "Create the tag" with the name and kind fields. When the name is a tag of that kind already, the button becomes **"Another name for Shenhe (character)?"**; nothing is created. Under the fields, ticked as §3 says: "Keep “shenhe (genshin impact)” as another name".
  - **"Another name for…"**: a tag field that lists tags of the name's kind first, the other kinds under a divider marked with their kind; picking one of another kind when the kind is stated shows the refusal inline with "Create xyz as an artist" and "Not a tag".
  - "Not a tag"; Later.
- For an **artist** name, the panel shows the characters its files carry ("Its files show Shenhe 30, Ganyu 4"): context for the owner, and the reason the alias answer was tempting before.
- **Check again** is a new group kind beside Suggested, Not sure, Conflicts and New names.
- Conflicts list only medium.

### 9. Tag manager (boards 32 and 38), viewer (boards 24, 26 and 39), others

- **The tag's panel**: "Other names" (was "Also known as"), each a chip with where it came from in its tooltip, a mark when it is under suspicion, and a menu: Remove, "This is a different tag…". Below, the **relations**, computed: for a character "Drawn by" and "Appears with", for a series "Characters" and "Drawn by", for an artist "Draws"; five rows each, then "and N more"; a row opens its files.
- **The list's column** "Also known as" becomes "Other names".
- **Needs attention** gains "Other names to check" (§6).
- **Possible duplicates**: a pair of two kinds offers "Not the same" first and "Change the kind and merge" (one undo step), never a plain merge; a pair "a name is another tag's other name" across kinds is not a duplicate but goes to Other names to check.
- **Merge into another tag**: the target field lists only tags of the same kind.
- **Viewer** (boards 24, 26): the file's tags grouped by kind in the identity order: Characters, Series, Artists, then the descriptive kinds; the tag field takes a kind prefix (`artist:xyz`, as search does) for a new tag; without one the tag is General as now.
- **Viewer suggestions** (board 39): grouped the same way; "Same as an existing tag" there opens Review's panel as now, with its new rules.
- **Import summary** (board 43): one more count, "other names skipped".
- **Design system**: a chip with a warning mark and a menu, and a "relation list" (a name and a count per row, "and N more") are added to Atelier Paper first if the system lacks them.

Every board is drawn and agreed with the owner before UI code ([design rules](../../AGENTS.md)).

### 10. API, store and schema

**API** (`internal/api`, all codes and data, no sentences):

| Call | Change |
|---|---|
| `ReviewAPI.CreateTags([]NewTagDTO)` | `NewTagDTO.KeepKey bool`; a taken name is refused with `tag_name_taken`; never takes an existing tag |
| `ReviewAPI.MapName(key, tag)` | Refuses `alias_kind_mismatch` (values: key, stated kind, tag, its kind) |
| `ReviewAPI.Groups` / `ReviewGroup` | `kindSource`, `kindReason`, `from` (where the name came from), `pair` (the translated name it came with); the group kind `recheck` |
| `ReviewAPI.Recheck(files, tag, keep bool)` | Answers Check again |
| `TagAPI.AddAlias(tag, alias, anyway bool)` | Refusals `alias_is_tag`, `alias_kind_stated`; `anyway` overrides the second only |
| `TagAPI.Merge(from, into)` | Refuses `tag_merge_kind` |
| `TagAPI.SplitAlias(tag, alias, kind, name) (TagDTO, error)` | "This is a different tag" |
| `TagAPI.AliasesToCheck() ([]AliasCheckDTO, error)` | Text, tag, reason code, count |
| `TagAPI.KeepAlias(tag, alias)` | "It is the same" |
| `TagAPI.Related(tag) ([]RelationDTO, error)` | Per kind of the other tags: tag ID and files, the most first, at most 50 per kind |
| `TagDTO.Aliases` | Becomes `[]AliasDTO{text, origin, suspect}` |

**Store** (`contracts.Library`; each in `sqlitelib` and `memlib` with a shared test in `libtest`, as the rules require):

- `PutAlias` refuses an alias another tag has (`ErrAliasTaken`) instead of moving it; takes the origin and site.
- `CheckAlias(step, text)`; `Related(tag) ([]TagCooccurrence, error)`; `FilesWithTag(tag, states)` if no existing call serves.
- `PutNameKinds` / `NameKinds(keys)`: the name census's stated kinds per key.
- `SplitAlias` is app code over existing store calls inside one step.

**Schema** (`library.db`, one new up and down pair, `internal/library/sqlitelib/migrations/<date>_tag_identity.tx.{up,down}.sql`):

```sql
ALTER TABLE aliases ADD COLUMN origin     TEXT    NOT NULL DEFAULT '';  -- '' before 0049, manual, review, merge, import, split
ALTER TABLE aliases ADD COLUMN site       TEXT    NOT NULL DEFAULT '';  -- a site ID when it came from one
ALTER TABLE aliases ADD COLUMN checked_at INTEGER NOT NULL DEFAULT 0;   -- "It is the same", Unix ns
ALTER TABLE review_items ADD COLUMN kind_source TEXT NOT NULL DEFAULT ''; -- stated, guessed
CREATE TABLE name_kinds (
    key   TEXT    NOT NULL,  -- tagkey.Alias
    kind  TEXT    NOT NULL,  -- a kind a source stated
    files INTEGER NOT NULL,
    PRIMARY KEY (key, kind)
) STRICT, WITHOUT ROWID;
```

The down script drops the table and the columns. The undo log's table list (`sqlitelib/undotables.go:46`) gains the aliases' new columns. `review_items.kind` is text already: `recheck` needs no change. `thumbs.db` and `vectors.db` are untouched.

**The census** ([0047 §3](0047-phase-4-fast-models.md), `internal/app/census.go`) also counts, per key, the files on which a source states a kind (namespaced sidecar tags, artist claims, creators, tagger namespaces), into `name_kinds`. It already streams the evidence; this adds one map. `sources.readerVersion` goes to `3` for the artist keys and the `_and_` split.

### 11. Tests

- **Merge golden cases** (`internal/merge`, run twice for determinism):
  - **Shenhe drawn by five artists**: five files, each `character:shenhe` and a different `artist:` → on each file Shenhe and its own artist suggested; the vocabulary is unchanged (the merge never writes one), and at app level, after all are confirmed, `Aliases` of Shenhe is empty and `Related(Shenhe)` lists the five artists with their counts.
  - A collaboration: two `artist:` tags → two suggestions, no conflict; with one confirmed, the other is still suggested.
  - The old wrong alias `xyz → Shenhe`: `artist:xyz`, a JSON artist field and `drawn_by_xyz` give no Shenhe candidate and a New name artist xyz, stated.
  - A bare `xyz` on a file whose artist claim is xyz → artist; a bare name in two kinds → Not sure for each, no suggestion; an alias under suspicion → Not sure.
  - `general:cosplay` finds the subject "cosplay"; medium still a conflict; `drawn_by_a_and_b` with both known → two artists, with one unknown → one name.
  - `merge.Lost` before and after a split.
- **App** (`internal/app`): `CreateTags` onto a taken name refuses and adds no alias; `MapName` of a stated artist onto a character refuses; `Merge` of two kinds refuses; `SplitAlias` is one undo step that brings back the alias and removes the new tag; Check again written only for confirmed tags that lost their support; `KeepAlias` takes a row out of Other names to check; import skips a cross-kind alias.
- **Store parity** (`libtest`): `PutAlias` refusal, origin and `checked_at` round trip, `Related` counts only confirmed tags on library files, `NameKinds`; the undo test table gains `tag.split` and `tag.keepAlias`. `dbtest` runs the migration up and down.
- **`internal/sources`**: `uploader`/`owner` not read as the artist; gallery-dl pixiv `user` gives the name and proposes the account; translated tag pairs.
- **`tagalike`**: pairs of two kinds keep their reason; the UI test checks no merge button is first.
- **UI** (Vitest): the New name panel's kind line, the button turning into "Another name for…", the refusal with its two answers; the alias chip menu and the split dialog; the relation list.

## Alternatives considered

- **Keep cross-kind aliases and add a warning only**: the merge would still resolve stated artists to characters; the error is structural, not a matter of display.
- **Store co-occurrence as relations** (a `tag_relations` table updated on each confirmation): stale, its own undo, and one query computes it on demand.
- **Delete the suspicious aliases in a migration**: loses the owner's correct answers (a Danbooru spelling is a legitimate other name) and cannot tell the two apart without the stated kinds; the check list and suspicion cap stop the harm without deleting anything.
- **Aliases unique per kind** (`PRIMARY KEY (kind, text)`): more exact, but a table rebuild, the kind kept in step on every change of a tag's kind, and the same text naming two things is rare; open question 1.
- **A language model or a network lookup to tell artists from characters**: no reverse lookup ([0032](0032-no-reverse-lookup.md)); the sources already state the kind in most cases.

## Consequences

- Wrong suggestions stop with the new merge version, before the owner answers anything; the repair is the owner's, one other name at a time or from the check list.
- Review asks one more explicit question where it used to act silently; "Create the tag" can no longer reach an existing tag.
- Collaborations work; the conflict item is for medium only.
- The tag manager shows where each other name came from and what a tag co-occurs with, which makes "Drawn by" a first-class view rather than a misuse of other names.
- 0010, 0012, 0034, 0045 and 0047 are edited in place once this is accepted; `docs/plan.md`, `docs/phases.md` and the diagrams follow with the code.

## Open questions for the owner

| # | Question | Recommendation |
|---|---|---|
| 1 | Should one text be allowed as an other name in two kinds (an artist and a character both called 申鶴)? | **No, for now**: keep one owner per text; the refusal names the other tag. Revisit if it happens |
| 2 | Can a character belong to several series (crossovers; Fate/stay night and Fate/Grand Order)? | **One stored series for now**; the derived relations show the others. A table of several parents later if the owner needs it |
| 3 | Should any relation besides character → series be stored? | **No**: all derived (§4) |
| 4 | The cosplayer on a cosplay photo: an artist, or a new kind "person"? | **Artist for now**, with "made by" wording rather than "drawn by" for photos; a `person` kind later if the owner wants cosplayers apart |
| 5 | Add a `meta` kind (official art, comic, scan, AI-generated), or keep booru `meta` as General? | **Add it**, in the descriptive family: small, and it keeps the General list for what the image shows |
| 6 | After a split, confirmed tags that came through the wrong name: ask, take off, or leave? | **Ask** (Check again), never take off silently |
| 7 | Should an other name under suspicion stop giving suggestions until answered? | **Yes**: Not sure at most |
| 8 | Artist no longer single-valued: two sources naming two artists give two suggestions instead of a conflict. Agreed? | **Yes** |
| 9 | A Twitter/X account from the page address is often a repost account: lower its trust to 0.7 so it alone is Not sure? | **Yes** |
| 10 | Danbooru's `drawn_by_a_and_b`: split only when both parts are known artists? | **Yes**: an artist whose name has `_and_` stays whole |
| 11 | Pixiv translated pairs: offer the second name on the same panel? | **Yes**, one click, shown |
| 12 | A new tag typed in the viewer: General as now, with `artist:` and the other kind prefixes? | **Yes**: no picker in the field, the prefix as in search |
