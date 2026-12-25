# 0043: Sources, batches, file identity and duplicates

Status: Accepted. The rules phase 2 builds on; agreed with the owner on 2026-11-26. Settles the questions [0009](0009-source-capture.md) and [0024](0024-deleted-and-missing-files.md) left to a design note.

## Context

Phase 2 records where each file came from, groups downloads into batches, finds duplicates, and keeps a file's tags, note and sources when it is moved or renamed outside the app. Four rules were open: which missing file a new file is when several match, what splits a batch, which sites are recognised, and which copy of a duplicate set is suggested. The library holds about 150,000 files, most saved with the browser's "Save as".

## Decision

### File identity

**A new file is a missing file that came back when both have the same size and the same MD5.** The scan stores the size; the MD5 comes with the first read of the file, so the match runs then, once for each new file, and not when the folder is listed.

- **Who reads the MD5**: the worker's first probe, for the images it draws; Go's hasher (`internal/app/feature/thumbwork/hasher.go`) for every other file: videos, documents, PSDs and the other images the worker does not draw. The hasher streams the file read-only into MD5 in the background, held by the pause and the governor like the backlog, and stops within a 4 MB chunk. It hashes each file of the library folders up to 1 GiB (`thumbwork.PreHashLimit`; as sites and batches count them: marked or below a marked folder, not excluded; hidden files too) once, smallest first, and before them any new file, wherever it is, with the size of a missing file that has an MD5. It lists the library's files a thousand at a time from a cursor, the size and ID of the last one it hashed or could not read, through an index of the files with no MD5 (`files_unhashed`, by size and ID): a kick from a scan ends a pass after the file under way, and the next pass lists the new ones with a missing file's size again, then goes on from the cursor instead of listing every unhashed file again. Each pass counts what it has to read through the same index (`CountUnhashed`), so the Queue's line keeps its total. When the sweep reaches the end it starts again from the first, once in a pass, for the files found behind the cursor and those that could not be read. Both sides of a match need an MD5, and a missing file can no longer be read, so the library's files are hashed before they move. Once hashed, a file gets what a first probe gives: the match, and a new read of its sources when its name carries an MD5. A file whose size or modification time changed loses its MD5 and is hashed again. A library file over 1 GiB is not hashed ahead of a move, only on demand: when it is a new file with the size of a missing file that has an MD5, and then whatever its size.
- Only files marked missing, and not deleted in the app, are candidates; a file still at its path is never matched. The deletion counts ([0024](0024-deleted-and-missing-files.md)): a deleted row whose folder went is purged, never given to a new file.
- One candidate: the new file takes its row, with tags, note, sources, evidence and batch, at the new path.
- Several candidates (identical copies that went missing together): the first rule that leaves one wins.
  1. the same file name;
  2. the same name of the parent folder;
  3. the one that went missing most recently, by `files.missing_at`: the time of the marking that found it gone, the same for every row one marking found gone (a listing marks its vanished files and folders in one step), and cleared when the file is found again. Rows that went missing in the same marking stay tied. A file missing since before the time was kept has 0, which counts as unknown and older than any time known; several of them tie. The time a listing last saw the file (`seen_at`) is not used: it differs between any two folders listed apart, so it would almost never leave a tie for the owner.
- Still more than one: nothing is attached. The new file is listed with its candidates under the missing files, each with the time it went missing (`missing_at`, or the time it was last seen when that is 0), and the owner chooses which row it takes, or none.
- Comparing bytes cannot break the tie: a missing file is gone, and files with the same MD5 are the same bytes.

### Recorded origin and the site list

**The site of a file comes from what Windows recorded at download and from its name, read against one curated list of sites.** Nothing is fetched in phase 2.

- **Recorded origin**: the `Zone.Identifier` stream (`HostUrl`, `ReferrerUrl`), read in `internal/platform` as a background job after the scan. In practice browsers record the referrer as the site's root only (strict-origin), so a referrer names the site but almost never a post or an artist; the page patterns help only where a full page address was kept. On a sample of 3,000 files of a real library, 2,995 had a stream, all zone 3, and 97% of the referrers were origin-only.
- **The list** is one data file in the repository, built into the app. Each site has:
  - its hosts (`pixiv.net`, `i.pximg.net`);
  - patterns that turn a file name into a post where the name allows it (a Pixiv `123456789_p0.png` is artwork 123456789), with named groups for the post's address, the artist, an MD5, the tags of a Danbooru name (`tags`, split later against the known tags) and the one tag of a Zerochan name (`tag`, read whole); a group can be decoded (base 36, lower case, dots as spaces);
  - a test name for each pattern.
