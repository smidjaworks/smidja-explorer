# 0084: The media source sidecar written by smidja downloader

Status: Accepted (the owner, 2026-12-18). Built: the format in smidja downloader; the read, the version rule and the file group in the app.

## Context

smidja downloader (the sister repository `../smidja-downloader`) is a Chrome and Firefox extension: the owner right-clicks an image on Twitter/X, ArtStation or Pixiv and it saves the image, or the whole post, with a file beside it saying where it came from. The app already reads same-named sidecar files as evidence of a file's source ([0009](0009-source-capture.md) step 5, [0043](0043-sources-batches-and-file-identity.md)), by well-known keys of any JSON or YAML (gallery-dl's among them), without knowing who wrote the file.

The downloader writes one format on purpose, with a JSON Schema. The app is its first reader, so where the contract lives, how it changes and what the app does with it are decided here.

## Decision

1. **The contract is the schema `media-source.v1`** in smidja downloader: `schema/media-source.v1.schema.json` (JSON Schema 2020-12, `$id` `https://smidja.app/schema/media-source.v1.schema.json`). It stays in that repository while the downloader is the only program that writes it; with a second writer it moves to a repository of its own. The app does not copy the schema.
2. **The file**: `<image name with its ending>.json` beside the image (`sea.jpg.json` beside `sea.jpg`), UTF-8 JSON, one object. Required: `format` (`"smidja-media-source"`), `version` (`1`), `site`, `postUrl`, `media` (`index`, the file's place in its post; `url`, where it was downloaded from), `savedAt` and `savedBy` (the program's `name` and `version`). Optional: `postId`, `author` (`username`, `displayName`, `url`), `title`, `description`, `tags` (each `name`, with `translation` and `kind` only where the site gives them), `postedAt`, and `details`, the fields only one site has, defined per site in the schema (ArtStation: `mediums`, `categories`, `software`). Times are Unix milliseconds; a field not known is left out, never empty. `site` is an ID of the app's site list (`twitter`, `artstation`, `pixiv`) or the host of another site.
3. **How it changes**: a field added keeps the version; a change of meaning is a new version in a new schema file (`media-source.v2`). The downloader changes the sidecar only with its schema, in the same commit, and its tests check what it writes against the schema.
4. **What the app reads** (`internal/sources`, through the general reader of [0009](0009-source-capture.md)):
   - **The lookup**: for each format (`.txt`, `.json`, `.yaml` or `.yml`) the image's whole name is looked for first (`sea.jpg.json`), then its name without its ending (`sea.json`), and the first file there is that format's one file. A stray `sea.json` thus never hides the downloader's file.
   - `postUrl` as the post's address, `site` as the site, `author.username` as the artist's account (a name of kind artist, stated), each tag's `name`, and its `translation` as the tag's pair. All of these are evidence with a sidecar's confidence (0.8, [0043](0043-sources-batches-and-file-identity.md)).
   - A tag's `kind` (`general`, `artist`, `character`, `copyright`) is taken as stated, as a Danbooru `tag_string_<kind>` key is: `copyright` is a series, and a tag stated general is never guessed to be the file's artist. Another value is ignored. Only a media source's tags state a kind; a `kind` in any other JSON is not read.
   - **The version**: a JSON file whose `format` is exactly `smidja-media-source` is read only when its `version` is the JSON number 1. Any other version (2, 0, a fraction, a string, none) refuses the whole file: nothing of it is read, not even the keys the general reader knows, as a new version is a change of meaning. It is still its format's one file, so `sea.json` is not read in its place. The source read logs it (area `sources`, a warning with the version as written and the path), once a pass for each version, so the owner learns the app needs an update rather than getting half-read evidence. Extensions given the file's sources (`file.sources`) do not get it either.
   - Any other JSON, YAML or text file is read by the general reader as before.
   - Everything else (`title`, `description`, `postedAt`, `media`, `savedAt`, `savedBy`, `details`) is kept in the file and not read; a field the app does not know is ignored.
5. **The sidecar is the owner's file**, never written or changed by the app. It joins its image's file group by its name ([0083](0083-file-groups.md)): the sidecars grouper takes `<whole name>.json`, `.txt`, `.yaml` and `.yml` as parts of a picture or a video beside them, so moving, copying, renaming or deleting the image in the app takes `sea.jpg.json` with it, and renaming `sea.jpg` to `wave.jpg` makes it `wave.jpg.json`. A file named without the image's ending (`sea.json`) is not grouped, as `sea.jpg` and `sea.png` could both own it. These endings are not companions (`contracts.CompanionSuffixes`): the app does not write these files, and with the grouper off they stay where they are.

## Consequences

- The downloader and the app are tied only by the schema: either can change on its own within a version.
- A test in `internal/sources` holds a `media-source.v1` sample to what the app reads (each kind, the translation, the author's account), refuses the other versions, and checks the whole name is looked for first; `internal/filegroups` tests which names join a group.
- Fields the app ignores today (the post's title and description, when it was posted, the ArtStation details) are there for later uses, such as search by the post's words, without a new version.
