# 0045: Phase 3: the merge into suggestions, the review screen and search

Status: Accepted (the owner, 2026-11-26), with every point below as recommended. Settles what [0010](0010-typed-tags-and-character-identification.md), [0012](0012-evidence-and-merge-pipeline.md) and [0017](0017-storage-layout-and-query-strategy.md) left to a design note for phase 3. The kinds, other names, the lookup by kind and the single-valued kinds are as [0049](0049-tag-identity-aliases-and-relations.md) corrected them in phase 4b.

## Context

Phase 2 writes evidence for every library file ([0043](0043-sources-batches-and-file-identity.md)); nothing turns it into tags yet. What exists today:

| Evidence | Producer, kind | Payload |
|---|---|---|
| Same-named `.txt`, `.json`, `.yaml` | `sidecar`, `raw_tags`; the format is the model, so two sidecars stay apart | `[]RawTag`, with the namespace a key gives (`artist` for `tag_string_artist`) and the kind it states |
| What a sidecar, the name or the recorded page says of the post | `sidecar`, `filename`, `origin`, `source` | `SourceClaim`: site, post, confidence, and its names (artists, people shown, a site's account), each with its kind, stated or not ([0049](0049-tag-identity-aliases-and-relations.md) §5) |
| What the worker's probe read inside the file | `embedded_metadata`, `metadata` | EXIF, XMP, IPTC and PNG text by key; [`internal/metadata`](../../internal/metadata) sorts it into keywords (IPTC, then XMP subjects), title, creator, description, PNG text chunks (an AI image's `parameters` or `prompt`) |

The tables are there since the first schema: `tags`, `aliases`, `file_tags` (state, confidence, producers), `review_items` (kind, type, candidates, raw, proposed) and the contentless FTS5 table `search`, empty. Tags added by hand are confirmed at once ([0034](0034-tags-added-by-hand.md)). The text filter of the browser matches a part of a file's name, its note and its tags' names, in the open folder (and below it in the expanded view); a site or a batch lists files across the library (board 36).

Phase 3 uses no model. Saved views, collections, undo, the export and the update path are phase 3b.

## Decision

### 1. Tags set by hand stay outside the merge (accepted)

- **A tag added by hand is not evidence.** It is stored as confirmed, one taken off as rejected ([0034](0034-tags-added-by-hand.md)); the merge reads both only to leave that tag on that file alone. It writes no suggestion and no review item for a tag that is confirmed or rejected on the file.
- **The merge never changes a confirmed or rejected row.** It replaces only what it wrote the last time for the file (its suggested rows and its review items), so it can run again at any time with the same result for the same evidence, vocabulary and rules.
- A single-valued kind (medium alone, [0049](0049-tag-identity-aliases-and-relations.md) §8) already confirmed on a file gets no other candidates of that kind.

### 2. The confidence of a candidate

Each piece of evidence for a candidate tag gives `p` = the producer's trust × the raw tag's score (1 when the producer gives none); a source claim gives its own confidence, which already holds the producer's weight ([0043](0043-sources-batches-and-file-identity.md)).

| Rank ([0012](0012-evidence-and-merge-pipeline.md)) | Producer | Trust in phase 3 | Cap of the rank |
|---|---|---|---|
| 2 | Source post | 0.85 (sidecar files of a post; no downloader, [0032](0032-no-reverse-lookup.md)) | 0.95 |
| 2 | Sidecar files | 0.8, as for the site in 0043 | 0.95 |
| 3 | Embedded metadata: keywords, creator | 0.7 | 0.85 |
| 3 | File name: the artist | the pattern's weight in the site list (0.7; 0.95 when the name's MD5 is the file's) | 0.85 |
| 3 | File name: tags (a Danbooru name's tag part, a Zerochan name's one tag) | 0.5: names are cut short and join tags with `_` or dots | 0.85 |
| 3 | Recorded origin: the account the page names, of the kind the site's account role states ([0049](0049-tag-identity-aliases-and-relations.md) §5) | the claim's confidence (referrer 0.9), capped at the site's trust (Twitter/X 0.7) | 0.85 |
| 4 to 6 | Tagger, classifier, captioner, resolver, matcher | phase 4 and 5; resolver and matcher 0.75 at rank 6 | 0.8, 0.75, 0.6 |

The combination, per file and candidate tag:

