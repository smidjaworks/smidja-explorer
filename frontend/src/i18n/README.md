# Message catalogue

Every string the app writes, in one place ([ADR 0030](../../../docs/adr/0030-interface-languages.md)). English and Czech. Settings › Language chooses (board 119): Same as Windows, the default, reads Windows's display language from Go; `uilanguage.ts` reads the choice before the first screen and shows a change at once. The medium tags the library was seeded with are shown in the app's language while they keep their seeded name (`shipped.ts`).

| File                 | Holds                                                                                                                                                                                        |
|----------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `en.ts`              | The English catalogue. Its keys and values are the type of every other language                                                                                                              |
| `cs.ts`              | The Czech catalogue; `cs.test.ts` holds it to the keys, values and plural forms, `cs-glossary.md` to its terms                                                                               |
| `linux/en.ts`, `linux/cs.ts` | The texts that differ on Linux: only the keys whose text names a thing of Windows's, each said the Linux way; `linux.test.ts` holds every such key to one |
| `system.ts`          | The system whose texts are shown (a signal), `setSystem` from Boot's code; Windows's until Boot answers and on any system but Linux |
| `message.ts`         | What a message is, the types that read the values out of its text, and the pure `render`, `interpolate`, `chooseText`, `pluralForm`, `namesOf`                                               |
| `catalogue.ts`       | `MessageKey`, `MessageValues`, `Catalogue`, `defineLanguage`, `defineOverrides`, and the pure lookups `translate` and `textIn`                                                                                  |
| `language.ts`        | The active language (a signal), `setLanguage`, `languages`, the choices and `languageOf` (a choice and Windows's language to a language)                                                     |
| `format.ts`          | Dates, numbers, sizes and the order of names through `Intl`: `numberIn(locale, n)` is pure, `formatNumber(n)` uses the active language; `compareText` sorts names as the app's language does |
| `index.ts`           | What views import, each reading the active language's catalogue as the system writes it: `t`, `textFor`, `errorText`, `namesAndMore`, the formats and the language                                                                                                 |
| `guidewords.test.ts` | Holds every bold phrase of the user guide's articles (`docs/guide`) to a text of that language's catalogue (board 142)                                                                       |
| `unused.test.ts`     | Fails on a key of `en.ts` that no code reads; a family built in a way it cannot see goes in its commented list                                                                               |

## Rules

1. No string a user reads is typed into a view or a component: views call `t(key, values)`; `ui/` components take text through props.
2. A message is a whole sentence with named values (`{path}`). Never join pieces or add a word to a translated text.
3. Counts go through plural forms (`{ one: "{count} file", other: "{count} files" }`); numbers, dates, sizes and lists through `format.ts` (`formatList`, never `join(", ")`), names put in order by `compareText`, never a bare `localeCompare`; the first names of a longer list through `namesAndMore`.
4. Call `t` while drawing, not at module level, or the text will not follow the language.
5. What the user owns (file and folder names, tags, notes) is shown as it is. English text is sentence case.
6. Where a few words are set in several sentences, they are one family and each sentence around them is a message of its own with a named value: why work is held or stopped is `hold.<code>` and `stop.<code>` (Go's reason codes), set in `hold.held` ("Held: {why}"), `stop.stopped`, a line of Recent activity or a fact of the Queue, all through `holds.ts`.

## Adding a message

A line in `en.ts` under a dotted key, grouped with its screen:

```ts
"browser.empty.title": "This folder is empty",
"folder.opened": "Opened {path}",
"files.count": { one: "{count} file", other: "{count} files" },
```

The types follow from the text: `t("folder.opened", { path })` needs `path`, `t("files.count", { count: 3 })` a number, `t("browser.empty.title")` no second argument. A wrong key, a missing or an extra value does not compile. A number value is written with the language's digit grouping.

Text chosen by a code from Go (an error code, a worker state, a file kind) has a key ending in the code: `error.busy`, `worker.state.ready`, `file.kind.image`. Read it with `textFor("worker.state." + code) ?? code`, or `errorText(err)` for an error; both fall back to what Go sent when there is no key or a value is missing.

## A text on another system

A text that names a thing of Windows's (Explorer, the recycle bin, `C:\`, `.exe`, WebView2, This PC, Windows itself) has its Linux text under the same key in `linux/en.ts` and `linux/cs.ts`, declared with `defineOverrides`: the whole sentence said the Linux way, with the same values and plural forms (the type check holds both). Czech "koš" is Linux's word too, so a Czech text that only says it needs none. `t`, `textFor` and `formsFor` read it when Boot says the system is `linux`.

## Adding a language

1. Write `<code>.ts` beside `en.ts`, as `cs.ts` is written: `export const cs = defineLanguage({ ... })`, with every key of `en.ts`, a sentence where English has one, and plural forms where English has them (with the forms the language needs: `one`, `few`, `many`, `other`). A missing or extra key, an unknown value name or a value English names left out fails the type check.
2. In `language.ts`, add the code to `Language` and `languages`.
3. In `index.ts`, add it to `catalogues`; the type check fails until it is there.
4. Add `settings.language.choice.<code>` (the language named in itself) and `settings.language.chosen.<code>`, and the Go side's choice in `internal/api/language.go` and `internal/app/feature/datafolder/language.go`.
5. Check every screen in the new language: text may grow by 40 % ([ADR 0030](../../../docs/adr/0030-interface-languages.md)).
