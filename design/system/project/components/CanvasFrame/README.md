The frame around an extension's own canvas component: the one place a picture is not drawn by the system.

- A fine `line` edge and `radius-md` round content the system did not draw; nothing of the app sits on it but the corner name.
- The extension's name in the bottom right corner while the pointer is over it, so the owner always knows whose it is.
- The focus inside rings the frame; keys stay in it until Escape, which gives the focus back to the place (said bottom left while focused).
- It grows only to the place's limit; past it, a `warn` line at the foot and the component scrolls in itself.

## Props

| Prop         | Type        | Notes                                                                                 |
|--------------|-------------|---------------------------------------------------------------------------------------|
| `children`   | `ReactNode` | On a board, a picture of the extension's component; in the app, its sandboxed iframe. |
| `height`     | `number`    | The component's height in px, 40 to 2,000. Default 320.                               |
| `from`       | `string`    | The extension's name, shown in the corner while the pointer is over it.               |
| `hovered`    | `boolean`   | For a board: the pointer over it.                                                     |
| `focused`    | `boolean`   | The focus is inside: the `ring` on its edge.                                          |
| `escapeHint` | `string`    | While focused, bottom left: `Esc gives the focus back`.                               |
| `resizing`   | `boolean`   | For a board: the component asked past the place's limit; a `warn` line at the foot.   |

Mount it as `AtelierPaper.CanvasFrame`.