- **First sites**:

| Site        | Hosts                                                                                                    | From the name                                                                                                                                  |
|-------------|----------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------|
| Pixiv       | `pixiv.net`, `i.pximg.net`                                                                               | artwork ID (`<id>_p<n>`)                                                                                                                       |
| Twitter/X   | `x.com`, `twitter.com`, `twimg.com`, `t.co`                                                              | nothing: the names do not lead back to a tweet; the tweet and its author from a recorded `/<user>/status/<id>` page                            |
| Danbooru    | `danbooru.donmai.us`, `cdn.donmai.us`                                                                    | MD5 names, and `__<tags>_drawn_by_<artist>__<md5>`                                                                                             |
| ArtStation  | `artstation.com`, `cdna.artstation.com`                                                                  | nothing reliable                                                                                                                               |
| DeviantArt  | `deviantart.com`, `wixmp.com`                                                                            | deviation ID (`<title>_by_<artist>_d<base36>`)                                                                                                 |
| Pinterest   | `pinterest.com` and its country domains (`pinterest.de`, `pinterest.co.uk`, ...), `pin.it`, `pinimg.com` | nothing: hashed names; the pin from a recorded `/pin/<id>` page                                                                                |
| 35photo     | `35photo.pro`                                                                                            | nothing reliable                                                                                                                               |
| Zerochan    | `zerochan.net`                                                                                           | post ID and one tag (`<Tag.With.Dots>.full.<id>`: `Yae.Miko.full.<id>` is post `<id>` and the tag "Yae Miko")                                  |
| pixivFANBOX | `fanbox.cc`                                                                                              | nothing: the media address holds the post ID, but a post's address needs its creator (`<creator>.fanbox.cc/posts/<id>`), which is not recorded |
| Reddit      | `reddit.com`, `redd.it`                                                                                  | nothing: media IDs                                                                                                                             |
| Civitai     | `civitai.com`                                                                                            | nothing: image IDs or prompt text                                                                                                              |

- A new site is a new entry with its test names; the next build knows it, and files already scanned are read again in the background: each file keeps the version of the list (a hash of the file) it was read with.
- Each producer's claim carries its own confidence: a referrer 0.9, a host 0.8, a name pattern its weight in the list, a sidecar 0.8; agreeing claims combine as 1 − (1 − a)(1 − b). The site of a file is the one with the highest combined confidence. A name carrying an MD5 rises to 0.95 when the file's own MD5 is the same and loses half its weight when it differs; the file is read again once the worker gives its MD5.
- Images and videos are read; sidecar files and other files are not.
- **Sites and batches cover the library folders only**: the folders marked as library folders and those below them, less the excluded ones, as they are today. A folder the owner only browses is never read or grouped. A folder taken out of the library leaves the site counts and the batches at once; what was read of its files, their batches and labels are kept, hidden, and show again when it is put back.
- A match gives a `sources` row (site, and the post address and artist where known) and evidence ([0012](0012-evidence-and-merge-pipeline.md)).
- Same-named sidecar files (`.txt`, `.json`, `.yaml`) are evidence as [0009](0009-source-capture.md) says.
- **A read replaces what an earlier read of the same file found, and nothing else**: its links to posts never fetched, its recorded origin and its evidence. A link or an origin the file was given, by an import or by a removed copy folded into it, is marked so (`file_sources.kept`, `origins.kept`) and stays, as nothing on disk says it any more. Of the rows stored before the mark, only what a read can have made counts as the read's: the first link of the site it settled on, and an origin it wrote evidence of. The evidence of the origin, the name and the sidecar files is the read's alone and is made again by each. A post stored without an author takes the one a later read names.
- **Grouping is owed until it is done**: a pass stores that it reads files (`sources.owed`) before the first, and takes it back once they are grouped. A pass cut short in between leaves it, and the next groups the whole library.

### Batches

**A batch is a run of files saved close together, from one site, into one folder.** Each folder's files are taken apart from the other folders', in order of their creation time, which Windows sets when a download is written; files saved into another folder in between never split a batch. Within a folder a new batch starts when:

- more than 10 minutes passed since the folder's previous file; or
- the site changes from one known site to another.

A file with no known site does not break a batch; within the gap it joins the batch around it.

- New files are grouped as the scan and the watch find them; the existing library once, as a background job that can be paused.
- A file is in one batch at most. The owner labels a batch; a labelled batch is never split or merged by a later grouping, and a new file saved next to it starts a batch of its own.
- A file that takes a missing file's row, or the copy kept of a duplicate, leaves an unlabelled batch of a folder other than its own, which goes once empty. A labelled batch keeps it: the owner made that batch, and only the owner changes it.
- Files are grouped once their site is read. A grouping keeps a batch's ID for the group that holds most of its files.
- A file copied from another drive gets a new creation time and lands in a batch of the copy's day; a move on the same drive keeps it.

### Duplicates

- **Exact** duplicates share size and MD5; **near** duplicates are close in the perceptual hash ([`internal/phash`](../../internal/phash)).
- **The copy suggested to keep**: the largest file; then the one with tags or a note; then the oldest. The screen says which rule chose it.
- Removing a duplicate sends it to the recycle bin ([0033](0033-deleting-is-an-option-with-guards.md)) and moves its tags, note and sources onto the copy kept, with the owner's answers about it and other files (not a duplicate, not alike, not in one sequence) and its confirmed step of a sequence, unless the copy kept is a confirmed step already; a suggested or offered step is the finder's ([0061](0061-sequences-and-metadata-files.md)) and stays with the copy's row, for the finder to find the copy kept instead. "Keep all", "Don't remove" on one copy and "Not a duplicate" are remembered.
- **Near** is a distance of at most 6 bits (`dupes.NearDistance`). About half of the hash's 63 live bits are set for any picture, so two unrelated pictures differ in 6 bits or fewer with a chance of about 8e-12: some 0.1 pairs by chance among the 1.1e10 pairs of 150,000 files, where 8 bits would give 5 and 10 about 200. A resized, recompressed or slightly brighter copy stays within 4. A hash of 0, a plain picture, is never near.
- **The search** looks only at the library folders' files that have an MD5 (from the worker or the hasher) or a perceptual hash, on disk and not deleted. Exact copies are grouped by size and MD5. Near ones are found by multi-index hashing: the 64 bits are four 16-bit bands, and two hashes within 6 bits agree within one bit in some band, so each hash is compared only with those found at its own band values or one bit off (4 × 17 values): about 23 million comparisons for 150,000 evenly spread hashes instead of 11 billion, a quarter of a second. Groups are the files linked by pairs not answered. They are kept in memory, not in a database: each call reads the hashes and the answers, finds the pairs again only when the hashes changed, and cuts them into parts that no pair crosses, whatever the answers. An answer changes only the part its pairs are in, so only a part whose answers changed is grouped again; the rest are reused as they were, and the result equals finding every group from nothing.
- **The screen** (board 12) is a tab of its own, opened from a sidebar row shown while there are groups. Its list is found by the name of any copy, kept to one kind (the same file, the same picture) or to the groups with a copy in a library folder, and sorted by the copy suggested to keep, the number of copies or the largest copy within each kind (board 50); a page of it is read over all the groups found, in Go, with one read of the files and one of their tags. Counting the groups finds them all, a quarter of a second at 150,000 files when the hashes changed since the last count, so the sidebar counts at the start, after the walks end, at most once a minute while thumbnails are stored, and from each read of the list; the list is read again after each answer.
- **The answers** are kept per pair of files (`duplicate_answers`): "keep all" or "not the same". "Keep all" answers every pair of the group; "Don't remove" on one copy (board 51) answers "keep all" for that copy's pairs in its group as found then, and pressed again forgets them; "Not a duplicate" on one copy answers "not the same" for all of its pairs in the group, so a later search does not bring it back, and is refused for the same file (identical bytes are a duplicate by definition); a copy that also has a twin of the same bytes is answered for its other pairs only. A pair answered "not the same" is no link while its bytes differ; the same bytes are one whatever was answered, closed only by "keep all". A pair answered "keep all" still holds its group together, its copies shown as kept, and is not offered for removal by the whole-group move; a group whose links are all kept is not offered again, and a new copy brings it back with its new pairs, the kept copies shown as kept. Each answer on one copy is one step of undo ([0046](0046-phase-3b-views-undo-export-and-update-path.md)). No migration: the per-copy answers are rows of the same table. Rows keep their IDs when file identity gives a moved file its row back, so answers follow the file; they go with the row.
- **Pairs and chains**: a group is every file linked by pairs not answered "not the same", so near copies can chain (A like B, B like C) while A and C are more than 6 bits apart. Only the open pairs of the copy marked to keep go with the whole-group move; the others stay in the group, shown as staying. One copy can go to the recycle bin on its own ("To the recycle bin", board 51) when it is linked to the copy marked to keep by any pair, kept or not.
- **Several copies at once** (board 107): the copies of the group shown are picked as in the browse grid ([0060](0060-selecting-several-items.md)); the ring on a tile means picked, so the copy marked to keep shows its mark by its status and its place first. From two picked, the selection bar answers them: Don't remove these (`KeepCopies`, each as Don't remove on one copy; every copy picked is Keep all), Not duplicates (`NotDuplicates`, not for the same file, not the marked copy, never every copy), Move these to the recycle bin (`RemoveDuplicates` with the picked, asked first, not while the marked copy is picked) and Keep only these (`KeepOnlyCopies`: the picked are kept beside each other and every open pair of the mark that was not picked goes; copies kept before stay; when the marked copy is not picked, the mark goes to the first picked, named in the question). K, Delete and N act on the picked, else on the copy under the keys. Each bulk answer is one step of undo with one toast; nothing stays picked after an answer or when another group is chosen.
- **Removing the others** of a group takes each copy on its own: the delete switch is read again, **the copy kept must be on disk with the size and time of its row**, looked at right before each copy goes (`kept_changed` otherwise, for one copy, Keep only these and every group at once alike), the file must be as listed and, in the kept file's group as it is found at that moment (answers and library folders heeded), a pair of the copy kept, it goes through `Files.Trash`, and only then is its row folded into the kept one's (the fold `AttachFile` uses, the kept row winning a clash; the copy's jobs go). The copy's row stays, hidden and empty, until the purge. A refusal of the bin leaves that file and its row as they were; each file gets its own result. A fold sends `tags.changed` for the copy kept and a reset of `sources.changed`, and the kept file's sources are read again. One call is one step of undo, which has each copy's path as soon as the copy is in the bin, so a removal cut short can be undone too; the app's end waits for the copy under way and lets no other go. Undone, each copy comes back from the bin (`Files.Restore`) and, once one is back, the rows its fold wrote are put back; done again, each copy goes to the bin again after the same look at the copy kept, which each path of the step names: a copy whose kept one is gone, changed, no longer alike or, in a step recorded before the paths named it, not known stays and is listed as left; then the rows are folded again. The sources and the recorded origin a fold gave the copy kept stay on it when the removal is undone, as those an import added do ([0046](0046-phase-3b-views-undo-export-and-update-path.md)): they are not in the undo log.

### Done when

Both checks are automated tests on synthetic files, like the Done-when tests of phases 1b and 1c, not a sample of real files:

- files with recorded origins and known names come out as the right sites;
- renaming and moving a tagged folder outside the app loses nothing.

## Alternatives considered

- Comparing sampled bytes to choose among identical candidates: it cannot tell identical files apart.
- Attaching to the first candidate without asking: it could give one file's tags to another copy.
- A batch by time alone: two sites saved in one sitting would mix.
- A list of sites the owner edits in the data folder: left out until a site is needed between builds.
- A check of 200 real files: slow to repeat; synthetic files test the same rules on every build.

## Consequences

- A file moved in Explorer keeps its tags from phase 2 on, unless an identical missing copy leaves the choice to the owner.
- Every kind of file is matched: the worker reads the MD5 of the images it draws, the hasher that of the rest. Exact duplicates cover every kind for the same reason.
- The size limit's trade-off: a file over 1 GiB moved outside the app before it was ever hashed shows as one missing file and one new one, and exact duplicates leave out such a file unless it was hashed (on demand, as a new file).
- The hasher reads each of the library's other files up to 1 GiB once: a library with many videos costs one read of them, in the background, after the first start with it.
- Until its MD5 is read, a moved file shows as a new file without tags, and its old row as missing.
- Twitter/X, Pinterest, ArtStation and 35photo files get a site only from a recorded origin.
- Files copied between drives lose their batch time.
- Each new site is a change to the list with tests.
