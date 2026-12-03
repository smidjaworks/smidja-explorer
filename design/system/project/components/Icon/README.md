The stroke icons the interface uses, the icons a pin in the sidebar can take, and the viewer's tools.

- 16px, 1.5px stroke, round caps, in the colour of the text beside it.
- Decorative by default (hidden from screen readers). Give a `label` only when no text says the same.
- The icons a pin can take, in the IconPicker's order: folder, star, heart, bookmark, pin, image, images, palette, brush, pencil, user, users, camera, film, book, flag, tag, box, home, download, cloud, sparkle, eye, layers.
- The viewer's tools: rotate-left, rotate-right, flip-horizontal, flip-vertical, zoom-in, zoom-out, full-screen, exit-full-screen.
- find-similar: a picture with a magnifier, the Find similar button on a tile (GridTile's `action`) and wherever Find similar is an icon.
- A tag's kind, beside the tag's name where kinds are mixed (Tags in this view, the tag manager's kinds, Choose tags), one icon per kind and the same everywhere: character mask, series book, person user, artist pencil, subject target, general tag, meta info; a medium takes its group's icon (Photo camera, Art brush, AI-generated sparkle, Screenshot image), as the Medium section shows it, and the kind Medium as a whole (the tag manager's list of kinds) brush. mask, target and info are drawn for the kinds.
- pause and play are the two faces of a pause toggle (a JobCard's own Pause and Resume): two bars, and a right-pointing triangle on the same 3.5 to 12.5 height, starting where the pause's first bar is.
- One icon is filled: heart-filled, the heart of a pressed toggle (a picture in favourites). It is the heart's outline, filled in the same colour.
- Need an icon that is not here? Draw it on the same 16px grid with the same stroke; never use emoji or a filled set.

## Props

| Prop | Type | Notes |
|---|---|---|
| `name` | `IconName` | search, close, folder, check, chevron-down, chevron-right, chevron-left, arrow-left, arrow-right, arrow-up, plus, pause, play, lock, tag, image, trash, pin, star, heart, heart-filled, bookmark, images, palette, brush, pencil, user, users, camera, film, book, flag, box, home, download, cloud, sparkle, eye, layers, rotate-left, rotate-right, flip-horizontal, flip-vertical, zoom-in, zoom-out, full-screen, exit-full-screen, alert, file, find-similar, mask, target, info, minimise, maximise. |
| `size` | `number` | Default 16. |
| `label` | `string` | Only when the icon stands alone and carries meaning. |

Mount it as `AtelierPaper.Icon`.
