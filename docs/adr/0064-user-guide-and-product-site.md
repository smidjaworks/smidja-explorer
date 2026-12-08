# 0064: A user guide in the app and on the web, and the product's site

Status: Accepted. The owner asked to "start preparing user guide, first design the UI for that and the site for the app/the product" (2026-12-04), for "a project site with a good design and screenshots of the app" and "the user guide on the site" (2026-12-08), and to go with the recommendations. Boards 138 to 145 and 164 to 166 (canvas page Guide and site) are decided by recommendation. The site and the guide on the web are built (`cmd/site`); the Guide tab in the app (boards 138 to 142) is not built yet.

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

- A static site in Atelier Paper, the app's own look: home, screenshots, the guide, download with system requirements and release notes, privacy and picture credits, all in English and Czech, the Czech under `cs/` at the same paths (boards 143 to 145, 164 to 166). The features page of board 144 waits until the guide has articles in most chapters; the header says Screenshots meanwhile.
- **Built by `cmd/site`** (`wails3 task site`, into `bin/site`) from `site/` (the setting `site.json`: the name, the version, the release's files; the sentences of the site's own pages in `text/<language>.json`; Download and Privacy as Markdown in `pages/<language>/`; the screenshots in `img/<language>/`; `credits.json`) and from `docs/guide`, never a second copy of the guide's text. `internal/site` reads them through `fs.FS` and returns the files; the command writes them.
- **The guide on the web** shows only the articles written in both languages, in the outline's order, with Previous and Next across them; a link to an article the outline has but nobody has written yet is drawn as its words. The Markdown's parts are the design system's components: `> **Note**`, `> **Tip**` and `> **Caution: …**` a Callout, a picture alone in its paragraph a Figure, a `keys` block KeyHints, `props` a PropertyList, `facts` the Facts, `<kbd>` a key Badge. Anything else (raw HTML, another quote, a link to a file the outline does not have) fails the build.
- **Search** on the site is a small script over `guide/search.json`, which the build writes: titles, leads, section headings and text in the language read, case and diacritics ignored, the start of words. Without script the field is hidden and every page still works.
- **Styled by the app's own files**: `frontend/src/ui/tokens.css`, `components.css` (the design system's stylesheet) and the Geist fonts, copied as they are; `site/assets/site.css` only places the components on the page, with tokens. The site's icons are the design system's shapes, held to `Icon.tsx` by a test. No request leaves the site: no cookies, no visitor counting, no font or script from elsewhere.
- **Relative links throughout**, so the same files work under any address. **Hosting: GitHub Pages, from the branch `gh-pages`**, filled from the build's output and never from `docs/` on main; the address is `<user>.github.io/<repo>` until a domain is chosen (then a `CNAME` file in `site/` is all it takes). `wails3 task site:pages` builds the site into `bin/gh-pages`, a worktree of the local branch `gh-pages` (made the first time with no history of main), and commits it there; it never pushes. Publishing is `git push origin gh-pages` by the owner, and the repository's Pages setting pointed at that branch once ([docs/build.md](../build.md#the-site)).
- **The pictures** are the app itself at 1,440 by 900 on a demo library of public-domain (CC0) works from the Cleveland Museum of Art's Open Access collection, with the steps of two drawings and a few copies made from them; never the owner's files, folders or tags. Every picture is listed with its maker, date and source on the Picture credits page.
- It claims only what the offered version does, each claim resting on an ADR or the guide; the unsigned installer is said plainly with SmartScreen's words and the checksums. Until a release is published, the download page says so in place of the buttons.
- **The icon and the name are chosen**: the Wordmark holds the app's mark (`design/icons/07-loupe-pixel.svg`, the loupe over pixel tiles, chosen on 2026-12-08), which is also the site's favicon, drawn with crisp edges; `cmd/site` reads it. The name, chosen on 2026-12-08, is **smidja explorer**, written in lower case as the owner's smidja studio and smidja search, in every language (Czech keeps it untranslated: it is a name). It is in the Wordmark from the site's one setting (`site/site.json`), the window's title, the tray, the installer, Windows' lists and the guide; the program is `smidja-explorer.exe`, the installer `smidja-explorer-<version>-amd64-installer.exe`, the portable folder and zip `smidja-explorer`, the MCP server's name and the public JSON's `app` `smidja-explorer`, the requests to the internet say `smidja-explorer`. In Go the names are `instance.Title` and `instance.AppName`.
- **The earlier working name stays where a change would break a library or a copy already running**: the data folder `%LOCALAPPDATA%\reflib` and its bootstrap file, the `REFLIB_*` variables, the files beside the pictures (`.reflib.json`, `reflib-sidecar`, `reflib-sequence`, the XMP namespace `http://reflib.invalid/ns/1.0/`), `.reflib-part`, the names of the data folder's own files, the Go module `reflib`, the worker `rlworker.exe` and the command line `rl.exe`; and the single-instance lock and the pipe (`instance.Name`, `reflib-<hash of the data folder>`), so the new installer's helper, `rl` and a second start still find and quit a copy of an earlier version.
- **A version before the name is moved, not left beside**: the installer finds it by its uninstall entry (`Reference library`), installs into its folder (the default models folder may be there), deletes `reflib.exe` and its shortcuts (a desktop shortcut is made again), moves its start with Windows (`Run` value `reference-library`) to `smidja-explorer`, removes WebView2's `%APPDATA%\reflib.exe` and the old entry. The app at each start moves a `Run` value that starts `reflib.exe` beside it to itself (`Platform.MoveAutostart`), for a portable copy unpacked over an earlier one. No release went out under the old name, so no copy looks for a `reflib-<version>` installer.

### The design system

Nine components (Article, Callout, Figure, PageNav, Wordmark, SiteHeader, SiteFooter, FeatureBlock, DownloadButton), three icons (`help`, `menu`, `external`), the type styles `reading` (15/24) and `hero` (40/48), and the sizes `measure-text` (680px) and `site-max` (1200px). A key in an article stays the key Badge.

## Open

- The app's name and a domain for the site.
- The graphics memory the models need, to measure on request ([0039](0039-measuring-performance-on-request.md)), and whether Windows 10 is claimed.
- The screenshots of the screens that need a model (Review, find similar, descriptions, faces), once the demo library has their models; the viewer's and the duplicates' screenshots.
- The Guide tab in the app, its build and the test of the bold words against the catalogue.

## Consequences

- A change to a screen's words or behaviour brings its article along in the same change, as the boards do; the test holds the bold words to the catalogue.
- The guide's text is part of the release: an untranslated article blocks it.
- The site is one more thing to keep true; the features page grows with the guide's chapters rather than on its own.
- A test of `internal/site` fails when an article written in English has no Czech, when the Czech's `translatedFrom` is not the English body's SHA-256, when their sections or pictures differ, when an id is not `guide.<file name>`, when the outline's "written" marks or chapters are out of step, or when any link of the built site leads nowhere.