1. **Per producer**, the strongest of its rows: two sidecars of one download repeat each other, so they count once.
2. **Per rank**, noisy-OR of its producers, capped: `c_r = min(cap_r, 1 − Π(1 − p_i))`.
3. **Across ranks**, noisy-OR again, at most 0.99: `c = min(0.99, 1 − Π(1 − c_r))`. Only the owner makes a tag certain.

The cap keeps any number of weak producers of one rank under what one strong rank gives: names and origins together never pass 0.85, captions never pass 0.6.

**Thresholds.** At 0.6 or more a candidate is a **suggestion** (a `file_tags` row, state suggested). From 0.3 to 0.6 it is an **unsure** review item. Under 0.3 it is dropped; no phase 3 producer gives so little alone, so the floor is for the models of phase 4. Both numbers are settings of the merge, changed once the owner has seen the suggestions.

**Held at Not sure** ([0049](0049-tag-identity-aliases-and-relations.md) §8): a bare name a tag or other name has in two kinds gives each, and a name found through an other name under suspicion gives its tag, a piece of at most `Suggest − 0.01`, so neither becomes a suggestion on that piece alone.

**Single-valued kinds: medium only** ([0049](0049-tag-identity-aliases-and-relations.md) §8). Artists, people, characters and series take any number: two artists named are two suggestions. When a medium has several candidates and the runner-up has 0.5 or more, the kind is a **conflict**: no suggestion for it, one review item with every candidate and its evidence. With a weaker runner-up the best candidate goes on as above and the others are shown only as "disagreed" in its evidence. Conflicts are among known tags only: a new name is never a candidate of one, it goes to New names.

**Worked examples** (threshold 0.6):

| Evidence | Candidate | Sum | Result |
|---|---|---|---|
| A `.txt` sidecar alone says `hatsune_miku` | Character "hatsune miku" | rank 2: 0.8 | Suggestion, 80% |
| The name `evening_by_some-artist_d9ab0f8.png` (0.7) and a recorded referrer on `deviantart.com/some-artist/art/...` (0.9) | Artist "some-artist" | rank 3: 1 − 0.3 × 0.1 = 0.97, capped to 0.85 | Suggestion, 85%; a proposed tag first if no tag or alias has the name |
| XMP keyword `portrait` (0.7) and a `.json` sidecar tag `portrait` (0.8) | General "portrait" | 1 − (1 − 0.8)(1 − 0.7) = 0.94 | Suggestion, 94% |
| A `.json` sidecar says the artist is "alpha", the `.txt` beside it `artist:beta` | Artists "alpha" and "beta" | sidecar counts once per candidate: alpha 0.8, beta 0.8 | Two suggestions, 80% each: a collaboration, no conflict |
| A `.txt` sidecar says `photo` (0.8), the classifier illustration at 0.7 | Medium | photo 0.8, illustration 0.7 | Conflict "photo or illustration" |
| A Danbooru name `__hatsune_miku_vocaloid_drawn_by_x__<md5>` alone | Character "hatsune miku" | rank 3: 0.5 | Unsure, 50%; with the sidecar of example 1 too: 1 − 0.2 × 0.5 = 0.9, a suggestion |

### 3. Normalisation

