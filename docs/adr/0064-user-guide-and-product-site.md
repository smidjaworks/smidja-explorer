# 0064: A user guide in the app and on the web, and the product's site

Status: Proposed (2026-12-04). The owner asked to "start preparing user guide, first design the UI for that and the site for the app/the product" and to go with the recommendations; boards 138 to 145 (canvas page Guide and site) are decided by recommendation, not built.

## Context

The app has grown past what a newcomer finds alone: library folders, Review, search by meaning and colour, duplicates, look-alikes, sequences, models, the Queue, the file log, `rl` and MCP. It will be shared with other artists (phase 8, [0058](0058-release-installer-updates-and-languages.md)), which needs a public page to download it from and a guide. Today help is the keyboard help (`?`, board 13) and the sentences on each screen.

## Decision

### The guide

- **One source, two places.** The guide is Markdown in `docs/guide/<language>/`, one file per article with a header (id, title, chapter, lead, version, minutes, screens); the app embeds it, and the site builds its guide from the same files. Its chapters are [docs/guide/outline.md](../guide/outline.md); how it is written, illustrated and kept in two languages is [docs/guide/style.md](../guide/style.md).
- **In the app, a tool tab** (Guide), one at most, kept across starts: the contents and its search at the left, the article at the reading width, On this page at the right (board 139). Reached by **Help**, a plain MenuButton at the toolbar's end (User guide, Keyboard shortcuts, What is new, The guide on the web, About), by **F1** at the article for the screen you are on, and by **Learn more**, one plain button with the help icon where a screen explains itself (board 138). Never a link inside a sentence ([0030](0030-interface-languages.md)).
- **Offline and versioned with the app**: the articles and their pictures are in the program, so the guide is the running version's and needs no network. The site shows the newest release's guide.
- **Search** inside the guide only, in the language read, case and diacritics ignored, done in Go over the embedded articles (board 141).
- **English and Czech in step**: every article in both; the Czech file names the English text it was translated from; a test fails when either lags, when a bold word on screen is not in that language's catalogue, or when an id the app links to is missing (board 142).
- **Pictures** from the scratch library only, never the owner's files, one set per language.

### The site

- A static site in Atelier Paper, the app's own look: home, features, the guide, download with system requirements and release notes, privacy, all in English and Czech (boards 143 to 145).
- It claims only what the offered version does, each claim resting on an ADR or the guide; the unsigned installer is said plainly with SmartScreen's words and the checksums.
- No cookies and no visitor counting.
- **The name and icon are not chosen**: every place they land is the Wordmark component (a dashed placeholder until then) or the site's one setting, so choosing them is one change.

### The design system

Nine components (Article, Callout, Figure, PageNav, Wordmark, SiteHeader, SiteFooter, FeatureBlock, DownloadButton), three icons (`help`, `menu`, `external`), the type styles `reading` (15/24) and `hero` (40/48), and the sizes `measure-text` (680px) and `site-max` (1200px). A key in an article stays the key Badge.

## Open

- Where the site is hosted and built (GitHub Pages from the repository is the simplest; it waits for the repository to be public under the app's name).
- The graphics memory the models need, to measure on request ([0039](0039-measuring-performance-on-request.md)), and whether Windows 10 is claimed.
- The script that makes the pictures, and the build and test of the guide, come with the code.

## Consequences

- A change to a screen's words or behaviour brings its article along in the same change, as the boards do; the test holds the bold words to the catalogue.
- The guide's text is part of the release: an untranslated article blocks it.
- The site is one more thing to keep true; the features page grows with the guide's chapters rather than on its own.
