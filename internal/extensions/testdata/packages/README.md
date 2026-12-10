# Shared package vectors

Small extension packages ([distribution §2](../../docs/distribution.md#2-the-package)), each good or wrong in exactly one way, and `verdicts.json` saying what a reader must answer for each: `accepted`, or refused with a stable `reason` code (the codes and their meanings are in its `reasons`). An accepted signed package names its signer's fingerprint in `key`, for a reader's "same publisher" check. Both the marketplace (smidja-marketplace, `internal/vectors`) and smidja explorer run these files, so the two never disagree on a package.

| File | What it is | Verdict |
|---|---|---|
| `good-signed.smidja-extension` | a good package signed by the test key | accepted |
| `good-unsigned.smidja-extension` | a good package, not signed | accepted |
| `good-other-key.smidja-extension` | a good package signed by the other test key: accepted, a reader's same-publisher check tells it from good-signed | accepted |
| `good-two-apps.smidja-extension` | extension.explorer.json and extension.notes.json agreeing on id and version | accepted |
| `good-icon-svg.smidja-extension` | an icon picture of its own, a clean SVG | accepted |
| `good-icon-png.smidja-extension` | an icon picture of its own, a 128 by 128 PNG | accepted |
| `changed-file.smidja-extension` | server.mjs changed after packing; the list and signature are the packer's | refused: `hash-mismatch` |
| `unlisted-file.smidja-extension` | extra.js is in the zip but not in the list | refused: `unlisted-file` |
| `missing-file.smidja-extension` | README.md is listed but not in the zip | refused: `missing-file` |
| `path-dotdot.smidja-extension` | an entry ../escape.txt, listed | refused: `path` |
| `path-absolute.smidja-extension` | an entry /absolute.txt, listed | refused: `path` |
| `path-backslash.smidja-extension` | an entry bin\tool.txt, listed | refused: `path` |
| `path-trailing-dot.smidja-extension` | an entry bin./tool.txt, listed: a part ending in a dot, which Windows drops | refused: `path` |
| `case-twin.smidja-extension` | readme.md beside README.md, both listed | refused: `case-twin` |
| `symlink.smidja-extension` | an entry link.txt that is a symbolic link to ../outside.txt, listed | refused: `link` |
| `list-crlf.smidja-extension` | META/files.sha256 with CRLF line endings, signed as it is | refused: `list-format` |
| `list-unsorted.smidja-extension` | META/files.sha256 not sorted by path, signed as it is | refused: `list-format` |
| `bad-signature.smidja-extension` | META/signature by the test key over other bytes than META/files.sha256 | refused: `signature` |
| `manifests-differ-id.smidja-extension` | extension.explorer.json and extension.notes.json differ in id | refused: `manifests-differ` |
| `manifests-differ-version.smidja-extension` | extension.explorer.json and extension.notes.json differ in version | refused: `manifests-differ` |
| `manifest-bad-version.smidja-extension` | extension.json's version is "1.0", not semantic | refused: `manifest` |
| `icon-missing.smidja-extension` | the manifest names icon.svg, which is not in the package | refused: `icon` |
| `icon-svg-script.smidja-extension` | icon.svg holds a script | refused: `icon` (an app shows the fallback) |
| `icon-png-not-square.smidja-extension` | icon.png is 128 by 96 px | refused: `icon` (an app shows the fallback) |

`iconFallback`: the package is refused only for its icon's picture. The marketplace refuses it; an app installing it from a file shows `icon.fallback` instead and says why in the review ([manifest §6](../../docs/core/manifest.md#6-the-schema-and-what-it-cannot-check)).

## How they are made

With smidja-marketplace beside this repository, at commit `7f0ea4c`:

```
go run ./cmd/mkt vectors -out ../smidja-extensions/testdata/packages
```

The output is deterministic (the packer's fixed entry times, keys from constant seeds), so running it again gives the same bytes. The keys in `verdicts.json` are **test keys**: their seeds are in the marketplace's source, so a package signed with them proves nothing. Do not edit a file here by hand; change the generator and run it again. `python tools/check.py` checks that `verdicts.json` lists exactly the files here and that an accepted package's explorer manifest passes the schema.