- **A raw tag's key**: Unicode NFKC (full-width Latin and digits to their usual form, half-width katakana to full-width), then lower case as Go writes it, a leading `#` off, `_` read as a space, one space between words. `tagkey.Alias` (`internal/tagkey`, since `contracts` uses the standard library only) writes it, and a tag's `name_key` is the same NFKC and lower case (`tagkey.Fold`); existing aliases and `name_key`s are keyed again by a migration. Hiragana and katakana stay apart: they are different words.
- **A namespaced raw tag** (`artist`, `character`, `copyright`, `series`, `general`, `meta`; `cosplayer`, `model`, `person`) states its kind; `copyright` is a series, `cosplayer`, `model` and `person` a person. A text sidecar's `artist:name` is read the same way. A name without a stated kind is bare, and a new one's kind is guessed ([0049](0049-tag-identity-aliases-and-relations.md) §5).
- **The key is looked up by kind family** ([0049](0049-tag-identity-aliases-and-relations.md) §8): a stated identity kind (character, series, person, artist) finds the tag of that kind by name, then an other name whose tag is of that kind, nothing else; a stated descriptive kind (medium, subject, general, meta) finds the descriptive kinds the same way, its own first; a bare name finds the one tag of its name in any kind, else the other name in any kind, and a bare name in two kinds gives each, held at Not sure (section 2). A match is the canonical typed tag. A stated name that finds nothing is a new name of the stated kind, even when another kind has that name or other name.
- **An unknown key is a proposed tag**, a review item of kind `unresolved` ("New names") with its kind stated or guessed (`kind_source`), never a tag made silently. Its items are grouped across files by key, so one answer settles every file that carries it.
- **Ignored names**: "Not a tag" stores the key in a new table, and the merge drops it from then on. A short built-in list of sites' housekeeping tags (`highres`, `absurdres`, `commentary request`, `translated`, `bad id`, ...) is ignored as well; it lives in Go (`merge.Housekeeping`), so a new version of it needs no migration, and the table holds only the owner's answers: a name ignored, or a built-in name the owner stopped ignoring. The tag manager lists the ignored names with "Stop ignoring"; since which files carry an ignored name is not kept, "Stop ignoring" makes every library file due.
- **A Danbooru name's tag part** is matched greedily against the known keys, longest first; the words left over are dropped, not proposed: the splitting is a guess. A known artist's key in it is left out: the artist part of the name says who drew it. **A Zerochan name's tag** (`Jean.(Genshin.Impact).full.<id>`) is one name, dots read as spaces, and is never split: a known tag by its whole key, else a new name.

### 4. Site tag names go through review first

