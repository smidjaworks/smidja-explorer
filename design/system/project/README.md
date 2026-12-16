# Atelier Paper

The look of a desktop file explorer and reference-image library. The interface is monochrome so that the only colour on screen comes from the images.

## Principles

- **The images are the colour.** No hue in the chrome. Emphasis is a black fill, not a brand colour.
- **Panels on a ground.** The window is a grey ground (`bg`) carrying white rounded panels (`panel`) with an 8px gap. Panels have no border and no shadow.
- **Three steps of depth, no more.** `panel`, then `raised` for fields and wells, then `chip` for tags and the selected item.
- **Dense, but calm.** 13px body text, 32px controls, 32px rows. Space separates groups; lines are rare.
- **State is said in words.** `warn`, `ok` and `danger` colour a word or an icon and never stand alone.

## Colour

| Token                      | Use                                                                   |
|----------------------------|-----------------------------------------------------------------------|
| `bg`                       | Window ground                                                         |
| `panel`                    | Sidebar, grid, inspector, toolbar, dialogs                            |
| `raised`                   | Address bar, search, note field, segmented-control track              |
| `chip`                     | Tags, filter chips, selected row, quiet buttons                       |
| `line`                     | Dividers; dashed outline for suggested or pending items               |
| `text` / `mute`            | Primary and secondary text                                            |
| `accent` / `on-accent`     | Primary button, selection ring, active marker                         |
| `warn`, `ok`, `danger`     | Paused or conflict; ready or confirmed; failed or delete              |
| `mark`                     | Behind the words a search matched (Marked); the words take `text`     |
| `thumb-cool`, `thumb-warm` | Image placeholders; the slate and clay an owner may give a pin's icon |

There are two themes with the same token names: Paper (light, the default) and Graphite (dark).

## Type

Geist for text, Geist Mono for counts and key hints. Both are Google Fonts.

- `title` (15/22, 600) for section and day headings.
- `body` (13/20) for everything else; `body-strong` for the current item and file names.
- `label` (12/16, 600, in `mute`) for group labels in the sidebar and inspector.
- `count` (mono 12) for every number that sits beside a name.
- `reading` (15/24) for text to read rather than scan: an Article's body, the guide in the app and on the web, the site's sentences; at most `measure-text` (680px) wide.
- `hero` (40/48, 600) for the site's home page's first title only; never in the app.

Sentence case everywhere.

## Shape and space

- Panels `radius-lg`; fields and grid tiles `radius-md`; chips, buttons and rows `radius-sm`; `radius-pill` only for count badges.
- 8px between panels and controls, 12px panel padding, 16px between sections.
- Grid spacing (board 154): the `gridSpacing` tokens (`grid-gap`, `tile-gap`, `under-name`, `name-leading`, `tile-lines`, `tag-lines`) each have a Comfortable value and a Compact one, set at `:root[data-spacing="compact"]`. They space the picture grids only: GridTile reads `tile-gap` and `name-leading`, the screens' grids the rest. `row` and `row-tall` (size), `panel-gap` and `setting-gap` (spacing) are the same in both, so rows, panels and Settings never change with the setting. Nothing checks the setting itself.

## Components

Eighty-seven coded components, each with a live example, its rules and its props on the Components page. They are React 18 components in one script, on the global `window.AtelierPaper`.

| Group      | Components                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
|------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Actions    | Button, SegmentedControl, Switch, Checkbox, DownloadButton, PlayButton                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| Inputs     | Field, Picker, Chooser, IconPicker, Slider, Chip, PermissionList, SettingRow                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| Navigation | TitleBar, Tabs, Breadcrumbs, SidebarRow, Menu, MenuButton, PageNav, SiteHeader, SiteFooter                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| Content    | GridTile, Strip, FolderTile, ListRow, Table, Marked, Heading, PropertyList, RelationList, LicenceBlock, Disclosure, Snippet, Prose, Card, Facts, ReorderList, KeyHints, Badge, MediumBadge, SourceChip, Swatch, PaletteStrip, Palette, Status, StatusBar, Progress, Icon, FaceBox, FaceCutout, Article, Callout, Figure, Wordmark, FeatureBlock, Reveal, TileWall, Showcase, FeatureTiles, ScrollStory (retired), TryDemo, BlockFrame, ImageMap, Chart, Sparkline, LayoutMap, CanvasFrame, TrustMark, ExtensionIcon, ExtensionCard |
| Feedback   | SelectionBar, Banner, InlineError, Toast, ToastHost, Popover, Dialog, Lightbox, EmptyState, TabState, LoadFailed, DropTarget, DragHint, DownloadRow, JobCard                                                                                                                                                                                                                                                                                                                                                                       |

`components/Cover/preview.html` is not a component: it is the system's cover card, a picture of the tile grid and the name, with no README and no place in the bundle.

To use them, load `components/bundle.css`, then `components/bundle.js`, after React and ReactDOM 18. On a Design canvas, copy those two files and `tokens.json`; no provider is needed. The stylesheet reads the colour, radius and size tokens as CSS variables and falls back to the Paper values where a variable is not set, so it also works without `tokens.css`. Set the font (Geist, 13px) and text colour on the container: the components inherit both.

Rules that hold across all of them:

