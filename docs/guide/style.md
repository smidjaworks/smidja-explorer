# User guide: style

How the user guide is written, illustrated and kept in two languages. The guide's chapters and articles are [outline.md](outline.md); the sample that sets the tone is [en/finding-sequences.md](en/finding-sequences.md). How it is drawn in the app and on the web is boards 138 to 145 (canvas page Guide and site), with the design system's Article, Callout, Figure and PageNav.

## Voice

- **Plain and short.** Write for an artist who knows Windows, not for a programmer. One idea a sentence; most sentences under 20 words. No jargon where a plain word does: "the steps of one drawing", not "an ordered image series".
- **Second person, present tense.** "You confirm the ones that are." In Czech the polite plural (vy), as the app (`frontend/src/i18n/cs-glossary.md`).
- **Sentence case** in titles, headings and everything else, as the app. Names the owner gave (folders, tags) and product names are written as they are.
- **Say what the app does, not how it is built.** No database, worker, embedding or ADR. "Models on your graphics card", not "ONNX Runtime with the CUDA provider". One article, How the app works out its suggestions, says how the app comes to an answer, for a reader who wonders why a suggestion turned up: what follows from what, in the same plain words ("a row of numbers"), never the parts it is built of.
- **Only what the version does.** An article describes the version in its header; nothing planned, nothing "soon".
- **Calm about risk.** Say what is remembered or cannot be undone, once, in a caution Callout; never alarm.

## An article

- **One file per article**, `docs/guide/<language>/<id>.md`, with a header: `id` (`guide.<file name>`, never changed: the app links to it), `title`, `chapter`, `lead`, `version` (the app version the text was checked against), `minutes`, `screens` (the boards it shows). The Czech file adds `translatedFrom` (below).
- **Title**: the task, as a gerund or a noun phrase: "Finding sequences", "Adding tags yourself". Not the screen's name alone.
- **Lead**: one or two sentences saying what the article lets you do; it is also what search results and Learn more show.
- **Sections**: an `h2` per task, three to six; `h3` only for Related. Each section starts with where it happens, then steps.
- **Steps**: a numbered list, one action each, in the order you do them, starting with the verb. What happens after is a sentence after the list, not a step.
- **Words on screen in bold**, exactly as the app writes them in that language, with their ellipsis and quotation marks: **Confirm sequence**, **Settings**, **Exclude from the library…**. Bold is for nothing else: a name an extension or the owner gave (a command of an extension, a tag) is not bold. A phrase with a number matches its template (**Make a sequence of 4** is `Make a sequence of {count}`); a name the app writes with a value after it may stand without it (**Conflicts** for `Conflicts {count}`); a path is its names joined by ` › ` (**Settings › Folders**) or each bold on its own.
- **Keys**: `<kbd>Ctrl</kbd>+<kbd>Z</kbd>` in a sentence, drawn as key Badges; two or more keys with what they do are a `keys` block, drawn as KeyHints:

  ````
  ```keys
  Up Down: The step before or after, in this sequence
  ```
  ````

  Key names as the app writes them (`Up`, `Esc`, `Ctrl`; in Czech `Šipka nahoru`, from the catalogue's `key.name` family); a line's keys are parted by spaces, or by ` / ` where a name has a space in it: `Šipka nahoru / Šipka dolů: …`).
- **Lists of pairs**: a `props` block, one `Label: value` a line, drawn as a PropertyList; a value in backticks (`` Both words: `golden armor` ``) is something to type and is set in mono. A `facts` block, `Label | value | note` a line, is drawn as Facts' rows: for a few things each with a sentence or two, such as when the app goes online and what it sends.
- **Callouts**: `> **Note**`, `> **Tip**` or `> **Caution: <title>**` and one to three sentences. At most one of each in an article, never two in a row. Caution only for what is remembered, costs a lot of time or space, or sends something.
- **Related**: two or three links at the end, to articles by file name; the app turns them into its ids, the site into its pages. A link to an article the outline has but nobody has written yet shows as its words until it is written.
- **Length**: three to five minutes of reading. Longer is two articles.

## Pictures

- **From the scratch library only.** Never the owner's files, folders, tags or names: the pictures come from the synthetic library (`cmd/synthlib`) run with `REFLIB_DATA` and `REFLIB_PLACES` set to scratch folders and `REFLIB_BACKGROUND=1` (docs/build.md). Folder and tag names in pictures are the scratch ones (Armor, Sketches, knight).
- **One picture per screen the article is about**, at most three an article, after the sentence that names the screen.
- **The window at 1,440 by 900, the Paper theme, at 100%**, cropped to the part that matters; a picture of a whole window only for Finding your way around.
- **Marks**: numbered in the order the text names them, at most five, said in the caption ("1 The suggestions… 2 The steps…").
- **Alt text**: what the picture shows, in a sentence.
- **One set per language**: `docs/guide/img/en/`, `docs/guide/img/cs/`, the same file names, each with the app in that language; taken again by hand when a screen changes.
- **A diagram** only where the text explains who calls whom (Writing an extension) or what follows from what (How the app works out its suggestions): drawn at the article's 680 px, in the Paper theme's colours, by a script over `design/scripts/guide_diagram.py`, one SVG a language in `design/guide-diagrams/`, and shown as a PNG of it at twice the size.
- PNG, no shadow or frame of its own: the Figure draws the frame.

## English and Czech in step

- **Every article in both languages**, the same file name, id, sections in the same order and pictures. English is written first; Czech is translated from it with the glossary (`frontend/src/i18n/cs-glossary.md`), not word for word: a Czech sentence may be ordered differently, but says the same.
- **`translatedFrom`** in the Czech header is the SHA-256 of the English article's body it was translated from. When the English changes, the Czech is out of step until it is translated again and its `translatedFrom` brought up to date.
- **Tests hold them in step** (`internal/productsite`, `internal/app/feature/guidetab`, `frontend/src/i18n/guidewords.test.ts`): every article in both languages; the same `h2` count; `translatedFrom` matching the English; every bold phrase found among the values of that language's catalogue (`en.ts`, `cs.ts`); every key name known; every picture present in both; every id the app links to (F1, Learn more) is an article. A release never ships one language behind the other.
- **A change to the app's words** that the guide names fails that test until the guide follows, in the same change.
- **The site** builds from the same files; nothing in the guide is written twice.
