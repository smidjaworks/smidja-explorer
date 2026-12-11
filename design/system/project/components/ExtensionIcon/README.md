An extension's mark wherever the extension is named: an icon of the system, or the extension's own picture.

- The manifest's `icon` is a name of the system's icons, or `{"file": "icon.svg"}`, a picture in its package (SVG or PNG, square, at most 64 KiB, a PNG at least 128 px), signed with its other files.
- Only where the extension as a whole is named: the extensions list, the review before an install or an update, its page, a BlockFrame's head, the catalogue. Its commands, menu entries and the icons inside its views stay icons of the system, so menus and panels keep one look.
- 16 and 20 px: the mark alone, in line with the name. 24 px and up: on a `radius-sm` tile, `chip` behind an icon of the system, `panel` with a `line` hairline behind a picture, so a row of marks lines up and a white picture still has an edge.
- The app draws a picture as an image, never inline: an SVG with a script, an outside reference or `foreignObject` fails the app's check. A picture that fails or does not load shows the system's icon the manifest also names (`extension` when none).
- Decorative beside the name; give `label` only where the mark stands alone.

## Props

| Prop     | Type                               | Notes                                                                                                                                                                                                     |
|----------|------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `name`   | `IconName`                         | An icon of the system, by name, as the manifest's `icon` names it. Default `extension`; also the fallback when `src` fails.                                                                               |
| `src`    | `string`                           | The extension's own picture, when the manifest's `icon` is `{"file"}`: SVG or PNG from its package, checked by the app and served from the app's own route, never an outside address.                     |
| `size`   | `16 \| 20 \| 24 \| 32 \| 48 \| 64` | 16 in a row, a menu and a frame's head; 32 on the extension's page, in a review and in Installed's list; 48 on a card of the catalogue; 64 on a large card of Discover's gallery (board 225). Default 16. |
| `failed` | `boolean`                          | For a board: the picture failed the app's check or did not load, so the system's icon is shown.                                                                                                           |
| `label`  | `string`                           | Alternative text; without it the mark is decorative, as the name always stands beside it.                                                                                                                 |
| `title`  | `string`                           | Tooltip, for a board's note.                                                                                                                                                                              |

Mount it as `AtelierPaper.ExtensionIcon`.
