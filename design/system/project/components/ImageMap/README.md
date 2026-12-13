A picture an extension made, with places on it to press, scaled with the picture.

- The picture fills the place's width and keeps its shape; hotspots scale with it, in the picture's own pixels.
- At rest a hotspot is a fine `panel` edge; under the pointer it takes an `accent` edge and a light veil, and a tooltip names it, with the file's preview when it names a file.
- Each hotspot is a button, in the order the extension gives them: Tab goes through them, Enter, Space or a click presses, the keyboard's focus is a 3px `accent` edge on its shape. A press on a hotspot does not reach what holds the picture, so the place can take a press on the picture itself.
- Never a picture from an outside address: the app serves the extension's bytes from its own route.

## Props

| Prop        | Type                                                                             | Notes                                                                                                                                                                                     |
|-------------|----------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `src`       | `string`                                                                         | The picture the extension made, from the app's route.                                                                                                                                     |
| `alt`       | `string`                                                                         | Required by the block: what the picture shows.                                                                                                                                            |
| `width`     | `number`                                                                         | The picture's own width in pixels: the hotspots' coordinates are in these.                                                                                                                |
| `height`    | `number`                                                                         | The picture's own height in pixels.                                                                                                                                                       |
| `hotspots`  | `{shape: 'rect' \| 'poly', coords: number[], label: string, preview?: string}[]` | Places to press: `rect` `[x1, y1, x2, y2]`, `poly` `[x, y, …]`. `preview`, a CSS background shown over the label in the tooltip: the thumbnail of the file it names, a colour on a board. |
| `hovered`   | `number`                                                                         | For a board: the hotspot under the pointer.                                                                                                                                               |
| `focused`   | `number`                                                                         | For a board: the hotspot with the focus ring.                                                                                                                                             |
| `onHotspot` | `(index: number) => void`                                                        | A press, Enter or Space on a hotspot.                                                                                                                                                     |
| `tone`      | `string`                                                                         | For a board without a picture: the stage's colour.                                                                                                                                        |
| `caption`   | `string`                                                                         | Under the picture in `mute`.                                                                                                                                                              |
| `children`  | `ReactNode`                                                                      | For a board without a picture: drawn on the stage.                                                                                                                                        |

Mount it as `AtelierPaper.ImageMap`.
