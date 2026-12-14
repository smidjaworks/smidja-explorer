A picture seen whole over the window, as the site's screenshots are: fitted, or at its own size and moved by dragging.

- A modal over the window, as a Dialog: `panel`, `radius-lg`, `shadow-dialog`, `space-4` padding, never wider or taller than the window less `space-6` each side. The focus goes to the picture and back to what opened it.
- Head: the title in `label` weight, a SegmentedControl Fit and 100% (the viewer's words and keys), and a plain icon Button `close`. Under the head the stage on `raised`, `radius-md`; the caption under it in `mute`.
- Fit shows the whole picture, never past its own size; 100% shows its pixels, the stage scrolling, and a drag moves it (the grab pointer). A press on the picture turns between the two; F is Fit, 1 is 100%, the arrows scroll the stage, which takes the focus (`ring-inset`).
- Escape, Close or a press on the ground outside puts it away. It holds the picture alone: hotspots stay on the place's ImageMap. Nothing in it moves on its own.
- Opened from an ImageMap's zoom button (an image block's `zoom`); the one way the app shows an extension's picture larger.

## Props

| Prop          | Type                        | Notes                                                                                                                  |
|---------------|-----------------------------|------------------------------------------------------------------------------------------------------------------------|
| `src`         | `string`                    | The picture, from the app's own route.                                                                                 |
| `alt`         | `string`                    | What the picture shows: the image's name for a screen reader, and the title when none is given.                        |
| `width`       | `number`                    | The picture's own width in pixels: its size at 100%.                                                                   |
| `height`      | `number`                    | The picture's own height in pixels.                                                                                    |
| `title`       | `string`                    | In the head, in `label` weight: the place's heading. Default `alt`.                                                    |
| `caption`     | `string`                    | Under the picture in `mute`.                                                                                           |
| `actual`      | `boolean`                   | At its own size (100%) rather than fitted. Leave out to let it keep its own state; it opens fitted.                    |
| `onActual`    | `(actual: boolean) => void` |                                                                                                                        |
| `fitLabel`    | `string`                    | The first segment. Default `Fit`, as the viewer's.                                                                     |
| `actualLabel` | `string`                    | The second segment. Default `100%`, as the viewer's.                                                                   |
| `sizeLabel`   | `string`                    | Names the segments, as the viewer's: `Size of the picture`.                                                            |
| `closeLabel`  | `string`                    | Names the close button and is its tooltip. Default `Close`.                                                            |
| `onClose`     | `() => void`                | Close, Escape, or a press on the ground around it. The parent takes it away and the focus goes back to what opened it. |
| `tone`        | `string`                    | For a board without a picture: the stage's colour.                                                                     |

Mount it as `AtelierPaper.Lightbox`.
