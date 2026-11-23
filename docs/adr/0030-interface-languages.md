# 0030: The interface is ready for other languages

Status: Accepted (2026-11-23), at the owner's decision. Adds to [0002](0002-go-wails-preact.md) and [0023](0023-ui-foundation-and-design-system.md).

## Context

The app is written in English and the plan said "English only". The owner wants it to support several languages later: not now, but without a rewrite when the time comes.

Adding languages late is expensive when text is spread through components, built by joining pieces, or produced by the Go side and the worker. It is cheap when every piece of text the app writes comes from one place and is looked up by a key. The UI is being rebuilt from reusable components now, so this is the moment to set the rules.

## Decision

English is the only language shipped until a later phase. From now on the code is written so that a second language is a new file and a setting, not a change to components.

- **All interface text lives in the UI, in a message catalogue.** `frontend/src/i18n/en.ts` holds every string the app writes, under a key (`browser.empty.title`). Views read text with `t(key, values)`. No string a user reads is typed into a component or a view.
- **The catalogue is typed.** The English catalogue defines the keys and the values each message takes. A missing key or a missing value is a type error; another language is a file of the same type, so a missing translation fails the type check instead of showing a blank.
- **Reusable components carry no text of their own.** A component in `frontend/src/ui` takes its labels through props. Where it needs a default (a close button's label), the caller passes it.
- **Go and the worker send codes and data, not sentences.** An error reaches the UI as a code with its values (`not_found`, the path); the UI picks the words. The English `Message` of an `APIError` stays for the log and as a fallback when the UI does not know a code. Job states, kinds and worker states are codes too. Log files stay in English.
- **Messages are whole sentences with named values**, never joined pieces, because word order differs between languages. Counts go through plural rules (`Intl.PluralRules`), not `n + " files"`.
- **Dates, numbers and sizes are formatted with `Intl`** for the active language, in one module, not by hand in components.
- **The language is a setting**: "Same as Windows" by default, or one chosen from the languages the build has. It is read before the first screen is drawn. Until a second language exists the setting is not shown.
- **Layout does not assume English lengths.** Labels may grow by about a third; a control sizes to its text or truncates with the full text in a tooltip. Stylesheets use logical properties (`margin-inline-start`, not `margin-left`) so right-to-left stays possible, though no right-to-left language is planned.
- **What the user owns is never translated**: file and folder names, tags, aliases, notes, captions and source text are shown as they are. Sentence case is the rule for English text; each language follows its own convention.
- **No library for now.** `t` is a small function of our own: a lookup, named values, plural forms. A library is considered when the first translation is made and its needs are known.

## Amendment, 2026-11-23: reasons

The error codes are few and each covers several sentences, so an `APIError` also carries a `reason` (`folder_missing`, `path_not_full`) and the `values` its sentence needs (`path`, `detail`). The UI looks up the reason, then the code, then shows the English message. Screens still branch on the code. The reasons are constants in `internal/api`; a new one needs a message in the catalogue.

## Not decided here

- Which languages, and who translates them.
- Whether translations are compiled into the app or loaded from files a user can add.
- Names of typed tags and categories the app ships (for example "Photo", "Art"): whether they are translated for display or kept as data. To be decided with tags in phase 3.
- Sorting names by the rules of the language (`Intl.Collator`) against the order SQLite returns. The library sorts by the lower-case key today.
- The command line and the MCP server of phase 7: their output language.

## Alternatives

- **Do nothing until a language is wanted**: no work now, but every component, error and format call is touched later, and joined strings have to be rewritten one by one.
- **A library from the start** (i18next, Lingui, FormatJS): plurals and formats come ready, but it is a dependency and a build step for one language, and the choice is better made when the needs of a real translation are known. The catalogue shape chosen here moves into any of them.
- **Text produced in Go**, with a Go catalogue: one place for errors, but the language would have to be sent with every call, and the UI would still need its own catalogue for everything else.
- **Translating in the design system's components**: fewer props, but the components would depend on the app's catalogue and stop being reusable.

## Consequences

- A small cost on every piece of UI work from now on: a key in the catalogue instead of a string in place.
- The strings already in the views move to the catalogue in phase 1a, with the first components.
- Error codes become part of the UI's contract: a new code needs a message in the catalogue.
- Designs are drawn in English; a board with tight text should be checked with longer labels.
- The first translation is planned with phase 6 and later.
