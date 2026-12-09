How much is known of who made an extension: the one mark wherever an extension is named.

- Not signed (`warn` alert icon on `raised`), Signed (a key, the fingerprint in mono), Verified publisher (a shield, on `chip`), Reviewed (a check in `ok`, on `chip`), Signed by someone else (`danger` outline, an update refused).
- A level says who made the tool, never that it is good: its tooltip says what the level means in one line.
- Shown in the extensions list, the review before an install, the extension's page and the catalogue later.

## Props

| Prop     | Type                                                              | Notes                                                                                         |
|----------|-------------------------------------------------------------------|-----------------------------------------------------------------------------------------------|
| `level`  | `'unsigned' \| 'signed' \| 'verified' \| 'reviewed' \| 'refused'` | Default `unsigned`.                                                                           |
| `detail` | `string`                                                          | After the level in `mute`: the key's fingerprint, the publisher's name, the version reviewed. |
| `mono`   | `boolean`                                                         | The detail in mono, for a fingerprint.                                                        |
| `label`  | `string`                                                          | Replaces the level's word, for another language.                                              |
| `title`  | `string`                                                          | Tooltip: what the level means, in one line.                                                   |

Mount it as `AtelierPaper.TrustMark`.