Names from sites (Pixiv tags, often Japanese; Danbooru tags in English with `_`) are proposed tags like any other unknown name. Once the owner maps one to a tag ("Another name for…", which adds an other name, refused with `alias_kind_mismatch` when a source stated the name as a kind outside the tag's family, [0049](0049-tag-identity-aliases-and-relations.md) §3) or makes a tag of it, it is matched without asking from then on, on every file. That list is the tag manager's site-tag mapping: its row "Names from sites" opens the review screen's New names, filtered to names that came with a site.

### 5. The evidence the merge reads in phase 3

| Evidence | Becomes |
|---|---|
| Sidecar raw tags | Tags of the namespace's kind, else of the kind the matched tag has |
| Sidecar, origin and name claims: the names | A candidate of the kind each states (artist, person; a site's account by the site's role, a bare name on a site with none), at the name's or the claim's confidence |
| The site of a file | No tag: it is the file's source, filtered by the sidebar and by `site:` |
| XMP subjects and IPTC keywords | Raw tags without a namespace |
| XMP, IPTC or EXIF creator | An artist candidate, trust 0.7 |
| IPTC Extension person shown | A person candidate, trust 0.7 |
| A Danbooru name's tag part | Raw tags, trust 0.5, known names only; it travels in the name claim's `tags` (the reading of sources, version 2, reads every file again for it) |
| A Zerochan name's tag | One raw tag, trust 0.5, a known tag or a new name; it travels in the name claim's `tag` |
| What the review screen shows as "Why" | Worked out again from the stored evidence by the same code (`merge.Candidates`), so nothing about the evidence is stored twice |
| PNG text: an AI image's prompt | **Not merged in phase 3.** It is indexed for text search. A prompt says what was asked for, not what the picture shows; split into tags it would bring dozens of unsure items per image. It comes back as supporting evidence with the tagger in phase 4: A1111 `parameters` up to "Negative prompt:", split at commas, weights `(word:1.2)`, brackets and `<lora:...>` taken off. ComfyUI's `prompt` is a graph and stays text only |
| Titles, descriptions, notes | Text search only |

### 6. When the merge runs

- **Per file**, as the background job `merge`, light like the reading of sources: in chunks, held by the owner's pause and the governor, library folders only. A file is due when a write of its evidence (the reading of sources, the probe, the drop of content evidence when its bytes change, a fold of a duplicate or a missing row) marks it in the same transaction, in a new table `merge_due`.
- **When the vocabulary changes** (an alias, a rename, a change of kind, a merge or a delete of a tag, a new or forgotten ignored name), the files it touches are due at once, at the front: those with suggestions or review items of the tag, or with New-name items of the key. An answer in the review screen sees its effect at once.
- **The whole library** when the rules change: the trust table, the thresholds or the normalisation have a version in the settings; a different version makes every library file due. That takes minutes at 150,000 files.
- **Events**: `tags.changed` with the files whose suggestions changed, after each chunk; the counts follow through `counts.changed` ([ADR 0051](0051-keep-the-last-count-recount-in-the-background.md)).
- The merge is pure Go over the file's evidence, the vocabulary and the rules (`internal/merge`, like `sources.Derive`); one store call per chunk of files (`SaveMerges`) replaces each file's suggested rows and review items as a whole in one transaction, and clears its mark only when no write marked it again meanwhile (`memlib`, `sqlitelib` and a shared test). A mark of a file outside the library folders is dropped when taken. It is deterministic: the tests run it twice.

### 7. Review items, and what the owner does with them

| Item | One at a time | In bulk |
|---|---|---|
| **Suggestion** (0.6 and up) | Confirm, Reject; in the viewer's panel as a suggested chip with its confidence | Grouped by tag: every file ticked; Confirm ticked, Reject ticked |
| **Unsure** (0.3 to 0.6) | The same | Grouped by tag, nothing ticked at first |
| **Conflict** (a medium) | "It is photo" (photo confirmed, the others rejected on the file), Neither (all rejected), Later | Grouped by the same set of candidates: one answer for every file of the group |
| **New name** | Create the tag (name as found, the kind stated or guessed, both editable; never an existing tag: a name a tag of that kind has is refused with `tag_name_taken` and the answer becomes "Another name for …"; the key kept as another name when ticked; a character with its series proposed), Another name for… (an other name, within the stated kind's family), Not a tag (ignored), Later | Several selected: Create as their kinds, Not tags |
| **Check again** | Keep, or Take off: a confirmed tag that lost its support when an other name was split off ([0049](0049-tag-identity-aliases-and-relations.md) §7) | Grouped by tag, nothing ticked at first |

- **A rejection is stored as rejected** ([0034](0034-tags-added-by-hand.md)), so the merge never suggests that tag on that file again, whatever new evidence comes.
- **A confirmation** turns the row confirmed and adds `manual` to its producers; the evidence stays and still shows.
- **Bulk is one call in one transaction**, however many files (review finding G8); the files whose conflicts it settled are merged again after.
- **A confirm or reject is not asked first**, however many files: it is one step of undo, and its toast has Undo ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §3).
- **Every item shows its evidence**, worked out from the stored evidence when shown: "Found from: sidecar (.txt), XMP keyword", the score and the rows that disagreed.
- **Per file**: selecting a file in the review screen shows all its items, and the viewer's panel shows its suggestions under the confirmed tags. It also lists, as "Ignored", the names of its evidence the merge drops as ignored, with their evidence and no score.
- **The values of a group**, all worked out from the stored suggestions, review items and reads of sources, with no schema of their own:
  - its percentage is the mean confidence of its files;
  - "Found from … on N" counts, for each producer, the files whose suggestion or item it supports (the producers kept on the row or on the item's candidates); the heading names the producer, not a sidecar's format or a metadata field, which only the evidence of one file shows;
  - a New name's site is the site most of its files came from (the last read of their sources), the first by ID on a tie, empty when none is known;
  - the screen's subtitle counts the files with anything waiting, each once.
- **Where it opens**: the sidebar row "To review" with the count (shown while there is something), a tab of its own like Duplicates; "Review this file" in the viewer's panel; the tag manager's suggested counts and "Names from sites".

#### Viewer panel

Drawn on board 39. For library files only ([0043](0043-sources-batches-and-file-identity.md)); outside the library folders, and in an excluded folder, the tags part says in one line that tags are suggested only there, and tags by hand work as before.

- **Under the confirmed tags and the field**, each only when it has something: Suggested, Not sure, Why, Conflict, New names, Ignored, then "Review this file". A file with nothing waiting shows one line saying so; a file the merge has still to read says it is not read yet.
- **A suggested chip** is dashed with its confidence; a Not sure one (30% to 60%) is the same, muted, and answered the same way. A click on the name confirms, the cross rejects; neither asks first. "Confirm all N" confirms every suggestion on the file in one call, leaving Not sure items out. The design system's Chip gets a press for this.
- **Why** is one fold under the suggestions, closed at first and remembered, one row per item in the review screen's words; a suggested chip's right-click menu has Confirm, Reject, Why, Manage this tag and Review this file.
- **A conflict** gets "It is …" for each candidate and Neither, no Later. **New names** get Create the tag and Not a tag in place; Another name for… opens the review tab on that name. **Ignored** is listed, folded, with nothing to answer.
- **"Review this file"** opens the review tab, or goes to it, on the group of the file's first item in the screen's order, with the file under the cursor. The browser's context menu does not have it.
- **Keys**: A confirms all suggested on the file; on a focused suggested chip, Enter confirms and Backspace rejects. Delete never rejects (it deletes the file in the viewer), there is no key to reject all, and none for "Review this file".
- **Go**: `ReviewAPI.ConfirmFile(file, tags)`, one call and one transaction for a file's suggestions (the review screen's "Confirm N suggested" uses it too), and `FileReviewDTO.Due`, true while the file waits for the merge.

### 8. Search

**The syntax**, parsed in Go so the command line and the MCP server share it ([0028](0028-command-line-and-mcp-server.md)):

| Typed | Finds |
|---|---|
| `golden armor` | Files with both words, as whole words in the indexed text; a file's name still matches any part of a word, as the filter does today |
| `arm*` | Words starting with "arm" |
| `"golden armor"` | The phrase |
| `-sketch` | Files without the word |
| `tag:rim_light`, `tag:"rim light"` | The tag, by name or alias, confirmed on the file |
| `-tag:wip` | Without the tag |
| `character:`, `series:` (or `copyright:`), `person:` (or `cosplayer:`, `model:`), `artist:`, `subject:`, `general:`, `meta:` | A tag of that kind; the keys are one table in Go (`search.TagKind`, over the sidecars' namespaces in `tagkey.NamespaceKind`), which the tag field's prefix reads too ([0049](0049-tag-identity-aliases-and-relations.md) §6) |
| `medium:photo`, `medium:art`, `medium:ai`, `medium:screenshot`, `medium:sketch` | A group of media (board 58: art is illustration, sketch, 3D render and pixel art; `search.MediumGroups`), or one medium tag by name or alias. A file's medium is its medium tag confirmed or, while it has none confirmed, suggested or Not sure (as "Tags in this view" counts a tag, board 53); the Medium section's counts are the files this filter shows; several `medium:` take the files of any of them, and a minus leaves one out |
| `site:pixiv`, `site:-` | A site; `-` is "not known" |
| `batch:"armor references"` | A batch by its label |
| `kind:video` | A kind of file, as the kind picker |
| `like:"a knight at dusk"` | Search by a sentence (phase 4d, board 73): the other terms narrow the files, the sentence orders the best 200 that fit it, through the meaning sources of [0059](0059-model-contracts-and-search-by-meaning.md); a chip "Looks like: …"; one at a time, no minus |

- **A completed `tag:`, `medium:`, `site:`, `batch:` or `like:` becomes a chip** in the field (on a space or Enter), as picking a tag from the list already does; a chip's cross takes it out. A name no tag has shows an error under the field and finds nothing.
- **A minus** counts before a word, a phrase, a tag (`-tag:`, `-artist:`, ...) and a medium (`-medium:`); a key that names no kind is a word; `site:`, `batch:`, `kind:` and `like:` have no negative form. A word without a letter or digit is left out: the index has nothing to find for it. The last `site:` and `batch:` count; several `kind:` add up, within the kinds the folder's picker shows.
- **A tag name** is looked up by name and alias in the form aliases are keyed in (NFKC, lower case, `_` as a space); when tags of several kinds have it, `tag:` finds a file with any of them, and `-tag:` a file with none. A batch is found by its label, in any case. A tag, batch or kind the library does not have is named back to the UI and the search finds nothing.
- **Suggested tags are not matched by `tag:`**; they are in the review screen until confirmed. Their words, from sidecars and metadata, are found as text.

**What is indexed**, in the contentless FTS5 table `search` (rowid = file ID), made again by a migration (it holds nothing yet) with the columns:

| Column | Text |
|---|---|
| `name` | The file name, split at `_`, `-`, `.` and case changes |
| `note` | The owner's note |
| `tags` | Names and aliases of the confirmed tags |
| `source` | Post title and caption, author, hashtags and site tags, from sidecar files |
| `meta` | Title, description, keywords and creator from XMP, IPTC and EXIF; PNG text, the prompt without the negative part |
| `sidecar` | The raw tags and text fields of the sidecar files |
| `caption` | Empty until the captioner (phase 5) |

- **Tokenizer**: `unicode61 remove_diacritics 2` over text Go has folded (NFKC, lower case: `tagkey.Fold`, the fold of tag keys, so search and tags agree, and full-width Latin is found by its usual form).
- **Japanese, Chinese and Korean** (phase 4e) are searched inside, without a dictionary, by overlapping pairs of characters. unicode61 would keep a run of kanji, kana or Hangul as one token, found only whole; so before writing a row Go writes each run of those scripts (Han, hiragana, katakana with its prolonged sound mark `ー`, Hangul: `contracts.IsCJK`) as its pairs and its last character alone, set apart by spaces, in the column it belongs to: "初音ミク" is "初音 音ミ ミク ク", "猫" is "猫" (`contracts.IndexForm`). Latin text is written as before; a run glued to Latin ("miku初音") is set apart from it. A typed run becomes the same pairs as one phrase (`SearchWord.Terms`, read by `Match`): "初音ミク" is `"初音 音ミ ミク"`, so any part of a run of two or more characters is found, and a longer query than the text finds nothing. The last character alone is in the phrase only when something follows the run in what was typed (there the run ends in the text too: "初音ミクv2"), not when the run ends it (the text may go on). A run of one character that ends what was typed is a prefix (`"猫"*`): it finds the pairs that character starts and a run that ends with it, so every character of a run is found alone. A prefix, a phrase, a minus and the best match work as for Latin words. Chosen over a parallel column (a phrase across Latin and CJK, or one ranked with the rest, would need two columns matched at once) and over FTS5's `trigram` tokenizer (it finds nothing for one or two characters, which most Japanese and Chinese words are, changes how Latin words match, and indexes all the text three times: 100 to 200 MB). The index grows by about one token per CJK character: a few MB at 150,000 files with Pixiv captions and site tags, 10 to 20 MB at most if every file had 100 such characters. Excerpts are found in the text as written (`search.IndexTokens` folds it piece by piece and keeps the offsets), so they show the original characters, half-width katakana included, and mark only the character searched for a lone one. The in-memory store matches the same form.
- **Size at 150,000 files**: about 300 bytes of text a file is 45 MB of text, which stays where it is (contentless); the index is about 25 to 50 MB. A trigram index over all the text would be 100 to 200 MB. Within the 100 to 150 MB [0017](0017-storage-layout-and-query-strategy.md) allows for the index and captions.
- **Kept in step**: every write that changes indexed text (a scan's new file or rename, a note, a confirmed tag put on or taken off, by hand or in review, a tag's rename, alias or merge, a read of sources, a probe) marks the file in `search_due` in its transaction. In `library.db` triggers do it (migration `20261127000020_search_index`), so a store method added later, the merge's among them, marks without asking; the store methods that bring a folder into the library or take it out (`SetLibrary`, `SetExcluded`, `MoveDir` to another parent) mark the files below it. A mark has a sequence number: one made while the indexer writes the row keeps the file due. The in-memory store finds the due files by a fingerprint of the same text. A background indexer (`app.SearchIndexer`), light and held like the merge, writes the rows of due library files 64 at a time and drops the rows of the others (`contentless_delete = 1` allows the delete); a purge deletes the row with the file, by a trigger. The setting `search.version` holds the version of the columns, the tokenizer and the way the text is made (`search.Version`); a different one empties the index and marks every file. While it is being filled, `search.index` and `LibraryAPI.SearchIndex` say how many library files it covers.
- **Only library files are indexed**. In a folder outside the library, the field matches names only, as now.
- **The MATCH expression** is built from the parsed terms, each quoted as an FTS5 string, and passed as one bound value; no input is joined into the SQL.

**The scope.** The field searches the open folder and everything below it, whether or not the expanded view is on; "Whole library" is one click away, in a strip under the toolbar that shows while a search is typed (This folder, And below, Whole library). A `site:` or `batch:` chip searches the whole library, as the sidebar's sites and batches do now (board 36). Clearing the search brings back the folder as it was shown. In the call, `Filter.scope` is `folder`, `below` (the default) or `library`; it counts while the text holds a search, or whenever the UI gives it.

**The order** stays the view's ([0035](0035-sorting-by-several-keys.md)); while words are searched, the sort picker also offers "Best match" (FTS5's `bm25`, which a contentless table gives), the key `match`. It is only ever the first key, the view's keys after it break its ties, and a file matched by its name alone comes after those the index ranks; it is never stored as a folder's order. Without words it is left out.

**Where it matched.** A contentless table cannot return text, so `highlight()` and `snippet()` are not available ([0017](0017-storage-layout-and-query-strategy.md)). For the rows on screen only, which the app fetches anyway, Go reads the stored text of the indexed fields, finds the typed words with the same folding and gives each row the field that matched and a short excerpt with the match's offsets (`LibraryAPI.Matches`: the field with the most of the words, the name last; at most 120 characters on one line; offsets in UTF-16 units, as the UI's strings count). The grid shows it as the tile's caption ("Title: Golden armor at dusk"), the details view as a column; the words matched are marked.

