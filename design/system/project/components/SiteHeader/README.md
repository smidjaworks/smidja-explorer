The site's top bar: the wordmark, the pages, the other language, Download.

- A `panel` bar on the `bg` page, its content at most `site-max` (1200px) wide, centred; `space-3` by `space-6` padding.
- The pages are plain links 32px tall; the current one `chip` and 600, as the app marks the current item. One primary button, Download.
- The other language is one link in its own words, to the same page in that language; never a flag.
- Narrow (under 640px): the wordmark, the language and a menu button; the pages open under the bar as a column. Download is the page's own DownloadButton there.

## Props

| Prop            | Type                         | Notes                                                                                                                              |
|-----------------|------------------------------|------------------------------------------------------------------------------------------------------------------------------------|
| `wordmark`      | `ReactNode`                  | A Wordmark, at the left; it links to the home page.                                                                                |
| `links`         | `{label, href?, current?}[]` | The site's pages: Features, Guide, Download, Privacy. The page you are on is `current`: a `chip` fill and 600, and `aria-current`. |
| `navLabel`      | `string`                     | Names the pages' list.                                                                                                             |
| `languageLabel` | `string`                     | The other language in its own words (`Čeština` on an English page, `English` on a Czech one); a link to the same page in it.       |
| `languageHref`  | `string`                     |                                                                                                                                    |
| `languageLang`  | `string`                     | The other language's code, for the link's `lang`.                                                                                  |
| `downloadLabel` | `string`                     | The one primary button, `Download`, at the right; left out on the download page itself.                                            |
| `onDownload`    | `() => void`                 |                                                                                                                                    |
| `narrow`        | `boolean`                    | Below the `narrow` breakpoint: the pages fold into a menu button at the right, opened under the bar; Download moves into the page. |
| `open`          | `boolean`                    | The narrow menu open, for a still board; leave out to let it keep its own.                                                         |
| `onToggle`      | `(open: boolean) => void`    |                                                                                                                                    |
| `menuLabel`     | `string`                     | Names the menu button: `Pages`.                                                                                                    |

Mount it as `AtelierPaper.SiteHeader`.
