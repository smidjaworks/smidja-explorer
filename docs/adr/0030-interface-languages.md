# 0030: The interface is ready for other languages

Status: Accepted. Adds to [0002](0002-go-wails-preact.md) and [0023](0023-ui-foundation-and-design-system.md).

## Context

The app ships in English but should take other languages later without a rewrite, which is cheap only when all text comes from one place, by key.

## Decision

English is the only language shipped for now; a second language is a new file and a setting, not a change to components.

- **All interface text is in a message catalogue in the UI.** `frontend/src/i18n/en.ts` holds every string under a key (`browser.empty.title`); views read it with `t(key, values)`. No user-facing string is typed into a component or view.
- **The catalogue is typed.** English defines the keys and each message's values; another language is a file of the same type, so a missing translation fails the type check.
- **Components in `frontend/src/ui` carry no text**; labels, including defaults such as a close button's, come through props.
- **Go and the worker send codes and data, not sentences.** An `APIError` carries a code (`not_found`), a `reason` (`folder_missing`, `path_not_full`) and the `values` its sentence needs (`path`, `detail`). The UI looks up the reason, then the code, then falls back to the English `Message`, which is also what the log gets. Screens branch on the code. Reasons are constants in `internal/api`; a new code or reason needs a message in the catalogue. Job states, kinds and worker states are codes too. Logs stay in English.
- **Whole sentences with named values**, never joined pieces; counts through plural rules (`Intl.PluralRules`).
- **Dates, numbers and sizes** are formatted with `Intl` for the active language, in one module.
- **The language is a setting**: "Same as Windows" by default, read before the first screen; hidden until a second language exists.
- **Layout does not assume English lengths**: labels may grow by a third; a control sizes to its text or truncates with a tooltip. Stylesheets use logical properties (`margin-inline-start`) so right-to-left stays possible.
- **What the user owns is never translated**: file and folder names, tags, aliases, notes, captions, source text. English text is sentence case.
- **No library for now.** `t` is our own small function (lookup, named values, plurals); a library is considered with the first translation.

## Not decided here

- Which languages, and who translates them.
- Translations compiled in or loaded from user-added files.
- Whether the app's shipped tag and category names ("Photo", "Art") are translated; decided with tags in phase 3.
- Sorting names with `Intl.Collator` against SQLite's order; the library sorts by the lower-case key today.
- The output language of the command line and MCP server ([0028](0028-command-line-and-mcp-server.md)).

## Alternatives considered

Rejected: waiting until a language is wanted (everything touched later), a library from the start (i18next, Lingui, FormatJS; the catalogue moves into any of them later), text produced in Go, and translation inside the design system's components.

## Consequences

- Every piece of UI work adds a catalogue key instead of a string.
- Designs are drawn in English; tight boards should be checked with longer labels.
- The first translation, Slovak or Czech, is planned for phase 8 ([0058](0058-release-installer-updates-and-languages.md)).