### 9. Tag manager

The second half of the tag manager ([0034](0034-tags-added-by-hand.md), board 32), drawn on board 38. Board 32's rules hold; this adds:

- **Two counts per tag**: the library files that have it confirmed (Files) and those that have it only suggested (Suggested). A suggested count, and "Review N suggested" on the chosen tag, open the review tab on that tag's group.
- **"On no file" and "Delete them all"** list and delete only tags no file has, confirmed or suggested: a tag with suggestions alone, such as one just made from a site name, is spared.
- **Possible duplicates**, a row under "Needs attention", list pairs of tags. A pair is alike when any of these holds:
  - the names are the same once folded (`tagkey`) and spaces, `_` and `-` are left out;
  - one tag's alias is the other's name;
  - the names are one edit apart, both of 6 or more letters.

  An other name pairs only tags of one kind. Two tags of different kinds with the same name are listed, except a person and an artist of one name, which are expected ([0049](0049-tag-identity-aliases-and-relations.md) §1); a tag's name that is an other name of a tag of another kind is not a pair but a row of "Other names to check". The app only points pairs out. A pair of one kind is merged either way (not asked first: the merge is one step of undo, 0046); a pair of two kinds offers **"Not the same"** first and "Change the kind and merge", one step, never a plain merge, into the tag on more files, or into the medium when one of the two is a medium: an older general or meta tag `ai-generated` pairs with the medium AI-generated ([0013](0013-categorisation.md)) and folds into it, its files then have the medium confirmed, its other names go with it, and nothing changes until the owner asks. "Not the same" is kept as the pair and holds until either tag is deleted or merged.
