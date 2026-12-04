The one way to download the app: what it is over its version and size.

- The `accent` fill and `on-accent` words, `radius-md`, the download icon at 20px: the site's one primary action, as a primary Button is a view's.
- Two lines: the label in 600, the detail under it in `count` size. The detail always says the version and the size, so nobody downloads blind.
- One per page at `lg`; the portable zip and older versions are `md` or plain links beside it.

## Props

| Prop      | Type           | Notes                                                                                              |
|-----------|----------------|----------------------------------------------------------------------------------------------------|
| `label`   | `string`       | What you get: `Download for Windows`.                                                              |
| `detail`  | `string`       | Under it, smaller: the version, the kind of file and its size (`Version 0.9 · installer · 41 MB`). |
| `href`    | `string`       | The file's address.                                                                                |
| `size`    | `'lg' \| 'md'` | `lg` (default): the hero and the download page. `md`: in a release's notes.                        |
| `onClick` | `() => void`   |                                                                                                    |

Mount it as `AtelierPaper.DownloadButton`.
