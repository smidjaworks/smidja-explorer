# 0030: The interface is ready for other languages

Status: Accepted. Adds to [0002](0002-go-wails-preact.md) and [0023](0023-ui-foundation-and-design-system.md).

## Context

The app ships in English but should take other languages later without a rewrite, which is cheap only when all text comes from one place, by key.

## Decision

The app ships in English and Czech (board 119); a further language is a new file and a choice in the setting, not a change to components.

- **All interface text is in a message catalogue in the UI.** `frontend/src/i18n/en.ts` holds every string under a key (`browser.empty.title`); views read it with `t(key, values)`. No user-facing string is typed into a component or view.
- **The catalogue is typed.** English defines the keys and each message's values; another language is a file of the same type, so a missing translation fails the type check.
- **Components in `frontend/src/ui` carry no text**; labels, including defaults such as a close button's, come through props.
- **Go and the worker send codes and data, not sentences.** An `APIError` carries a code (`not_found`), a `reason` (`folder_missing`, `path_not_full`) and the `values` its sentence needs (`path`, `detail`). The UI looks up the reason, then the code, then falls back to the English `Message`, which is also what the log gets. Screens branch on the code. Reasons are constants in `internal/api`; a new code or reason needs a message in the catalogue. Job states, kinds and worker states are codes too. Logs stay in English.
- **Whole sentences with named values**, never joined pieces; counts through plural rules (`Intl.PluralRules`).
- **Dates, numbers and sizes** are formatted with `Intl` for the active language, in one module.
- **The language is a setting**, Settings › Language in the App group after Appearance: Same as Windows (the default), English, Čeština, each language named in itself. Same as Windows reads Windows's display language through `contracts.Platform` (`DisplayLanguage`): Czech gives Czech, any other English. The choice is a file in the default data folder (`language.json`), not in `library.db`, so the start-up window reads it too; both windows read it before their first screen.
- **Two messages are written in Go, in English**: that the system has no web view, and why a start failed, with the log's folder. Both are a message box of the system, shown when there is no page to say it (`internal/app/feature/datafolder/webview.go`).
- **A change shows at once**, everywhere the window draws and in the tray's menu, whose text the UI sends Go again; no restart is asked. The start-up window follows from the next start. Windows's own dialogs are in Windows's language, the installer takes Windows's language ([0058](0058-release-installer-updates-and-languages.md)).
- **Dates, numbers and sizes follow the app's language**, not Windows's regional format.
- **The shipped names are translated while they are the shipped names.** The medium tags the library was seeded with (photo, sketch, ...) are shown in the app's language while a tag keeps its seeded name; the stored name and the classifier's phrase stay English, and search finds either name (`internal/search/shipped.go`, the index's text and the `tag:` and `medium:` terms). Renamed, a tag is the owner's and shown as written. The medium groups and the tag kinds are the app's words and translated; the search keys (`kind:character`, `width:`) stay English, so a saved view works in either language.
- **The models' words stay English**: the taggers' tag names and the descriptions a model writes.
- **Czech has four plural forms** (`one`, `few`, `many`, `other`), and every counted message carries them; a test holds the catalogue to `Intl.PluralRules`.
- **Claude translates**, with the glossary (`frontend/src/i18n/cs-glossary.md`), in the formal address (vy) and sentence case; every change that adds an English key adds its Czech one.
- **Names are sorted as the library sorts them** (the lower-case key), in either language.
- **Layout does not assume English lengths**: text may grow by 40 %; a control sizes to its text, wraps, or truncates with the whole text as its tooltip. No width is set for English; every board is checked once with the Czech text. Stylesheets use logical properties (`margin-inline-start`) so right-to-left stays possible.
- **What the user owns is never translated**: file and folder names, tags, aliases, notes, captions, source text. English text is sentence case.
- **A text that names a thing of Windows's has a Linux version.** Explorer, the recycle bin, `C:\`, an `.exe`, WebView2, This PC and Windows itself are said the Linux way (the file manager, the trash, `/home/you/Pictures`, WebKitGTK, Computer, the system) in a file per language holding only those keys (`frontend/src/i18n/linux/`), typed as a language is. `t` reads it when Go's `BootInfo.system` is `linux`, and the language's own text on Windows, on any other system and before Boot; Windows's texts do not change. Whole sentences, not a word put in: Czech declines the words. A test holds every text that names Windows's things to a Linux one, or to a reason it needs none.
- **No library.** `t` is our own small function (lookup, named values, plurals).

## Not decided here

- Translations compiled in or loaded from user-added files.
- Sorting names with Czech rules (`ch` after `h`) with `Intl.Collator`; later, if it is missed.
- The describer writing Czech, as a setting of its own.

The command line and the MCP server ([0028](0028-command-line-and-mcp-server.md)) answer in English whatever the window's language: their readers are tools and assistants. Logs and the export's file stay English too.

## Alternatives considered

Rejected: waiting until a language is wanted (everything touched later), a library from the start (i18next, Lingui, FormatJS; the catalogue moves into any of them later), text produced in Go, and translation inside the design system's components.

## Consequences

- Every piece of UI work adds a catalogue key instead of a string.
- Designs are drawn in English and checked once in Czech (`frontend/src/i18n/cs-long-strings.md` lists the labels that grow most).