- **Names from sites**, a row with the count of new names that came with a site, opens the review tab on New names with the filter "From sites" (section 4); the filter's chip takes it off. A name mapped there is an alias like any other.
- **Other names** are shown and taken off on the chosen tag as in 0034, those mapped from a site among them, each with where it came from; "Other names to check" and "This is a different tag" are [0049](0049-tag-identity-aliases-and-relations.md) §7. Taking one off makes its files due for the merge (section 6).
- **Ignored names**, a row under "Needs attention", list the built-in names and the owner's, each saying which it is, with **"Stop ignoring"**, not asked first, for either; the library is merged again in the background (section 3). The owner can also add a name to ignore by hand, as "Not a tag" does.

Go calls this needs: a suggested count per tag in `TagAPI.Managed`; `TagAPI.Duplicates` (pairs with a reason code) and `NotDuplicates` with a table of the answered pairs; a site filter on `ReviewAPI.Groups` for new names and that count in `ReviewCount`; `ReviewAPI.Ignored` returning whether each name is built in; `DeleteEmpty` and the empty count sparing suggested tags.

### 10. Not in phase 3

| What | Where | Why |
|---|---|---|
| Tagger, classifier, matcher, search by description | Phase 4 | They need the models; the merge takes their evidence through the same formula |
| Prompts as evidence | Phase 4 | Only as support for the tagger (section 5) |
| Captions, `new_tag` items | Phase 5 | They need the language model server; the resolver writes no `new_tag` item: a name it maps nowhere stays a new name |
| Undo, the export, saved views, collections, the update path | Phase 3b | Split by the owner |
| Searching inside Japanese and Chinese text | Phase 4e (section 8) | Overlapping pairs of characters in the index; until then mapped site tags found those files |

