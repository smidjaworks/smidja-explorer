# Message catalogue

Every string the app writes, in one place ([ADR 0030](../../../docs/adr/0030-interface-languages.md)). English is the only language for now.

## Files

| File           | Holds                                                                                                                                                     |
| -------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `en.ts`        | The English catalogue. Its keys and the values in its texts are the type of every other language                                                          |
| `message.ts`   | What a message is, the types that read the values out of its text, and the pure functions: `render`, `interpolate`, `chooseText`, `pluralForm`, `namesOf` |
| `catalogue.ts` | `MessageKey`, `MessageValues`, `Catalogue`, `defineLanguage`, and the pure lookups `translate` and `textIn`                                               |
| `language.ts`  | The active language (a signal), `setLanguage`, the list `languages`                                                                                       |
| `format.ts`    | Dates, numbers and file sizes through `Intl`: `numberIn(locale, n)` is pure, `formatNumber(n)` uses the active language                                   |
| `index.ts`     | What views import: `t`, `textFor`, `errorText`, the formats and the language                                                                              |

## Rules

1. No string a user reads is typed into a view or a component: views call `t(key, values)`; components in `ui/` take their text through props.
2. A message is a whole sentence with named values (`{path}`). Never join pieces, never add a word to a translated text.
3. A count goes through plural forms (`{ one: "{count} file", other: "{count} files" }`), and a number, date or size through `format.ts`.
4. Call `t` while drawing, not at module level: a text read once does not follow the language.
5. What the user owns (names of files and folders, tags, notes) is shown as it is. English text is in sentence case.

## Adding a message

Add a line to `en.ts` under a dotted key, grouped with its screen:

```ts
"browser.empty.title": "This folder is empty",
"folder.opened": "Opened {path}",
"files.count": { one: "{count} file", other: "{count} files" },
```

The types follow from the text: `t("folder.opened", { path })` needs `path`, `t("files.count", { count: 3 })` needs a number, and `t("browser.empty.title")` takes no second argument. A wrong key, a missing value or an extra value does not compile. A number given as a value is written with the language's digit grouping.

Text chosen by a code from the Go side (an error code, a worker state, a file kind) gets a key that ends in the code: `error.busy`, `worker.state.ready`, `file.kind.image`. Read it with `textFor("worker.state." + code) ?? code`, or `errorText(err)` for an error: both give way to what the Go side sent when the catalogue has no such key or the message needs a value that did not come.

## Adding a language

1. Write `sk.ts` beside `en.ts`: `export const sk = defineLanguage({ ... })`. It must have every key of `en.ts`, a sentence where English has a sentence and plural forms where English has them (with the forms the language needs: `one`, `few`, `many`, `other`). A missing key, an extra key or a value name English does not have fails the type check.
2. In `language.ts`, add the code to `Language` and to `languages`.
3. In `index.ts`, add it to `catalogues`. The type check fails until it is there.

The setting that chooses the language, and reading the language of Windows, are not built yet.
