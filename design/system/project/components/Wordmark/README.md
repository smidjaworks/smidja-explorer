The app's name and mark, wherever the product names itself: the site's bar and foot, the guide's head, About.

- The mark is the app icon, the loupe over pixel tiles (07, chosen 2026-12-08; `design/icons/README.md`), in its own four colours: the one place the chrome shows a colour that is not an image's.
- It is pixel art on a 16 px grid, so it is shown only at a whole multiple of it, never smoothed: 32px beside the `title`-sized name (2x), 48px at `lg` (3x), and 16px (1x) at `xs`, beside `body`-sized type in the window's TitleBar, the size Windows gives a window's icon in its title bar. 24px, the size the name's line would suggest, is 1.5x and blurs every edge; 16px is too small beside 15px type, so `xs` is only the title bar's. The box is the mark's size; the name's line is centred on it.
- `ground`: `light` (the version with the stone edge on the paper tiles) wherever the ground is light or unknown; `dark` only on a known dark ground, such as the dark taskbar.
- The name is in `text`, 600: smidja explorer, chosen 2026-12-08 (ADR 0064), written in lower case in every language, Czech too; every place it lands is this component, from the site's one setting.

## Props

| Prop     | Type                   | Notes                                                                                                                                                                                                                                    |
|----------|------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `name`   | `string`               | The product's name; default `smidja explorer`, as the window, the tray and the installer say.                                                                                                                                            |
| `mark`   | `ReactNode`            | Leave out: the app's mark is drawn, the loupe over pixel tiles (`design/icons/07-loupe-pixel.svg`). Give one only for a picture of the mark at another size.                                                                             |
| `ground` | `'light' \| 'dark'`    | `light` (default) for a light or unknown ground: the paper tiles keep their stone edge. `dark` only where the ground is known to be dark: the mark as picked (`07-loupe-pixel-on-dark.svg`).                                             |
| `size`   | `'xs' \| 'sm' \| 'lg'` | `sm` (default): `title` type, the mark 32px, in the site's bar and foot and the guide's head. `lg`: `display` type, the mark 48px, the home page and About. `xs`: `body` type, the mark 16px, in the window's TitleBar only (board 180). |
| `title`  | `string`               | Tooltip.                                                                                                                                                                                                                                 |

Mount it as `AtelierPaper.Wordmark`.