**The leftover resolver** (phase 5, [0012](0012-evidence-and-merge-pipeline.md) step 3), built:

- **Leftovers** are a file's new names: its `unresolved` review items, by key. A file with one the description model in use has not answered gets a resolve job in the describe lane: from a cursor over the library, like the models' backlog, and again when the merge leaves it a new name not asked about (`Merge.Leftovers`). It runs with the description model, held and paused with it, waits for the server with its codes, and fails a file alone on `cut`, `unreadable` or `refused`.
- **The candidates** of a name (`merge.Alike`, `c.MaxLeftoverCandidates` = 8) are the known tags sharing a word with its key or one of its aliases' (a word of three letters or more, or not ASCII, and not a common English word), ranked by the share of words in common; a key equal once spaces and marks are taken out ranks first. A tag of a stated kind of another family is left out (`MayBe`). A name with no candidate is answered "none" without asking.
- **The question** is text alone: the names, each with its candidates by name and kind, and the file's description as context. The answer's JSON schema is an enum per name of its candidates and "none" (`ServerResolver`, prompt version 1), so it cannot invent a name; an answer outside the list fails the file as `unreadable`.
- **The evidence** is one row per file and model, kind `resolved`: the names answered with the tag each was mapped to, 0 for none, kept across runs so a name is asked once. The merge counts a mapping only while the key is still a new name of the file, as trust (0.75) × that name's own confidence, so a sidecar's name mapped gives 0.6, a suggestion, and a file name's 0.5 mapped gives 0.375, unsure. The new name stays for the owner beside it.