- Use the component wherever one exists; build only layout and screens in your own markup.
- One primary button per view. Everything else is quiet.
- Text the interface writes is in sentence case: a capital first letter, the rest lower. That covers headings, section labels, column headers, buttons and tool tabs. No all-capitals labels. Names the user owns (folders, files, tags, programs, model ids) are shown exactly as they are.
- The current item, wherever it is (sidebar, list, menu), is a `chip` fill; a 3px `accent` bar marks the one you are in.
- Filled chips were confirmed by a person; dashed outlined chips were proposed by a model.
- Shadows appear only on things that float: menus, dialogs and toasts, each from its elevation token (`shadow-float`, `shadow-dialog`, `shadow-toast`).
- Keyboard focus is a 2px `panel` gap and a 2px `accent` ring, the `ring` token. A screen's own focus target takes the class `ap-ring` (the ring on `:focus-visible`, or with `is-focus` on a board); in a box that scrolls, where the ring outside would be cut, `ap-ring-inset` (`ring-inset`, inside the edge). A grid or list of items that holds the focus itself (the file grid, find similar, the palette and look-alike results) never rings its own box: the item under the cursor is ringed while the grid has the focus, with Shift held or not, on the same box as its selected border: `ring` round a tile's picture, a Card or a FolderTile, in place of that border, and `ring-inset` inside the cell of a row. The only selected item takes no ring, so an item never has two borders (board 250). A view never draws its own outline.
- What lies over what is a layer token: `layer-raised`, `layer-edit`, `layer-drop`, `layer-screen`, `layer-fullscreen`, `layer-float`, `layer-toast`, `layer-drag`. A view never types a z-index.
- Motion is a token, and rare in the app: `motion-quick` (120 ms, ease-out) fades a picture in once it has loaded (GridTile), and nothing else moves on its own; with reduced motion it is 0. An animated file plays on its tile only while the owner points at it or the cursor is on it, one tile at a time (GridTile `animation`, `playing`), and never with reduced motion: the screen leaves `animation` out. A read shows that it waits only past `wait-slow` (150 ms): before, nothing; after, the old content stays until the new replaces it, or a first read draws its rows' places (Table `loading`). Never an empty state before the first answer (board 110).
- The site moves more, and only through its five components (boards 185 to 188 and 240): Reveal (a part rises and fades in once, `motion-reveal`, `motion-stagger` along a row), TileWall (the library's pictures drifting, `motion-drift`, for 30 s), Showcase (the screens crossfading, `motion-crossfade`, moving on every `motion-turn`, once round), FeatureTiles (the features, each tile playing a scene of the page's own once) and TryDemo (a search typed by itself, `motion-type` a letter, each sample once). The pictures move, the chrome does not; nothing follows the scroll; whatever moves on its own ends by itself, and before that waits under the pointer or the focus or has a PlayButton, and stays where the visitor chose; with reduced motion each draws its end, and without script every part is simply there.
- A drop is one look, DropTarget: the dashed outline in `text`; what it does is said by the pointer, DragHint.
- An action handed to a component is a UiAction, `{label, onClick, variant?, icon?, pressed?, title?, keys?}` (Toast, JobCard); a component with one button takes `action` and `onAction`. `onMenu` is a menu button's press (Chip's chevron); `onContextMenu` is a right click or the menu key (Table, ListRow, SidebarRow, Chip).
- One pattern, one component: one TitleBar for the window's top, one Heading (four levels, one fold), one Status, one StatusBar for the window's last line, one MenuButton to open a menu, one Table for rows with columns, one ToastHost, one TabState and one LoadFailed for a tab's states, one DropTarget and one DragHint, one Swatch for a colour and one Palette for a picture's palette (its strip is PaletteStrip), one InlineError for a form's or a dialog's failure, one KeyHints for the keys a screen answers to, one ReorderList for a list the owner puts in order, one Card for a raised box of one thing, one Facts for facts side by side, one Article for a long text to read (the guide, the site's pages), one Callout for a note beside it, one Figure for a picture of the app, one Lightbox for a picture seen whole over the window, one Wordmark wherever the product names itself, one DownloadButton, one FaceBox for a mark on a picture, one BlockFrame around an extension's view, one CanvasFrame around its own component, one TrustMark for who made it, one ExtensionIcon for its mark, one ExtensionCard for an extension the marketplace lists, one Chooser for a library folder or file, one SettingRow for a setting, one Sparkline for a figure's shape over time, one LayoutMap for a picture's layout. A view never draws its own copy.
- Values are tokens: a screen's stylesheet places components (flex, grid, its columns from the `column-*` and `measure` tokens) and never restyles them; a look a screen needs is a prop or a variant here first (board 101).

## Icons

Use the `Icon` component: stroke icons, 16px, 1.5px stroke, in the text colour. No emoji and no filled icon sets; the one filled icon is `heart-filled`, the heart of a pressed toggle.

Sixty icons: the interface's own (among them `minimise`, `maximise` and `restore`, the window's caption buttons, `restore` the maximise button's face while the window is maximised, `help`, a question mark in a ring that opens the user guide, `menu`, three lines for a narrow page's menu on the site, `external`, a page that opens outside the app, `dimensions`, a portrait and a landscape frame for a picture's size, `alert`, the warning mark beside words, `file`, the page a SourceChip shows for a file name or a sidecar, and `pause` and `play`, the two faces of a JobCard's pause toggle), the 24 a pin in the sidebar can take (offered by `IconPicker`), the viewer's tools (turn, flip, zoom, full screen), the filled heart of the favourites toggle, and one icon per kind of tag (character `mask`, series `book`, person `user`, artist `pencil`, subject `target`, general `tag`, meta `info`; a medium its group's icon), shown beside a tag's name wherever kinds are mixed. The icon of a pin is the one place an icon takes another colour than the text: `thumb-cool` or `thumb-warm`, chosen by the owner, never a state colour.
