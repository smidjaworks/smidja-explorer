# 0053: A tag says which files it is for

Status: Accepted. Adds to [0045](0045-phase-3-merge-review-and-search.md) §1 (the merge) and [0049](0049-tag-identity-aliases-and-relations.md) (what a tag holds).

## Context

The owner's item 8 of 2026-12-01: some tags only make sense on pictures ("still life", "pose reference"), others only on videos ("walk cycle", "timelapse"). The taggers and the classifier read pictures and frames alike, so a tag for pictures is suggested on videos and the reverse, and the owner rejects the same wrong suggestions again and again. Files already know what they are (`files.kind`: image, video, document, text, other); tags did not.

The owner decided on 2026-12-01 ([next phase](../next-phase.md), part 0): the field is called "Applies to" in the UI and `media` in the code, with the values any, image and video.

## Decision

**Each tag says which files it is for: any file (the default), images only or videos only. The merge never suggests a tag on a file it is not for. Nothing else changes: a tag set by hand stays where the owner put it, and search already filters by kind (`kind:video tag:x`).**

### 1. The field

- `tags.media TEXT NOT NULL DEFAULT 'any'`, checked to `any`, `image` or `video` (migration `20261207000010_tag_media`). Every tag there was is for any file, so nothing changes until the owner says otherwise.
- `contracts.Tag.Media` (`contracts.TagMedia`: `TagForAny`, `TagForImage`, `TagForVideo`); `""` reads as any. `PutTag` stores it with a new tag and never changes it on an existing one, like the description; `SetTagMedia` does, refusing any other value with `ErrBadTagMedia`.
- The undo log follows the column: the triggers of `tags` log `media`, so a change is undone and done again like any other change of a tag.
- A merge of two tags keeps the media of the tag kept.

### 2. Setting it

`TagAPI.SetMedia(tag, media)` writes it as one step of undo (`tag.media`). An unknown value is refused with `tag_media_unknown`, an unknown tag with `tag_unknown`; setting the value the tag has writes nothing and makes no step. `TagDTO.Media` carries it to the UI. The board that shows it ("Applies to" in the tag manager and the tag's menu) is drawn in design round A.

### 3. The merge

- `MergeInput.Kind` is the file's kind, read with its evidence.
- After the candidates are worked out, a known tag whose media does not fit the file is dropped (`merge.forKind`): a tag for images on a video, a tag for videos on an image. It becomes neither a suggestion nor an unsure item. A new name has no tag yet and is kept.
- A tag for images still fits a document, text or other file, and a tag for videos too: only the opposite kind is excluded. Documents and other kinds are not tagged by the models today; a third value can come when they are.
- "Why" in the review screen (`merge.Candidates`) still lists every candidate.

When the media changes, the merge reads the vocabulary again. From any to images or videos, only the files with a suggestion or item of the tag are merged again (`MarkMergeDueFor`), since only they can lose it. From images or videos to anything else, files that were left out may now fit, and every file is merged again (`MarkAllMergeDue`), as after an undo of a tag. Both are rare actions of the owner.

### 4. Export and import

The export writes `media` on a tag line only when it is not any (`"media": "video"`); the format stays version 2, since an older reader ignores the field. The import gives a new tag the file's media, and a tag here that is for any file takes the file's media; a value it does not know reads as any.

## Consequences

- The owner says once that "walk cycle" is for videos, and it stops coming up on pictures.
- A tag for images on a video can still be added by hand, and stays: the field steers suggestions, not the owner.
- Widening a tag merges the whole library again in the background; on 150,000 files that is a pass of the merge, held by the backlog like any other.