### Done when

Automated tests on synthetic files, like phase 2's, not a sample of real files: 500 files with sidecars, keywords inside them, known names and recorded origins

- get the expected suggestions, unsure items, conflicts and new names, and the same again after a second run;
- can be reviewed: one bulk confirm of a tag over 300 files is one call; a rejection is never suggested again; mapping a new name turns its items into suggestions on every file that has it;
- are found again by `tag:` and by words from their names, notes, sidecars and metadata, in the folder, below it and across the library; a Japanese site tag mapped to a tag is found by that tag.

## Agreed with the owner

Each as recommended; site tag names stay out of the vocabulary until the owner maps them (a later option: tags of the kinds character, series and artist made from a booru sidecar without asking). Searching inside Japanese and Chinese text was left for phase 4e.


1. The thresholds: suggestion at 0.6, unsure from 0.3.
2. The trust values and the caps per rank in section 2.
3. Site tag names through review first, rather than tags made from a booru sidecar's namespaces without asking.
4. AI prompts indexed for text only in phase 3, not merged.
5. The field searches the open folder and below by default, where the filter now follows the view (the folder alone unless expanded).
6. A file name still matches any part of a word, other text whole words only.
7. A bulk confirm or reject is not asked first; Undo in the toast instead (0046).
8. A built-in list of ignored housekeeping names.
9. "Best match" offered as a sort while words are searched.
10. The tag manager of section 9 and board 38: what makes two tags alike, "Not the same" kept, suggested tags spared by "On no file", ignored names added by hand and "Stop ignoring" not asked, "Names from sites" opening the review tab.

## Alternatives considered

- **A tag set by hand as evidence of rank 1**: a strong producer could still be outweighed by a later rule, and a rejection would be one more vote; going around the merge is simpler and was chosen in [0034](0034-tags-added-by-hand.md).
- **The highest rank wins, no combining**: agreement would count for nothing.
- **Plain noisy-OR without caps**: five weak names could beat a curated sidecar.
- **Creating unknown names as tags**: thousands of booru tags would fill the vocabulary unread.
- **An FTS table with content, for `snippet()`**: a second copy of all the text, against [0017](0017-storage-layout-and-query-strategy.md).
- **ICU tokenizer**: not in the pure-Go SQLite driver.
- **Search in a tab of its own**: the folder view already has the grid, the sort and the filter.

## Consequences

- New migrations: `merge_due`, `search_due`, the ignored names, an index of New-name keys to files, the `search` table made again, aliases keyed again with NFKC.
- `golang.org/x/text`, already shipped, is also used for NFKC; its row in the notices says so.
- A confirm or reject in review refits the tag's rule in phase 4 ([0044](0044-the-classifier-learns-rules-not-models.md)), so the review screen is where the classifier learns.
- An evidence write costs one more row (`merge_due`); the merge and the indexer run behind the backlog, so search covers new files a little after they are read.
- The design boards: review (board 4) and search (board 37).
