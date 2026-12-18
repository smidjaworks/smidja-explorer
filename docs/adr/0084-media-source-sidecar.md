# 0084: The media source sidecar written by smidja downloader

Status: Accepted (the owner, 2026-12-18). The format is built in smidja downloader; the app reads most of it through its general sidecar reader, and the two rules marked "to build" below are not built yet.

## Context

smidja downloader (the sister repository `../smidja-downloader`) is a Chrome and Firefox extension: the owner right-clicks an image on Twitter/X, ArtStation or Pixiv and it saves the image, or the whole post, with a file beside it saying where it came from. The app already reads same-named sidecar files as evidence of a file's source ([0009](0009-source-capture.md) step 5, [0043](0043-sources-batches-and-file-identity.md)), by well-known keys of any JSON or YAML (gallery-dl's among them), without knowing who wrote the file.

The downloader writes one format on purpose, with a JSON Schema. The app is its first reader, so where the contract lives, how it changes and what the app does with it are decided here.

## Decision

1. **The contract is the schema `media-source.v1`** in smidja downloader: `schema/media-source.v1.schema.json` (JSON Schema 2020-12, `$id` `https://smidja.app/schema/media-source.v1.schema.json`). It stays in that repository while the downloader is the only program that writes it; with a second writer it moves to a repository of its own. The app does not copy the schema.
2. **The file**: `<image name with its ending>.json` beside the image (`sea.jpg.json` beside `sea.jpg`), UTF-8 JSON, one object. Required: `format` (`"smidja-media-source"`), `version` (`1`), `site`, `postUrl`, `media` (`index`, the file's place in its post; `url`, where it was downloaded from), `savedAt` and `savedBy` (the program's `name` and `version`). Optional: `postId`, `author` (`username`, `displayName`, `url`), `title`, `description`, `tags` (each `name`, with `translation` and `kind` only where the site gives them), `postedAt`, and `details`, the fields only one site has, defined per site in the schema (ArtStation: `mediums`, `categories`, `software`). Times are Unix milliseconds; a field not known is left out, never empty. `site` is an ID of the app's site list (`twitter`, `artstation`, `pixiv`) or the host of another site.
3. **How it changes**: a field added keeps the version; a change of meaning is a new version in a new schema file (`media-source.v2`). The downloader changes the sidecar only with its schema, in the same commit, and its tests check what it writes against the schema.
4. **What the app reads** (`internal/sources`, through the general reader of [0009](0009-source-capture.md); its `stem.json` and `name.json` lookup already finds `sea.jpg.json`):
   - `postUrl` as the post's address, `site` as the site, `author.username` as the artist's account (a name of kind artist, stated), each tag's `name`, and its `translation` as the tag's pair. All of these are evidence with a sidecar's confidence (0.8, [0043](0043-sources-batches-and-file-identity.md)).
   - **To build:** a tag's `kind` (`artist`, `character`, `copyright`, `general`) is taken as stated, as a Danbooru `tag_string_<kind>` key is today.
   - **To build:** a file whose `format` is `smidja-media-source` with a `version` above the one the app knows is not read; the source read logs it by its version, so the owner learns the app needs an update rather than getting half-read evidence.
   - Everything else (`title`, `description`, `postedAt`, `media`, `savedAt`, `savedBy`, `details`) is kept in the file and not read; a field the app does not know is ignored.
5. **The sidecar is the owner's file**, never written or changed by the app. It is not yet part of its image's file group ([0083](0083-file-groups.md)): the sidecars grouper takes `.xmp` and `.reflib.json` only, so moving or renaming the image in the app leaves `sea.jpg.json` behind. Whether the grouper takes it too is open.

## Consequences

- The downloader and the app are tied only by the schema: either can change on its own within a version.
- A test in `internal/sources` should hold a `media-source.v1` sample to what the app reads, once the two rules above are built; until then the general reader's tests cover the keys it shares with other sidecars.
- Fields the app ignores today (the post's title and description, when it was posted, the ArtStation details) are there for later uses, such as search by the post's words, without a new version.
