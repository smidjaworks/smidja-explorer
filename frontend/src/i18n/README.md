# Message catalogue

Every string the app writes, in one place ([ADR 0030](../../../docs/adr/0030-interface-languages.md)). English is the only language; there is no setting to choose one and the language of Windows is not read.

| File | Holds |
|---|---|
| `en.ts` | The English catalogue. Its keys and values are the type of every other language |
| `message.ts` | What a message is, the types that read the values out of its text, and the pure `render`, `interpolate`, `chooseText`, `pluralForm`, `namesOf` |
| `catalogue.ts` | `MessageKey`, `MessageValues`, `Catalogue`, `defineLanguage`, and the pure lookups `translate` and `textIn` |
| `language.ts` | The active language (a signal), `setLanguage`, `languages` |
| `format.ts` | Dates, numbers and sizes through `Intl`: `numberIn(locale, n)` is pure, `formatNumber(n)` uses the active language |
| `index.ts` | What views import: `t`, `textFor`, `errorText`, the formats and the language |

## Rules

1. No string a user reads is typed into a view or a component: views call `t(key, values)`; `ui/` components take text through props.
2. A message is a whole sentence with named values (`{path}`). Never join pieces or add a word to a translated text.
3. Counts go through plural forms (`{ one: "{count} file", other: "{count} files" }`); numbers, dates and sizes through `format.ts`.
4. Call `t` while drawing, not at module level, or the text will not follow the language.
5. What the user owns (file and folder names, tags, notes) is shown as it is. English text is sentence case.

## Adding a message

A line in `en.ts` under a dotted key, grouped with its screen:

```ts
"browser.empty.title": "This folder is empty",
"folder.opened": "Opened {path}",
"files.count": { one: "{count} file", other: "{count} files" },
```

The types follow from the text: `t("folder.opened", { path })` needs `path`, `t("files.count", { count: 3 })` a number, `t("browser.empty.title")` no second argument. A wrong key, a missing or an extra value does not compile. A number value is written with the language's digit grouping.

Text chosen by a code from Go (an error code, a worker state, a file kind) has a key ending in the code: `error.busy`, `worker.state.ready`, `file.kind.image`. Read it with `textFor("worker.state." + code) ?? code`, or `errorText(err)` for an error; both fall back to what Go sent when there is no key or a value is missing.

## Adding a language

1. Write `cs.ts` beside `en.ts` (Czech, the first planned, phase 8): `export const cs = defineLanguage({ ... })`, with every key of `en.ts`, a sentence where English has one, and plural forms where English has them (with the forms the language needs: `one`, `few`, `many`, `other`). A missing or extra key, or an unknown value name, fails the type check.
2. In `language.ts`, add the code to `Language` and `languages`.
3. In `index.ts`, add it to `catalogues`; the type check fails until it is there.
