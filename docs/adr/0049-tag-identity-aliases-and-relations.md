# 0049: Tag identity, other names and relations

Status: Accepted (the owner, 2026-11-30). Built in phase 4b ([plan](../plan.md#done)); boards 4, 24, 26, 32, 38, 39 and 43 are redrawn for it and agreed with the owner.

## Context

The owner: "Some images can have multiple tags, sometimes the tag is the name of a character, sometimes the name of the artist who drew it… so showing also known as author name with character doesn't make sense. For example the Shenhe character can have multiple artists, as multiple artists drew her."

The analysis is kept in git (`git show 32fdfed:docs/tagging-analysis.md`); its cases are the merge's golden cases of §12. In short:

- An other name (alias, "Also known as") is any text the owner mapped to any tag; nothing keeps it within one kind or one entity. Review makes one **silently** when "Create the tag" is given an existing tag's name (`internal/app/review.go:252-256`), and "Same as an existing tag" and the tag manager's merge accept two kinds.
- The merge then resolves an artist, stated as an artist by its source, to a character through that alias, whatever the kind asked for (`internal/merge/vocab.go:91-94`): every picture by that artist gets the character suggested, at 0.7 to 0.8.
- Artist is single-valued (`internal/merge/rules.go:126`): a collaboration is a conflict, and a second artist is never offered once one is confirmed.
- A character has one series at most (`Tag.Parent`), so a crossover or a franchise of several games cannot be said.
- Review has no answer for "this name is the artist who drew these files", so co-occurrence ends up stored as identity.
- A real person on a photo, such as a cosplayer, has no kind of their own.

This ADR corrects the model. It changes [0010](0010-typed-tags-and-character-identification.md), [0034](0034-tags-added-by-hand.md), [0045](0045-phase-3-merge-review-and-search.md) §1 to §4 and §9, and [0047](0047-phase-4-fast-models.md) §3 where they speak of aliases, single-valued kinds, a character's series, the kinds and merging tags; those ADRs, and [0012](0012-evidence-and-merge-pipeline.md), [0013](0013-categorisation.md) and [0046](0046-phase-3b-views-undo-export-and-update-path.md) where they touch the same, are edited in place to match.

## Decision

### 1. A tag names one thing of one kind

A tag is one entity, of one kind, with one name to show, other names for the same entity, and relations to other tags. The kinds fall in two families.

**Identity kinds**: each tag is a particular named thing; two of them are never the same thing because they co-occur.

| Kind      | A tag is                                                                        | On a file                                            | Examples                                                                   |
|-----------|---------------------------------------------------------------------------------|------------------------------------------------------|----------------------------------------------------------------------------|
| Character | A fictional (or mascot) person or creature; in any number of series             | Any number                                           | Shenhe; Raiden Shogun; Hatsune Miku; an original character the owner names |
| Series    | A work or franchise (Danbooru's *copyright*)                                    | Any number                                           | Genshin Impact; Vocaloid; Fate/Grand Order                                 |
| Person    | A real person **shown** in the image: a cosplayer, a model, a performer         | Any number                                           | the cosplayer on a cosplay photo; a model on a pose reference              |
| Artist    | A person or circle who **made** the image: illustrator, photographer, 3D artist | Any number (collaborations, a circle and its member) | `xyz` on pixiv; the photographer of a cosplay photo                        |

**Descriptive kinds**: what the image shows or is; the same word can be stated by different sources as any of them.

| Kind    | A tag is                           | On a file  | Examples                                |
|---------|------------------------------------|------------|-----------------------------------------|
| Medium  | What the image is (ADR 0013)       | **One**    | photo; illustration; sketch; 3D render  |
| Subject | What the image is about (ADR 0013) | Any number | cosplay; portrait; landscape            |
| General | Something visible                  | Any number | long hair; snow; spear; smile           |
| Meta    | About the file, not its content    | Any number | official art; comic; scan; AI-generated |

This is also the **kind order** everywhere kinds are listed: the viewer's tags and suggestions, Review's groups, the tag manager's kinds, the kind picker.

- **Person and artist are roles, not people**: who is in the picture against who made it. On a cosplay photo the cosplayer is a person tag and the photographer an artist tag. When one human is both (a cosplayer's own photos), they are a person tag and an artist tag of the same name; the pair is expected and is not a possible duplicate (§9). A real person who only made the image is an artist, never a person.
- **Meta** takes the booru `meta` namespace (`tag_string_meta`, `meta:`), which was read as General. The built-in ignored names (`highres`, `absurdres`, `commentary request`, …) stay ignored.
- **Rating** is not a tag ([0047 §3](0047-phase-4-fast-models.md)); it stays out.
- **No kind has a colour.** Atelier Paper keeps colour for the images; a kind is shown by the group a tag is listed under and, where kinds are mixed, by its kind in words beside the name (the Chip's `kind`).

**Names are unique per kind**, as now (`UNIQUE (type, name_key)`): an artist "Shenhe" and the character Shenhe are two tags, and nothing joins them.

### 2. The owner's world, worked through

- **Shenhe**: one character tag, series Genshin Impact. Other names: `shenhe (genshin impact)` (Danbooru), 申鶴 (pixiv, Japanese and Chinese), シェンヘ (katakana), `shenhe_genshin` (a typo the owner meets). **No artist is an other name of Shenhe.** The tag manager shows, computed: "Drawn by: xyz 34 files, abc 12, def 9, …".
- **One image, two characters, one artist, several general tags**: `__shenhe_ganyu_(genshin_impact)_genshin_impact_drawn_by_xyz__<md5>.png` with a Danbooru JSON sidecar. Characters Shenhe and Ganyu (both suggested), series Genshin Impact, artist xyz, general tags from `tag_string_general` and the taggers. Nothing is a conflict.
- **A collaboration**: two `tag_string_artist` entries, or `drawn_by_a_and_b` with `a` and `b` both known artists: two artists, both suggested.
- **A crossover**: Saber is a character of Fate/stay night and of Fate/Grand Order: two series, both proposed with her.
- **A cosplay photo**: medium photo, subject cosplay, character Shenhe (the character portrayed), series Genshin Impact, person the cosplayer (from the cosplay site's member, a `cosplayer` sidecar field or the IPTC "person shown"), artist the photographer (EXIF or XMP creator). Shenhe's "Cosplayed by" lists the person; the person's "Cosplays" lists Shenhe.
- **The same artist on three sites**: pixiv user name `xyz`, pixiv account `xyz_art`, Twitter handle `xyz_draws`: **other names of the one artist tag**, all artist-stated, same entity.

### 3. Other names: the same entity, of the same kind, never made silently

- **An other name names the same entity as its tag**: another language, script or romanisation (申鶴, シェンヘ, Shenhe), a site's spelling (`shenhe_(genshin_impact)`), an account or handle of the same artist or person, a misspelling. It is **never** a name of something that co-occurs with the tag: an artist, a series, a costume.
- **It has the kind of its tag.** A name whose kind a source **stated** (§5) becomes an other name only of a tag of that kind, or of the same family for the descriptive kinds (a booru `general` name may be the other name of the owner's subject "cosplay").
- **One text, one tag.** An other name belongs to one tag in the whole library, whatever the kinds (`aliases.text` stays the key); the refusal names the tag that has it.
- **Only the owner makes one, and always by an answer that says so.** The paths:

| Path                                                        | Rule                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
|-------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Tag manager, "Add a name"                                   | As now; refused when the text is the name of a tag of another kind (`alias_is_tag`, "That is the name of the artist xyz"), or when the library's sources state the text as another kind on files (`alias_kind_stated`, with the count: "Named as an artist on 34 files"); "Add it anyway" is the explicit override for the second                                                                                                                       |
| Review, "Another name for…" (was "Same as an existing tag") | Refused when the name's kind is stated and differs (`alias_kind_mismatch`), with the answers "Create xyz as an artist" and "Not a tag"; a guessed kind is no obstacle, but the panel says "xyz becomes another name of Shenhe (character)" before the button                                                                                                                                                                                            |
| Review, "Create the tag"                                    | **Never takes an existing tag.** A name a tag of that kind has is refused (`tag_name_taken`, naming it); the panel shows this before the click, the button turning into "Another name for Shenhe (character)?" as its own answer. A new tag keeps the raw key as its other name only when the key differs, the kind is the stated one or a guess, and the line "Keep “shenhe (genshin impact)” as another name" is ticked (ticked by default only then) |
| Tag manager, Merge                                          | Only tags of one kind (`tag_merge_kind`): two, or several picked together as one step (board 74, `TagAPI.MergeMany`, whose button is disabled with the reason for two kinds); "Change the kind first" is offered for a pair. A merge stays the one place where a tag's name becomes another's other name                                                                                                                                                |
| Import                                                      | An alias of the export goes on only when its tag here has the export's kind and the text is no tag's name in another kind here; the import's summary counts the others as "other names skipped"                                                                                                                                                                                                                                                         |

- **Romanisations and scripts**: kept as other names; `tagkey` never folds one script into another (hiragana and katakana stay apart). The owner maps each once; the most common come through pixiv's translated tags.
- **Pixiv's translated tags**: a pixiv sidecar that gives a tag with its translation (gallery-dl's `tags` as objects `{name, translated_name}`, or `translated-tags`) gives both as bare names (§5), linked as a pair. When the owner answers one of them in Review, the other is offered on the same panel: "申鶴 came with it on 41 files: another name for Shenhe too?" One click, shown, never silent.
- **Where an other name came from** is kept with it (§11): typed in the tag manager, answered in Review, kept by a merge, imported, made before this ADR. The tag manager shows it, and the check of §7 uses it.

### 4. Relations: a character's series are stored, the rest computed

- **Character ↔ series is stored, many to many**: a character belongs to any number of series (a crossover, a franchise of several games), set by the owner in the tag manager, proposed with the character in Review from its sources (PixAI's series map gives several, a Danbooru name's copyright part, a `name (series)` form). It is a fact of the fiction, not of the files, so it does not change with them. A series lists its characters from the same rows. It replaces `Tag.Parent`.
- **Every other relation is derived** from the files' confirmed tags, at the moment it is shown, and never stored:

| Tag       | Relations shown                                                                                         |
|-----------|---------------------------------------------------------------------------------------------------------|
| Character | Series (stored); **Drawn by** (artists); **Cosplayed by** (people); **Appears with** (other characters) |
| Series    | Characters (stored); **Drawn by** (artists)                                                             |
| Artist    | **Draws** (characters, then series)                                                                     |
| Person    | **Cosplays** (characters); **Photographed by** (artists)                                                |

  Each lists the other tags confirmed on the files that have this one confirmed, most files first: "Drawn by: xyz 34, abc 12, def 9, and 14 more". A row opens the files with both tags (the search line `character:"Shenhe" artist:xyz`).
- **Why the derived ones are not stored**: co-occurrence changes with every confirmation, so a stored copy would go stale and need its own upkeep and undo; it is one indexed self-join of `file_tags` (`file_tags_tag (tag_id, state)` exists) over at most a few thousand rows for one tag; and a stored link would invite treating it as identity again.

**Note for later: storing another relation.** The owner was not sure whether any relation besides a character's series should be stored, so none is, for the reasons above. Storing one would be worthwhile when:

- it is a fact the files cannot show: an artist who is a member of a circle, a character who is a form or alter of another (Raiden Shogun and Ei), a series that is a sequel or spin-off of another, a person who is the same human as an artist tag;
- the owner wants to correct what co-occurrence says: hide a pairing that is an accident of a few files, or pin one that matters with few files;
- a computed list is too slow to show (over about 50 ms for a tag on tens of thousands of files); that would be a cache kept in step with `file_tags`, not a stored fact, and needs no decision of the owner's.

Any of these would be a table of its own with a named relation and its own undo, like `character_series`, never an other name.

### 5. The kind of an incoming name

Every name the merge reads has a kind that is **stated** by its source, or **guessed**, with the reason.

| Source                                                                                                                                                     | Kind                                                                                                                                                                                                                                                                                                                | Stated or guessed                                                                                                         |
|------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------|
| Sidecar tag with a namespace (`tag_string_artist`, `artist:`, `character`, `copyright`, `series`, `general`, `meta`; `cosplayer:`, `model:`, `person:`)    | That kind; `copyright` is series; `cosplayer`, `model` and `person` are person                                                                                                                                                                                                                                      | Stated                                                                                                                    |
| Sidecar `artist`, `author`, `creator`, `user` field (gallery-dl's pixiv `user` object: `name`, and `account` and `id` as its other names proposed with it) | Artist                                                                                                                                                                                                                                                                                                              | Stated; `uploader` and `owner` are **not** read as the artist (they are the person who uploaded to a booru)               |
| Sidecar `cosplayer`, `model`, `person`, `people`, `performer` field                                                                                        | Person                                                                                                                                                                                                                                                                                                              | Stated                                                                                                                    |
| Danbooru name `drawn_by_<artist>`                                                                                                                          | Artist; `a_and_b` is two artists when both are known artist keys, else one name                                                                                                                                                                                                                                     | Stated                                                                                                                    |
| DeviantArt name `_by_<artist>`                                                                                                                             | Artist                                                                                                                                                                                                                                                                                                              | Stated                                                                                                                    |
| A site's account in the page address or the record (`sites.json` gives each site an account role)                                                          | `artist` on pixiv, Fanbox, ArtStation, DeviantArt and 35photo (a photographer); Twitter/X too, shown in Review as "the account that posted it"; `person` on a cosplay site whose member is the cosplayer, when one is added to the list; none on Reddit, Pinterest and Civitai, where the account is whoever posted | Stated at the site's trust; Twitter/X at **0.7**, so the account alone is Not sure; a site with no role gives a bare name |
| XMP/IPTC/EXIF creator                                                                                                                                      | Artist                                                                                                                                                                                                                                                                                                              | Stated                                                                                                                    |
| IPTC Extension "person shown" (`Iptc4xmpExt:PersonInImage`)                                                                                                | Person                                                                                                                                                                                                                                                                                                              | Stated                                                                                                                    |
| Tagger namespaces in the catalogue (`character`, `copyright`) and PixAI's series map                                                                       | That kind; the map can give several series                                                                                                                                                                                                                                                                          | Stated; a namespace the catalogue does not map stays bare                                                                 |
| Pixiv and other plain tag lists, XMP subjects, IPTC keywords, a Zerochan name, a Danbooru name's tag part, a Reddit or Pinterest account                   | None                                                                                                                                                                                                                                                                                                                | Bare: guessed below                                                                                                       |

**Guessing a bare name**, in this order, the first rule that holds:

1. Its key is an artist stated on the **same file** (pixiv lists the artist's name among the tags): artist.
2. Its key is known in one kind only, by name or other name: that tag (§8), so it is no new name.
3. Sources elsewhere in the library state the key as one kind on at least 3 files, more than any other kind (the name census of §11): that kind.
4. It has the form `name (series)` and `series` is a known series key: character, with that series proposed.
5. It is a site's account with no role on a file whose medium or subject, suggested or confirmed, is photo or cosplay: person; otherwise an account with no role is artist.
6. A tagger has it as a label of a kind: that kind.
7. Otherwise general.

A guess decides only the kind Review proposes and the reason it gives (`contracts.KindRule`); the name's confidence is its evidence's, combined as for any name ([0045 §2](0045-phase-3-merge-review-and-search.md)), so a Reddit account claimed at 0.5 is a New name at 0.5. Review shows it as a guess ("Character — a guess: Shenhe (Genshin Impact) has a series in brackets"), never as stated.

### 6. A kind prefix in the tag field

The tag field (the viewer's panel, the selection's tag editor of board 24) takes a kind as a prefix, the same keys search takes:

| Prefix                            | Kind                                                               |
|-----------------------------------|--------------------------------------------------------------------|
| `character:`                      | Character                                                          |
| `series:`, `copyright:`           | Series (`copyright:` is the booru word the sidecars use)           |
| `person:`, `cosplayer:`, `model:` | Person (`cosplayer:` and `model:` are namespaces the sidecars use) |
| `artist:`                         | Artist                                                             |
| `medium:`                         | Medium                                                             |
| `subject:`                        | Subject                                                            |
| `general:`                        | General                                                            |
| `meta:`                           | Meta                                                               |

- **One table, in Go**: the namespaces a tag carries are one table in `internal/tagkey` (`tagkey.NamespaceKind`, `tagkey.SplitNamespace`), read by the read of sources, the merge and search; `internal/search` adds the kinds no namespace states, `medium:` and `subject:` (`search.TagKind(key) (TagType, bool)`). Search's `tag:` (any kind) and the kind keys read it, so search gains `person:`, `cosplayer:`, `model:`, `medium:`, `subject:`, `general:`, `meta:` and `copyright:`. The UI never has its own copy: the tag field's list asks Go (`TagAPI.Complete(text)`), which answers the kind the prefix names with the tags found.
- **Case and space**: the key is read without regard to case, before the first `:`; the name after it is trimmed and may be quoted (`artist:"xyz art"`), as in search.
- **With a prefix**: the tag of that kind by name, then by an other name of a tag of that kind; else a **new tag of that kind**, even when another kind has the name ("New artist tag “Shenhe”" says so). A stated kind is never crossed, as in the merge (§8). A new character typed this way has no series; the tag manager sets them.
- **Without a prefix**: as now: the tag of the name in any kind, General first and then in the kind order, the list showing each with its kind and the tags an other name finds; else a new General tag.
- **An unknown prefix is text**: `wip:coat` is a General tag named `wip:coat`, and the list's last line says so ("New tag “wip:coat” · General"); a key with nothing after it (`artist:`) adds nothing and the list shows the tags of that kind.
- **No short forms**: one-letter keys (`a:`, `c:`) would catch names that start that way and do not survive translation. **Localised keys** come with a language ([0030](0030-interface-languages.md)): each language may add its own keys beside the English ones, which always work; the table is the one place they are added.

### 7. Repairing other names that are wrong

Nothing made before this ADR is deleted or changed without the owner. Three parts:

- **"This is a different tag"**, on each other name in the tag manager (a menu on its chip). A small dialog: the name (the other name as spelled), the kind (preset to the kind the sources state most, else Artist), "Make it a separate tag". In **one undo step**:
  1. the other name comes off the tag;
  2. a tag of that kind and name is made, or found if the library has it; when its name's key differs from the text, the text becomes its other name;
  3. every file that carries the old tag in any state is due for the merge, at the front ([0045 §6](0045-phase-3-merge-review-and-search.md)): suggestions that came through the other name go, and the new tag is suggested where its evidence says so;
  4. where the old tag is **confirmed** and the merge with the old vocabulary gave it a candidate that the new vocabulary does not (`merge.Lost`, §8), a review item **Check again** is written: "Shenhe was confirmed while xyz was its other name". Keep, or Take off; grouped by tag, nothing ticked first. The owner's confirmation is never taken back without asking.
- **Other names to check**: a row under the tag manager's "Needs attention", with a count. An other name is listed when:
  - sources state its text as another kind on library files (`stated_kind`: "Named as an artist on 34 files"), from the name census;
  - its text is the name of a tag of another kind (`other_kind_name`), except a person's other name that is an artist's name and the reverse (§1);
  - its text is a site account or author the sources recorded (`site_account`, `sources.author`) and its tag is neither an artist nor a person;
  - it was made before this ADR and its tag is a character or series while the census states it as an artist (`legacy`).

  Each row: the other name, its tag and kind, the reason with its count, "This is a different tag" (the dialog above, its kind preset), and **"It is the same"**, which keeps the answer with the other name (`checked_at`) so it is not listed again until the reason's count doubles. Both are one undo step. Redoing a split writes its Check again items again; undoing it takes them away.
- **While an other name is listed**, it is under suspicion: what it resolves can be Not sure but never a suggestion (§8), until the owner answers. The list is one, `merge.AliasChecks`: the merge, the census and the tag manager read it alike, with the counts "It is the same" kept in the setting `tags.aliasChecks`. So the wrong suggestions stop as soon as this ships, before the owner answers anything.

No migration rewrites the vocabulary. The new merge rules have a new version, so every library file is merged again in the background ([0045 §6](0045-phase-3-merge-review-and-search.md)); the census runs once over the evidence to fill the stated kinds.

### 8. The merge

- **`Vocabulary.Lookup` by kind family**: an observation with a stated identity kind finds a tag of that kind by name, then an other name whose tag is of that kind; nothing else. A stated descriptive kind finds the descriptive kinds the same way, its own kind first. A bare name finds the one tag of its name in any kind, else the other name in any kind. A stated name that finds nothing is a New name **of the stated kind**, even when another kind has that name or other name.
- **A bare name in two kinds** (a tag or other name in each) gives each at most Not sure: its piece is capped under the suggestion threshold (`Suggest − 0.01`), so the owner sees both and nothing is put on alone.
- **A bare name equal to the file's stated artist** is read as that artist (§5 rule 1) and is not proposed again as a general name.
- **An other name under suspicion** (§7) gives at most Not sure in the same way, until the owner answers.
- **Single-valued kinds: medium only.** Artist, person, character and series take any number. The conflict item remains for medium; two sources naming two artists give two artist suggestions. `open` drops other candidates of a kind only for medium.
- **A character's series**: a suggested character (at the suggestion threshold or more) proposes each of its stored series at the character's confidence, as `Tag.Parent` did for one.
- **The Danbooru tag part** is split as now, against every key; a known artist key in it is left out (the artist part of the name says who drew it).
- **New names carry their kind source**: `ReviewItem.KindSource` (`stated`, `guessed`); the reason code of the guess is not stored, and Review's group recomputes it with `merge.Candidates` on the group's sample file, with the merge's hints; a new character carries every series proposed.
- **`merge.Lost(evidence, before, after, rules)`**: the tags a file's evidence gave with one vocabulary and not with another, for §7.
- **Trust** stays as in 0045 and 0047, except an account taken from a Twitter/X page address (0.7). `merge.Version` goes to `2`.

### 9. Review (board 4)

The **New name** panel:

- **Heading**: the name as found, its files, and where it came from in words: "the artist field of a pixiv sidecar", "a pixiv tag", "Danbooru's artist part of the name", "the person shown, in the IPTC data".
- **Kind line**: "Artist — stated by the sidecar" or "Character — a guess: …", with the kind picker beside it (the eight kinds, in the kind order). Changing a stated kind shows "The sidecar says artist" under the picker.
- **Three answers, each saying what it does**:
  - "Create the tag" with the name and kind fields. When the name is a tag of that kind already, the button becomes **"Another name for Shenhe (character)?"**; nothing is created. Under the fields, ticked as §3 says: "Keep “shenhe (genshin impact)” as another name". A character shows the series proposed, each a chip that can be taken off, and "Add a series".
  - **"Another name for…"**: a tag field that lists tags of the name's kind first, the other kinds under a divider marked with their kind; picking one of another kind when the kind is stated shows the refusal inline with "Create xyz as an artist" and "Not a tag". When no tag of the name's kind has the very text typed, its last row is "New character tag “yae miko”" (board 49): the tag is made, of the name's kind, stated or guessed, and the name becomes its other name, in one undo step. The field reads no kind prefix.
  - "Not a tag"; Later.
- For an **artist** name, the panel shows the characters its files carry ("Its files show Shenhe 30, Ganyu 4"): context for the owner, and the reason the alias answer was tempting before.
- **The translated pair** (§3) is offered under the answer it follows.
- **Check again** is a new group kind beside Suggested, Not sure, Conflicts and New names.
- Conflicts list only medium.

### 10. Tag manager (boards 32 and 38), viewer (boards 24, 26 and 39), import (board 43)

- **The tag's panel**: "Other names" (was "Also known as"), each a chip with where it came from in its tooltip, a warning mark when it is under suspicion, and a menu: Remove, "This is a different tag…". A character has **Series** as chips with "Add a series" (was one picker). Below, the **relations** of §4, five rows each, then "and N more"; a row opens its files.
- **The kinds** in the sidebar: the eight, in the kind order.
- **The list's column** "Also known as" becomes "Other names".
- **Needs attention** gains "Other names to check" (§7).
- **Possible duplicates**: a pair of two kinds offers "Not the same" first and "Change the kind and merge" (one undo step), never a plain merge; a pair "a name is another tag's other name" across kinds is not a duplicate but goes to Other names to check; a person and an artist of the same name are not listed.
- **Merge into another tag**: the target field lists only tags of the same kind. When no tag of the kind has the very text typed, its last row is "Rename to “raiden shogun” and keep “raiden” as an other name" (board 49): merging into a tag that does not exist is a rename that keeps the old name as an other name (origin merge), so nothing moves and the kind stays; one undo step. The field reads no kind prefix.
- **New tag** (board 49): a quiet button with a plus beside the find field, and Ctrl+N while the Tags tab is open, open a dialog of a name and a kind. The name takes the prefix of §6, read by Go, and the kind picker follows it; picking another kind rewrites the prefix. Without a prefix the kind is the one chosen at the left, General under All tags. Refused as everywhere: a name a tag of the kind has, and a text that is another tag's other name, in any kind (one text, one tag, §3); the button then opens that tag, and nothing is made. The same name in another kind is allowed and said under the field. The new tag is chosen in the list of its kind, the cursor in "Add a name"; it is on no file, so it is listed under "On no file". One undo step.
- **Merge or other name?** (board 49): under the actions of the tag's panel and of Review's New name panel, one line says when to use which, and a Disclosure explains both with an example: a merge joins two tags that are the same thing and moves the files; an other name is another way to write a tag and moves none. It is closed at first and stays as the owner last left it, in both places (`Panel.MergeHelp`).
- **Viewer** (boards 24, 26): the file's tags grouped by kind, in the kind order, each group under its label; the tag field takes a kind prefix (§6).
- **Viewer suggestions** (board 39): grouped the same way; several artists are suggested side by side; "Another name for…" there opens Review's panel as now, with its new rules.
- **Import summary** (board 43): one more count, "other names skipped", with the list of them and why.
- **Design system**: the Chip gains a warning mark, a menu and its kind in words; a new **RelationList** shows a relation as rows of a name and a count, "and N more" (Atelier Paper, 35 components).

Every board is drawn and agreed with the owner before UI code ([design rules](../../AGENTS.md)).

### 11. API, store and schema

**API** (`internal/api`, all codes and data, no sentences):

| Call                                                     | Change                                                                                                                                                                                                                                                                                    |
|----------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `ReviewAPI.CreateTags([]NewTag)`                         | `NewTag.KeepKey bool`, `NewTag.Series []TagID`; a taken name is refused with `tag_name_taken`; never takes an existing tag                                                                                                                                                                |
| `ReviewAPI.MapName(key, tag)`                            | Refuses `alias_kind_mismatch` (values: key, stated kind, tag, its kind)                                                                                                                                                                                                                   |
| `ReviewAPI.MapToNewTag(key, kind, name) (Tag, error)`    | "Another name for…" a new tag (board 49): makes the tag and maps the name, one step (`review.aliasNew`); a taken name is refused with `tag_name_taken`                                                                                                                                    |
| `TagAPI.Create(kind, text) (Tag, error)`                 | "New tag" (board 49): reads the prefix of §6, else the kind given; refuses `tag_name_taken` and `tag_name_is_alias` (values: alias, tag, name, kind); one step (`tag.new`)                                                                                                                |
| `TagAPI.RenameKeeping(tag, name)`                        | "Merge into" a name no tag has (board 49): the rename and the old name kept as an other name, one step (`tag.renameKeep`); checked before anything changes                                                                                                                                |
| `ReviewAPI.Groups` / `ReviewGroup`                       | `kindSource`, `kindReason`, `from` (where the name came from: the first piece of evidence behind it on the group's first file), `pair` (the translated name it came with), `series` (proposed); the group kind `recheck`, whose `name` is the other name split off; `ReviewCount.recheck` |
| `ReviewAPI.Recheck(files, tag, keep bool)`               | Answers Check again: keep leaves the tag confirmed, otherwise it is taken off; the items go either way                                                                                                                                                                                    |
| `TagAPI.AddAlias(tag, alias, anyway bool)`               | Refusals `alias_is_tag`, `alias_kind_stated`; `anyway` overrides the second only                                                                                                                                                                                                          |
| `TagAPI.Merge(from, into)`                               | Refuses `tag_merge_kind`; two characters keep the series of both                                                                                                                                                                                                                          |
| `TagAPI.ChangeKindAndMerge(from, into)`                  | "Change the kind and merge" of Possible duplicates, one step                                                                                                                                                                                                                              |
| `TagAPI.SetSeries(tag, []TagID)`                         | Replaces `SetSeries(tag, TagID)`; a character only                                                                                                                                                                                                                                        |
| `TagAPI.SplitAlias(tag, alias, kind, name) (Tag, error)` | "This is a different tag"; `alias_unknown` when the tag no longer has the alias                                                                                                                                                                                                           |
| `TagAPI.AliasesToCheck() ([]AliasCheck, error)`          | Text, tag, reason code, count, the kind to preset, the tag of another kind so named                                                                                                                                                                                                       |
| `TagAPI.KeepAlias(tag, alias)`                           | "It is the same"; the reason's count at that moment is kept in the setting `tags.aliasChecks`, against which "doubles" is measured                                                                                                                                                        |
| `TagAPI.Related(tag) ([]Relation, error)`                | One row per relation of §4 (`series`, `characters`, `drawn_by`, `cosplayed_by`, `appears_with`, `draws`, `cosplays`, `photographed_by`), each with its kind: tag ID and files, the most first, at most 50, and how many more                                                              |
| `TagAPI.Complete(text)` / `TagAPI.AddNew(files, text)`   | Read the kind prefix of §6; `Complete` answers the kind it names (or none) with the tags found                                                                                                                                                                                            |
| `Tag.Aliases`                                            | Stays the texts, which the UI's matching reads; `OtherNames []Alias{text, origin, site, suspect}` beside it, `suspect` filled in `Managed`                                                                                                                                                |
| `Tag.Parent`                                             | Becomes `Series []TagID`; a series' `Characters` count                                                                                                                                                                                                                                    |
| `TagPair`                                                | `Across` when the two are of two kinds                                                                                                                                                                                                                                                    |
| `ImportResult`                                           | `AliasesSkipped` and the list `[]SkippedAlias{text, tag, kind, reason}`; the reasons `alias_is_tag` and `alias_taken`                                                                                                                                                                     |

**Contracts**: `TagPerson` and `TagMeta` beside the six kinds; `Tag.Parent` becomes `Tag.Series []TagID`.

**Store** (`contracts.Library`; each in `sqlitelib` and `memlib` with a shared test in `libtest`, as the rules require):

- `PutAlias` refuses an alias another tag has (`ErrAliasTaken`) instead of moving it; takes the origin and site.
- `SetSeries(character, []TagID)`, `Series(tags)`, `Characters(series)`.
- `CheckAlias(step, text)`; `Related(tag) ([]TagCooccurrence, error)`; `FilesWithTag(tag, states)` if no existing call serves.
- `PutNameKinds` / `NameKinds(keys)`: the name census's stated kinds per key.
- `PutRecheck(items)` and `ResolveRecheck(files, tag)`: Check again items, which the merge keeps as it keeps `new_tag` ones; `SourceAuthors()`: the authors and handles the sources recorded, for `site_account`.
- `SplitAlias` is app code over existing store calls inside one step. Check again is written after it from `merge.Candidates` with the two vocabularies; an undo of the split drops the items whose other name is its tag's again.

**Schema** (`library.db`, one new up and down pair, `internal/library/sqlitelib/migrations/<date>_tag_identity.tx.{up,down}.sql`):

```sql
ALTER TABLE aliases ADD COLUMN origin     TEXT    NOT NULL DEFAULT '';  -- '' before 0049, manual, review, merge, import, split
ALTER TABLE aliases ADD COLUMN site       TEXT    NOT NULL DEFAULT '';  -- a site ID when it came from one
ALTER TABLE aliases ADD COLUMN checked_at INTEGER NOT NULL DEFAULT 0;   -- "It is the same", Unix ns
ALTER TABLE review_items ADD COLUMN kind_source TEXT NOT NULL DEFAULT ''; -- stated, guessed
CREATE TABLE character_series (
    character_id INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    series_id    INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (character_id, series_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX character_series_series ON character_series (series_id);
INSERT INTO character_series (character_id, series_id)
    SELECT id, parent_id FROM tags WHERE parent_id IS NOT NULL;
UPDATE tags SET parent_id = NULL;
CREATE TABLE name_kinds (
    key   TEXT    NOT NULL,  -- tagkey.Alias
    kind  TEXT    NOT NULL,  -- a kind a source stated
    files INTEGER NOT NULL,
    PRIMARY KEY (key, kind)
) STRICT, WITHOUT ROWID;
```

`tags.parent_id` stays in the table, unused and empty: SQLite cannot drop a column a foreign key names, and rebuilding `tags` is not worth it. The down script copies each character's lowest series back into `parent_id`, drops the two tables and the columns. The kinds are text: `person` and `meta` need no change, and the medium seed of `20261201000040` is untouched. The undo log's table list (`sqlitelib/undotables.go:46`) gains `character_series` and the aliases' new columns. `review_items.kind` is text already: `recheck` needs no change. `thumbs.db` and `vectors.db` are untouched. The export writes a character's series as a list and reads the old single `parent` too.

**The census** ([0047 §3](0047-phase-4-fast-models.md), `internal/app/census.go`) also counts, per key, the files on which a source states a kind (namespaced sidecar tags, artist and person claims, creators, persons shown, tagger namespaces), into `name_kinds`. It already streams the evidence; this adds one map. `sources.readerVersion` goes to `3` for the artist and person keys, the account roles and the `_and_` split.

### 12. Tests

- **Merge golden cases** (`internal/merge`, run twice for determinism):
  - **Shenhe drawn by five artists**: five files, each `character:shenhe` and a different `artist:` → on each file Shenhe and its own artist suggested; the vocabulary is unchanged (the merge never writes one), and at app level, after all are confirmed, `Aliases` of Shenhe is empty and `Related(Shenhe)` lists the five artists with their counts.
  - A collaboration: two `artist:` tags → two suggestions, no conflict; with one confirmed, the other is still suggested.
  - The old wrong alias `xyz → Shenhe`: `artist:xyz`, a JSON artist field and `drawn_by_xyz` give no Shenhe candidate and a New name artist xyz, stated.
  - A bare `xyz` on a file whose artist claim is xyz → artist; a bare name in two kinds → Not sure for each, no suggestion; an alias under suspicion → Not sure.
  - A cosplay photo: a `cosplayer` field, an EXIF creator and `character:shenhe` → person, artist and character, each suggested, no conflict; a Reddit account → a New name guessed person at 0.5.
  - A character with two stored series → both proposed; PixAI's map with two series → a New name with both.
  - `general:cosplay` finds the subject "cosplay"; `tag_string_meta` → meta; medium still a conflict; `drawn_by_a_and_b` with both known → two artists, with one unknown → one name.
  - `merge.Lost` before and after a split.
- **App** (`internal/app`): `CreateTags` onto a taken name refuses and adds no alias; `MapName` of a stated artist onto a character refuses; `Merge` of two kinds refuses; `SplitAlias` is one undo step that brings back the alias and removes the new tag; Check again written only for confirmed tags that lost their support; `KeepAlias` takes a row out of Other names to check; import skips a cross-kind alias and lists it; `SetSeries` with two series round trips and undoes.
- **Search and the tag field** (`internal/search`): every key of §6 in search and in `TagKind`; `copyright:` as series; case; a quoted name; an unknown key is a word in search and part of the name in the tag field; `artist:` with nothing after it.
- **Store parity** (`libtest`): `PutAlias` refusal, origin and `checked_at` round trip, `character_series` and its cascade, `Related` counts only confirmed tags on library files, `NameKinds`; the undo test table gains `tag.split`, `tag.keepAlias` and `tag.series`. `dbtest` runs the migration up and down, and the down keeps one series per character.
- **`internal/sources`**: `uploader`/`owner` not read as the artist; gallery-dl pixiv `user` gives the name and proposes the account; translated tag pairs; the person fields and `PersonInImage`; the account roles from `sites.json`.
- **`tagalike`**: pairs of two kinds keep their reason; a person and an artist of the same name are not a pair; the UI test checks no merge button is first.
- **UI** (Vitest): the New name panel's kind line, the button turning into "Another name for…", the refusal with its two answers; the alias chip menu and the split dialog; the relation list; the tag field's prefix and its list's last line.

## Alternatives considered

- **Keep cross-kind aliases and add a warning only**: the merge would still resolve stated artists to characters; the error is structural, not a matter of display.
- **Store co-occurrence as relations** (a `tag_relations` table updated on each confirmation): stale, its own undo, and one query computes it on demand. See the note in §4 for when storing one would be worth it.
- **Delete the suspicious aliases in a migration**: loses the owner's correct answers (a Danbooru spelling is a legitimate other name) and cannot tell the two apart without the stated kinds; the check list and suspicion cap stop the harm without deleting anything.
- **Aliases unique per kind** (`PRIMARY KEY (kind, text)`): more exact, but a table rebuild, the kind kept in step on every change of a tag's kind, and the same text naming two things is rare. The owner chose one tag per text.
- **The cosplayer as an artist**: simpler, but "Drawn by" would mix the people shown with the people who made the image, and a photo's photographer and cosplayer could not be told apart. The owner chose a person kind.
- **A colour per kind**: quicker to scan, but against Atelier Paper's first rule (the images are the colour) and unreadable to some eyes; the group label and the kind in words carry it.
- **One-letter prefixes in the tag field**: shorter, but `a:` and `c:` catch names and do not translate.
- **A language model or a network lookup to tell artists from characters**: no reverse lookup ([0032](0032-no-reverse-lookup.md)); the sources already state the kind in most cases.

## Consequences

- Wrong suggestions stop with the new merge version, before the owner answers anything; the repair is the owner's, one other name at a time or from the check list.
- Review asks one more explicit question where it used to act silently; "Create the tag" can no longer reach an existing tag.
- Collaborations work; crossovers work; the conflict item is for medium only.
- Cosplay photos say who is shown, who they portray and who took the picture, each searchable (`person:`, `character:`, `artist:`).
- The tag manager shows where each other name came from and what a tag co-occurs with, which makes "Drawn by" a first-class view rather than a misuse of other names.
- 0010, 0012, 0013, 0034, 0045, 0046 and 0047 are edited in place to match; `docs/plan.md`, `docs/phases.md` and the diagrams follow with the code.
