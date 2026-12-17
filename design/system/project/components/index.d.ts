// Atelier Paper components: window.AtelierPaper
import type { ReactNode } from 'react';

export type IconName = 'search' | 'close' | 'folder' | 'check' | 'chevron-down' | 'chevron-right' | 'chevron-left' | 'arrow-left' | 'arrow-right' | 'arrow-up' | 'plus' | 'pause' | 'play' | 'lock' | 'tag' | 'image' | 'trash' | 'pin' | 'star' | 'heart' | 'heart-filled' | 'bookmark' | 'images' | 'palette' | 'brush' | 'pencil' | 'user' | 'users' | 'camera' | 'film' | 'book' | 'flag' | 'box' | 'home' | 'download' | 'cloud' | 'sparkle' | 'eye' | 'layers' | 'rotate-left' | 'rotate-right' | 'flip-horizontal' | 'flip-vertical' | 'zoom-in' | 'zoom-out' | 'speaker' | 'speaker-off' | 'subtitles' | 'full-screen' | 'exit-full-screen' | 'alert' | 'file' | 'find-similar' | 'mask' | 'target' | 'info' | 'minimise' | 'maximise' | 'restore' | 'dimensions' | 'help' | 'menu' | 'external' | 'extension' | 'shield' | 'key' | 'refresh' | 'more' | 'terminal';

/** The one shape of an action handed to a component (Toast, JobCard). */
export interface UiAction {
  label: string;
  onClick: () => void;
  /** As Button. Default quiet. */
  variant?: 'primary' | 'quiet' | 'plain' | 'danger';
  icon?: IconName;
  /** As Button: makes it a toggle, with aria-pressed. */
  pressed?: boolean;
  /** Tooltip; with keys, the label and the keys, as "Undo (Ctrl Z)". */
  title?: string;
  /** The key that does the same, one text per key (['Ctrl', 'Z']): a Toast draws them after the label as key faces (board 184). */
  keys?: readonly string[];
}

export interface ButtonProps {
  /** Default quiet. */
  variant?: 'primary' | 'quiet' | 'plain' | 'danger';
  /** 32, 28 or 24px tall. Default md. */
  size?: 'md' | 'sm' | 'xs';
  /** 44px round button, for previous and next in the viewer. */
  shape?: 'round';
  /** Icon before the label. */
  icon?: IconName;
  /** Square button; give it an aria-label. */
  iconOnly?: boolean;
  /** Makes it a toggle, with aria-pressed: the chip fill and 600 weight while true. Leave out for a button that is not a toggle. */
  pressed?: boolean;
  /** A button that shows and hides something, such as LicenceBlock's Read the licence: says aria-expanded, true while it is shown. No change to the look. Leave out for a plain button. */
  expanded?: boolean;
  /** Cannot act now. With reason, it stays in the tab order (aria-disabled, presses ignored) so the keyboard reaches the reason; without one it is natively disabled and skipped. */
  disabled?: boolean;
  /** Why it cannot act now, for a disabled button whose reason matters (Find similar outside the library, Like this palette with no palette yet): the tooltip, and the button's description (aria-describedby) a screen reader reads on focus. The look stays the disabled look (board 179). */
  reason?: string;
  /** Its press is under way (an extension's action waiting for its reply): a small turning ring in place of the icon, the label kept, aria-busy, presses ignored; the look stays the button's, not the disabled look. The rest of the screen stays usable (board 198). */
  busy?: boolean;
  /** Words in mute, for an action that leads nowhere now but is not disabled. */
  muted?: boolean;
  /** Default button; submit inside a form. */
  type?: 'button' | 'submit';
  /** Tooltip. */
  title?: string;
  /** Names an icon-only button. */
  'aria-label'?: string;
  onClick?: () => void;
  /** The label: say what happens. */
  children?: ReactNode;
}
export declare function Button(props: ButtonProps): JSX.Element;

export interface SegmentedControlProps {
  /** Two to four choices. A comma-separated string also works. title is a choice's tooltip: its key where it has one (View: Grid (Ctrl 1), board 157), or for a choice that cannot be made now, disabled and greyed, why (Meaning without the text model, board 96). */
  options?: string[] | {value, label, disabled?, title?}[];
  /** Chosen value. Leave out to let it keep its own state. */
  value?: string;
  /** First option if left out. */
  defaultValue?: string;
  onChange?: (value: string) => void;
  /** Stretch to the width of the container, segments equal. */
  fill?: boolean;
  /** What is being chosen: it names the radio group. */
  'aria-label'?: string;
}
export declare function SegmentedControl(props: SegmentedControlProps): JSX.Element;

export interface SwitchProps {
  /** Leave out to let it keep its own state. */
  checked?: boolean;
  defaultChecked?: boolean;
  /** Sits to the right; part of the click target. */
  label?: string;
  /** Names the switch when it has no label. */
  'aria-label'?: string;
  /** Set by SettingRow's controlId, so the row's title is its label. */
  id?: string;
  /** Set by SettingRow: the hint under the title. */
  'aria-describedby'?: string;
  disabled?: boolean;
  /** The tooltip: its key where it has one (Zoom and move together (L), board 220). */
  title?: string;
  onChange?: (checked: boolean) => void;
}
export declare function Switch(props: SwitchProps): JSX.Element;

export interface CheckboxProps {
  /** mixed when it stands for several items and only some are ticked. Leave out to let it keep its own state. */
  checked?: boolean | 'mixed';
  defaultChecked?: boolean | 'mixed';
  label?: string;
  /** In place of label, such as a kind's icon and name in Choose tags (board 89). */
  children?: ReactNode;
  /** Names the box when it has no label. */
  'aria-label'?: string;
  disabled?: boolean;
  /** Called with the state a click asks for: a mixed box asks for true. */
  onChange?: (checked: boolean) => void;
  /** The box sits on a picture (Review's tick on a tile): an unticked box gets the panel fill, so it shows on any picture. */
  onPicture?: boolean;
}
export declare function Checkbox(props: CheckboxProps): JSX.Element;

export interface FieldProps {
  /** Shown above in mute. Without one, pass aria-label. */
  label?: string;
  /** Names the field when it has no label; default the placeholder. */
  'aria-label'?: string;
  /** With onChange it is controlled; without, it is the starting text. */
  value?: string;
  /** An example, never the label. */
  placeholder?: string;
  /** The reason, shown under the field in danger. */
  error?: string;
  /** Shown under the field in mute; hidden while there is an error. */
  hint?: string;
  /** Where the error or the hint goes: a line under the field (default), or float, lying over what is below so a bar keeps its height. */
  below?: 'line' | 'float';
  /** Search look: magnifier icon and radius-md. */
  search?: boolean;
  /** radius-md without the magnifier, for the address bar. */
  rounded?: boolean;
  /** Key hint at the right edge, such as Ctrl K. */
  keyHint?: string;
  /** 32 or 40px tall. lg is for the one main search of a screen. */
  size?: 'md' | 'lg';
  /** A note field, several lines tall. */
  multiline?: boolean;
  /** With multiline: the note field's height in lines of text (20px each), for a field that wants more or fewer than the default three. */
  rows?: number;
  /** The most characters it takes, counted as a person counts them (code points, so an emoji is one); typing stops there and a longer paste is cut. A form still says the limit in the hint or the error. */
  maxLength?: number;
  /** A number: the keyboard's number layout (inputmode=decimal), tabular figures, no spelling check, and only what can be part of a number is taken as typed (digits, one sign, one point or comma); anything else leaves the text as it was. Whether the number is in range is the parent's check, shown as error. */
  numeric?: boolean;
  /** Cannot be typed in now (a form's field the extension turned off): natively disabled and skipped by Tab, its text and placeholder in mute; the well keeps its fill. Not for a field whose text is still loading: that is readOnly. */
  disabled?: boolean;
  /** Use on a raised surface, so the well stays visible. */
  ground?: 'panel';
  /** Icon at the left edge. */
  icon?: IconName;
  /** Off for paths and other text that is not prose. */
  spellcheck?: boolean;
  /** A key or another secret: its characters hidden as typed. */
  secret?: boolean;
  /** Chips shown inside the well before the text, for active filters. */
  children?: ReactNode;
  /** Shown but not yet to be typed in: the text it holds is still being read (the viewer's note until the stored note has come). No look of its own. */
  readOnly?: boolean;
  /** A form's field that is not typed in: another control in place of the well (a MenuButton with a value, a SegmentedControl, a Picker, a Switch, a Checkbox, a Slider), under the label, with the error or the hint under it as a text field has them. It is a group named by the label (none when the control names itself, as a Switch does) and described by the error or the hint line, aria-invalid while there is an error. Only label, hint and error are read with it. */
  control?: ReactNode;
  onChange?: (value: string) => void;
}
export declare function Field(props: FieldProps): JSX.Element;

export interface ChipProps {
  /** Default tag (confirmed by a person). */
  variant?: 'tag' | 'suggested' | 'filter' | 'excluded';
  /** 0 to 100; shown on a suggested tag. */
  confidence?: number;
  /** How many images carry the tag, as text the screen formatted (2,104). */
  count?: string;
  /** For a suggestion below the review threshold. */
  muted?: boolean;
  /** Makes the name a press: a click, Enter or Space. The cross stays a control of its own for the pointer; the chip is one stop for Tab, and Backspace on the press does what the cross does, Delete does not. */
  onClick?: () => void;
  /** Names the press when the name alone does not say what it does. */
  pressLabel?: string;
  /** What the press does, drawn: a 12px icon in mute after the name (and its confidence), text on hover and focus. check confirms a suggestion, plus puts the tag on every picked file, search filters by it. A chip whose press acts on files shows it always, so a click that changes tags never looks like a label (board 171); give pressLabel too, as Confirm long hair. */
  pressIcon?: 'check' | 'plus' | 'search';
  /** Adds the remove button. */
  onRemove?: () => void;
  /** Names the remove button. Default Remove tag. */
  removeLabel?: string;
  /** A colour as #rrggbb: a 12px Swatch before the name, for a colour in the search line. */
  swatch?: string;
  /** The tag's kind in words, before the name in mute, where tags of several kinds are mixed: artist, person. Never a colour. */
  kind?: string;
  /** A warning mark in warn before the name: something about the tag waits for the owner's answer. */
  warning?: boolean;
  /** What the mark means, in words; its tooltip and accessible name, such as Named as an artist on 34 files. Required with warning. */
  warningLabel?: string;
  /** Tooltip of the chip: where the tag or name came from. */
  title?: string;
  /** A right click, such as for the menu of the tag. */
  onContextMenu?: (event: MouseEvent) => void;
  /** Adds a menu button (a small chevron) after the name; the screen opens its Menu under it. On a pressable chip the menu is also Shift+F10 or the menu key on the press. */
  onMenu?: () => void;
  /** Names the menu button, such as More for 申鶴. Default More. */
  menuLabel?: string;
  /** The menu is open: aria-expanded on the button. */
  menuOpen?: boolean;
  /** Cut the name with an ellipsis to the width the chip is given, as on a tile's tags; give the full name as title. */
  truncate?: boolean;
  /** The tag name. */
  children?: ReactNode;
}
export declare function Chip(props: ChipProps): JSX.Element;

export interface RelationListProps {
  /** The relation, as a label: Drawn by, Cosplayed by, Appears with. */
  title?: string;
  /** The related tags, the most files first; count is the files they share as text the screen formatted, detail an optional word in mute such as a kind. picture ({src?, place?, tone?}) puts a 40px FaceCutout before the name, a face of the picture (board 147): the row grows to it, the name in 500 with detail under it as a note. place is where the picture goes in the frame so the face fills it; tone is the placeholder's colour for mockups. action is the label of one small Button at the row's end, such as Confirm; decline, a second one after it, its no, such as Not Kei Arima (board 213): yes and no side by side, never no alone. */
  items?: {name, count?, detail?, picture?, action?, decline?}[];
  /** A press on a row's decline button. */
  onDecline?: (index: number) => void;
  /** A row is a button: it opens the files with both tags; a face's row opens its menu. Leave out where nothing opens (Review's Shows): the rows are words, not presses, with no hover ground and no hand cursor (is-static). */
  onOpen?: (index: number) => void;
  /** A press on a row's action button. */
  onAction?: (index: number) => void;
  /** The row drawn as under the pointer, raised: the face whose box on the picture the pointer or the focus is on. */
  active?: number;
  /** The pointer or the focus came onto a row, or left the rows (null): the screen draws that face's FaceBox active. */
  onActive?: (index: number | null) => void;
  /** The last line when there are more than the rows shown, such as and 14 more. */
  moreLabel?: string;
  /** Shows the rest. */
  onMore?: () => void;
  /** Shown when there are no rows, such as No artist on its files yet. */
  empty?: string;
}
export declare function RelationList(props: RelationListProps): JSX.Element;

export interface TabsProps {
  /** The tabs, left to right. icon draws a 12px icon before the label, for a tab whose kind is not the app's own: an extension's tool tab carries the extension's icon (board 197). A plain string is both value and label; give values when two tabs may share a title. pinned draws the pin before the name and leaves the close button out; the screen keeps the pinned tabs first (board 148). hovered and focused draw a tab under the pointer or with the keyboard focus, for a still board. over draws the tab as a DropTarget with files held over it (board 23); in the app the drag sets it. */
  items?: (string | {value, label, icon?, pinned?, hovered?, focused?, over?})[];
  /** The value of the active tab. Leave out to let it keep its own state. */
  value?: string;
  /** The tab active at first when value is left out; default the first. */
  defaultValue?: string;
  onChange?: (value: string) => void;
  /** The close button of a tab, and a middle click on it. Never called for a pinned tab. */
  onClose?: (value: string) => void;
  /** Names a tab's close button by the tab: a function of its label (Close Refs), or one text with {name} in it. Default Close {name}. */
  closeLabel?: string | ((label: string) => string);
  /** The plus button at the end. */
  onNew?: () => void;
  /** Names the plus button. Default New tab. */
  newLabel?: string;
  /** A right click on a tab, or the menu key or Shift+F10 on the focused one, asks for its menu at at, the pointer or the tab's middle; the screen draws the Menu there (board 148). */
  onMenu?: (value: string, at: {x, y}) => void;
  /** Names a pinned tab for a screen reader: a function of its label (Refs, pinned), or one text with {name} in it. Default {name}, pinned. */
  pinnedLabel?: string | ((label: string) => string);
  /** Past the width of the strip: wrap (default) puts the tabs on a second line; shrink narrows them to tab-min (each at most tab-max), cuts their labels with an ellipsis and the full label as the tooltip, then scrolls the strip; the plus button never shrinks. The window's strip is shrink (ADR 0022). */
  fit?: 'wrap' | 'shrink';
  /** What the tabs are. */
  'aria-label'?: string;
}
export declare function Tabs(props: TabsProps): JSX.Element;

export interface SidebarRowProps {
  label?: string;
  /** Left of the label; dropped on nested rows. */
  icon?: IconName;
  /** Shown right in count type, as text the screen formatted (2,104). */
  count?: string;
  /** The place the user is in: aria-current="page". */
  current?: boolean;
  /** Makes the row a toggle, such as a tag or a medium that filters the view: aria-pressed, drawn as current while true. Leave out for a place. */
  pressed?: boolean;
  /** Depth in the folder tree: 0, 1, 2. Each level indents 16px. */
  level?: number;
  /** Show the count as something that needs attention. */
  alert?: boolean;
  /** Short word at the right, such as offline; when the row is too narrow, it and the label are both cut short. */
  note?: string;
  /** A second line under the label in mute, 12px, such as when a source was read or how it stands (board 223); it wraps rather than being cut, so the label keeps the row's width. The row grows to fit, its icon beside the label. Use it in place of note where the word could be long. */
  detail?: string;
  /** For a place that cannot be opened now. */
  muted?: boolean;
  /** Tooltip, such as the full path. */
  title?: string;
  /** Colour of the icon, for a pin the owner coloured: thumb-cool or thumb-warm. Default the text colour; a muted row stays mute. */
  tint?: 'cool' | 'warm';
  onClick?: () => void;
  /** A right click, such as for the menu of a tag. */
  onContextMenu?: (event: MouseEvent) => void;
  /** Drawn in place of the icon, such as a person's face (a 20px round FaceCutout) on a tag recognised by face (board 146). */
  lead?: ReactNode;
  /** What a list that holds the row adds to its press: its own class, a description, its keys and the middle button. ReorderList's rows are SidebarRows through it (board 167): its keys to move a row and its drag, never a copy of the row. The Chooser's rows also take tabIndex (one Tab stop among them), onDoubleClick (a folder opens, a file is chosen) and key (as data-key) through it (board 205). */
  press?: {class, describedBy?, onKeyDown?, onMouseDown?, onAuxClick?, onDoubleClick?, tabIndex?, key?};
}
export declare function SidebarRow(props: SidebarRowProps): JSX.Element;

export interface MenuProps {
  /** '-' is a divider. Put destructive items last. active highlights the command Enter would run (Open). checked makes the item one choice among values, menuitemradio with aria-checked, the current one (true) highlighted; with toggle it is an on/off setting, menuitemcheckbox. An item with items opens a submenu of them; open draws its submenu open, for a still board. swatch, a colour as #rrggbb, draws the item as a 20px Swatch with the label as its code: a colour offered for the search (board 78). picture, {src?, place?, turn?, icon?}, draws a round 20px FaceCutout before the label: a tag's picture, its face or its kind's icon in the tag field's list (board 230). Menus of commands have none. The label is always text. title is the item's tooltip: a tag's description's first sentence in the tag field's list, so two tags of one name tell apart (board 111). reason says why a disabled item is greyed ("Switched off in Settings", "Pick 2 to 4 files"), in mute body text at the right in place of the key hint; a reason is never drawn as a key (boards 129, 220). */
  items?: (string | {label, value?, hint?, reason?, danger?, disabled?, active?, checked?, toggle?, swatch?, picture?, title?, items?, open?} | '-')[];
  /** Gets the value of the item, or its label when it has none. */
  onSelect?: (value: string) => void;
  /** Called on Escape, and on Tab, which leaves the menu as Escape does (not in a submenu). */
  onClose?: () => void;
  /** Move keyboard focus into the menu when it appears. */
  autoFocus?: boolean;
  /** What the menu is for. */
  'aria-label'?: string;
}
export declare function Menu(props: MenuProps): JSX.Element;

export interface GridTileProps {
  /** The thumbnail. Without one the tile is a flat placeholder. */
  src?: string;
  alt?: string;
  /** cut: on the clipboard, waiting for paste. gone: the file or folder is no longer there or cannot be reached: in the recycle bin, not found, its drive not connected. */
  state?: 'default' | 'hover' | 'selected' | 'focus' | 'loading' | 'error' | 'cut' | 'gone';
  /** CSS aspect ratio of the image. Default 3 / 4. */
  ratio?: string;
  /** Format badge, bottom left: GIF, a video length, a page count. */
  badge?: string;
  /** The file's tags as small Chips on the foot of the picture, beside the badge (board 154): one line, the space of the corner's two controls kept free at its right, those that do not fit left out and named in the line's tooltip by the screen. They take no room under the tile, so a grid's rows are as close with tags as without. */
  tags?: ReactNode;
  /** The medium's group as a MediumBadge, top right: Photo, Art, AI-generated, Screenshot. */
  medium?: string;
  /** Filled when confirmed, dashed when only suggested. */
  mediumState?: 'confirmed' | 'suggested';
  /** The state in words, for the badge's tooltip. */
  mediumStateLabel?: string;
  /** The badge's tooltip in full, such as Art: sketch, suggested; default the medium and the state. */
  mediumTitle?: string;
  /** Caption under the tile; off in the default grid. A Marked marks the words a search matched. */
  label?: string | ReactNode;
  /** Placeholder colour for mockups. */
  tone?: string;
  /** Fixed height in px, for justified rows; replaces ratio. */
  height?: number;
  /** For a file that is not an image: its type, shown in place of a picture. */
  kind?: string;
  /** For a file that is not an image: the system's icon of its type, centred above the type. */
  icon?: string;
  /** The icon did not load; the tile keeps the type alone. */
  onIconError?: () => void;
  /** File name under the tile, in text colour. */
  name?: string;
  /** For error: why; default No preview. For gone: where it went, in a few words at the top left, such as In the recycle bin or Not connected; none when left out. */
  reason?: string;
  /** Tooltip, such as the full name. */
  title?: string;
  /** Opens the file. */
  onDblClick?: () => void;
  /** The picture did not load. */
  onPictureError?: () => void;
  /** Overlay inside the image box. */
  children?: ReactNode;
  /** One control in the bottom-right corner of the image box, such as the favourites heart: a small plain icon Button with pressed. Shown while the pointer is over the tile or the focus is in it; presses, clicks, double clicks and Enter or Space on it stay in it, so they neither select nor open the file. */
  corner?: ReactNode;
  /** Keep the corner control shown without the pointer, such as the filled heart of a favourite. */
  cornerShown?: boolean;
  /** The tile's own action, left of the corner control in the same corner: Find similar, the smallest plain icon Button with the find-similar icon. Shown only while the pointer is over the tile or the focus is in it, never by cornerShown; its presses stay in it, as the corner's do. */
  action?: ReactNode;
  /** Only suggested, not yet the owner's: a sequence's offered step (board 117). A 1px dashed mute edge inside the picture, as a suggested Chip or MediumBadge is dashed. */
  suggested?: boolean;
  /** A group folded into this tile (board 128): the tile drawn as a stack, and this control at its top left, the smallest Button with the count that opens the group. Its presses stay in it. */
  stack?: ReactNode;
  /** The owner's turn of the picture (ADR 0042), in degrees clockwise: the thumbnail is drawn turned, a quarter turn fitted to the tile's box; the thumbnail itself is not made again. */
  turn?: 0 | 90 | 180 | 270;
  /** For an animated file (ADR 0068, board 150): the animated preview. It is fetched and drawn over the still only while the tile plays: 300 ms after the pointer came over it, or by playing. One tile plays at a time, the one under the pointer first; leaving it brings the still back. Leave it out to keep the tile still, as with reduced motion or the setting off; the badge says the file is animated either way. */
  animation?: string;
  /** Play without the pointer, while it is over no other animated tile: the cursor's tile. */
  playing?: boolean;
  /** The animation did not load; the tile keeps its still. */
  onAnimationError?: () => void;
  /** A tick at the top left of the picture, a Checkbox onPicture named by label (the file's name), as Review's, Tag match's and a sequence's tiles have it (boards 109, 134, 167): a click on it comes to onTick before the tile's own, and the screen keeps the tile's click from following. One tile with a tick, never a second component (TickTile is gone). */
  tick?: {checked, label, onTick?, onChange?};
}
export declare function GridTile(props: GridTileProps): JSX.Element;

export interface ListRowProps {
  /** First cell is the name; in a body row onClick makes the cell's words a press of their own, such as a count that opens Review on that tag (the tag manager), named by pressLabel, its digits where the column's others are; text is a string or a node, such as a Marked for the words a search matched; mono sets numbers in count type; tone (ok, warn, danger) colours a cell that says a result in words; align: 'end' sets a number at the right edge of its column; lines: 2, in a row of two lines, lets the cell's words run onto the second line, cut with an ellipsis after it (a description, a note). In the header, onClick makes the cell a button that sorts the table, and sort (ascending or descending) marks the column the table is ordered by: the strong weight and an arrow, up for ascending, down for descending, before the words in a column set at the end. */
  cells?: (string | {text, mono?, tone?, align?, lines?, onClick?, pressLabel?, sort?})[];
  /** CSS grid columns shared by every row of the table. */
  columns?: string;
  /** The header row. */
  header?: boolean;
  selected?: boolean;
  /** For files the library does not manage. */
  muted?: boolean;
  /** A row that must stand out, such as a failed or unfinished entry of a log: a 3px bar at the left in the tone. Its words still say why. */
  tone?: 'warn' | 'danger';
  /** Cells whose words are sentences wrap onto more lines and the row grows, its cells set at the top (the look-alikes' comparison). Default: one line, cut with an ellipsis. */
  wrap?: boolean;
  /** 2: a row of two lines, row-tall high (56px) and the same for every row, so a virtual Table can hold it: a cell with lines: 2 (a description) runs onto the second line and is cut with an ellipsis after it, a picture two thumb-xs tall (48px) fits beside the name, and the other cells keep one line, centred. The two-line cell takes the row's colour, text, or mute in a muted row. The chosen row says so by its fill and bar alone: the name keeps its weight. Descriptions' lines and the groups of Duplicates. Not on the header. Default 1. */
  lines?: 1 | 2;
  /** The row is in a grid: in a Table that chooses or opens rows (role="grid") and in the browser's Details view, its cells are gridcells, else cells. Table sets it on its own rows. No change to the look. */
  grid?: boolean;
  /** Makes a body row a DropTarget (edge inside), with DropTarget's props: the dashed outline while over. The tag manager's rows take files dropped on a tag this way (board 104). */
  drop?: {over, onDragEnter?, onDragOver?, onDragLeave?, onDrop?};
}
export declare function ListRow(props: ListRowProps): JSX.Element;

export interface MarkedProps {
  /** The line of text, shown as it is. */
  text?: string;
  /** The ranges to mark, as offsets into text (from start up to but not including end). Ranges that overlap or touch are joined; out of range they are cut to the text; empty ones are dropped. */
  marks?: {start, end}[];
}
export declare function Marked(props: MarkedProps): JSX.Element;

export interface TableProps {
  /** The columns, in order. width is a CSS grid track (120px, minmax(0, 2fr)); without it the first column takes minmax(0, 2fr) and the others minmax(0, 1fr). align: 'end' with mono for a number: at the right, in count type, its header at the right too. sortable makes the header a button; first is the order its first press gives: ascending for names and dates, descending for counts and sizes. Default ascending. */
  columns?: {key, label, width?, align?, mono?, sortable?, first?}[];
  /** The rows. cells as ListRow takes them, one per column; key names the row for chosen, onChoose and onOpen. selected marks a row picked beside the one chosen, as Ctrl and a click pick. muted, tone and drop as ListRow. group ({key, title, count?, note?}) puts a level 4 Heading with its count or its note before the first row of each run of rows with one group; it stays on top while its rows scroll, and the keys move across the groups. */
  rows?: {key, cells, selected?, muted?, tone?, group?}[];
  /** The column the rows are in the order of, and which way (ascending or descending): its header in the strong weight with the arrow, and aria-sort on it. The table never sorts rows itself: the screen does, in Go or in its state. */
  sort?: {key, dir};
  /** A press on a sortable header: the first press on a column gives its first, a press on the column already sorted turns it. */
  onSort?: (key, dir) => void;
  /** The key of the row chosen: the chip fill and the accent bar, and the row in the tab order. Leave out, with defaultChosen, for a table that keeps its own. */
  chosen?: string | number;
  defaultChosen?: string | number;
  /** A click, Space, or Up, Down, Page Up, Page Down, Home and End in the rows. extend is true for Ctrl and a click or Ctrl+Space: the screen picks the row beside the others, or unpicks it when it was picked. how is press for a click and key for the keys, so a screen that opens a row on a click does not open each row the arrow keys pass. */
  onChoose?: (key, extend, how) => void;
  /** A table that picks several (board 108): Shift and a click, or Shift with Up, Down, Page Up, Page Down, Home and End, hands over the rows from the row chosen to that one; Ctrl+A every row. The screen picks them in place of those picked before; the choice stays where it was. Without it Shift moves and chooses as without, and Ctrl+A is the window's. */
  onPick?: (keys) => void;
  /** Escape in the rows of a table that picks several: the screen unpicks every row, the choice staying, and says whether anything was picked; when it was, the key goes no further (a tab is not closed by it). */
  onClear?: () => boolean;
  /** A double click or Enter on a row. */
  onOpen?: (key) => void;
  /** A right click on a row, or the menu key or Shift+F10 on the focused row: the screen opens the row's Menu at the pointer or under the row. Was onMenu: onMenu is a menu button's, as Chip's. */
  onContextMenu?: (key, event) => void;
  /** What the table shows with no rows, under its header: a plain EmptyState. Say what is the case and what to do; for a find that matched nothing, the action clears it. */
  empty?: {title, body?, action?};
  onEmptyAction?: () => void;
  /** The header stays on top while the rows scroll: in the table's own box (maxHeight) or in the panel's. */
  sticky?: boolean;
  /** Height in px past which the table scrolls in itself. */
  maxHeight?: number;
  /** The key of the row under the pointer, for a still board. */
  hovered?: string | number;
  /** The key of the row holding the keyboard focus, for a still board. */
  focused?: string | number;
  /** The key of the header holding the keyboard focus, for a still board. */
  focusedColumn?: string;
  /** A long list (Batches, the file log, Missing): only the rows that show are drawn, the rest stand as room, with the same rows, keys, roles and sorting. The table fills its box (or maxHeight) and scrolls in itself, its header on top; aria-rowcount and aria-rowindex say where a row is. With group each group's heading stays on top of its rows under the header (Batches' months); a board draws a grouped table whole. */
  virtual?: boolean;
  /** With virtual: the height of every row, default the row token (32px). Rows that wrap are not virtual. */
  rowHeight?: number;
  /** With virtual: the rows drawn now changed, from first up to, not with, last; the screen reads what they need. */
  onRange?: (first: number, last: number) => void;
  /** Rows as ListRow wrap: cells that are sentences wrap and the row grows. Not with virtual. */
  wrap?: boolean;
  /** Rows as ListRow lines: 2 draws every row two lines tall (row-tall), the header one line; with virtual the rows are row-tall high unless rowHeight says another. Default 1. */
  lines?: 1 | 2;
  /** The rows on their way, for a first read slower than the wait-slow token (board 110): with no rows, that many flat bars (at most ten) stand in their places in place of the empty state, and the table is aria-busy. 0 draws nothing and still holds back the empty state. Leave out once the rows are read. */
  loading?: number;
  /** Names the table. */
  'aria-label'?: string;
}
export declare function Table(props: TableProps): JSX.Element;

export interface ProgressProps {
  /** How far, from 0 to max. Leave out when the length is not known: the bar moves to say the work goes on. */
  value?: number;
  /** Default 100. */
  max?: number;
  /** warn for a paused job. */
  tone?: 'accent' | 'warn';
  /** What is being done, and how many of how many. */
  label?: string;
  /** Names the bar when it has no label. */
  'aria-label'?: string;
}
export declare function Progress(props: ProgressProps): JSX.Element;

export interface IconProps {
  /** search, close, folder, check, chevron-down, chevron-right, chevron-left, arrow-left, arrow-right, arrow-up, plus, pause, play, lock, tag, image, trash, pin, star, heart, heart-filled, bookmark, images, palette, brush, pencil, user, users, camera, film, book, flag, box, home, download, cloud, sparkle, eye, layers, rotate-left, rotate-right, flip-horizontal, flip-vertical, zoom-in, zoom-out, speaker, speaker-off, subtitles, full-screen, exit-full-screen, alert, file, find-similar, mask, target, info, minimise, maximise, restore, dimensions, help, menu, external, extension, shield, key, refresh, more, terminal. */
  name?: IconName;
  /** Default 16. */
  size?: number;
  /** Only when the icon stands alone and carries meaning. */
  label?: string;
}
export declare function Icon(props: IconProps): JSX.Element;

export interface BannerProps {
  /** Default info. */
  tone?: 'info' | 'warn' | 'danger';
  /** Label of the one button. */
  action?: string;
  /** Optional bold lead-in. */
  title?: string;
  /** Make the button primary, when it is the one thing to do. */
  primary?: boolean;
  onAction?: () => void;
  /** The button disabled, with its reason (Button reason), or busy while its press is under way (Button busy), as an extension's action item asks (board 198). */
  actionState?: { disabled?: boolean; reason?: string; busy?: boolean };
  /** Adds a close button (a plain xs cross) at the right end, for a banner that only informs and may be put away, such as Not in the library on a folder the owner keeps outside it (board 168). Drawn only on the info tone: a warning or a failure has none, and neither has a banner that waits for an answer. The screen remembers it was closed where that matters. A board passes a function that does nothing. */
  onClose?: () => void;
  /** Names the close button and is its tooltip, such as Hide for this folder. Pass it with onClose. */
  closeLabel?: string;
  /** What happened and what still works. */
  children?: ReactNode;
}
export declare function Banner(props: BannerProps): JSX.Element;

export interface DialogProps {
  /** The question. */
  title?: string;
  /** One line on what is kept or lost. */
  children?: ReactNode;
  /** Label of the primary button, named after what it does. */
  confirm?: string;
  /** Greys the primary button while what it does cannot be done yet, such as while a question waits for an answer. */
  confirmDisabled?: boolean;
  /** Why the primary button is greyed, in words: its tooltip and description (Button reason), as Tag 212 files waits for the subfolder names (board 219). */
  confirmReason?: string;
  /** The primary button's press is under way (Button busy): an extension's dialog waiting for its reply (board 198). */
  confirmBusy?: boolean;
  /** Default Cancel; none hides it. */
  cancel?: string | 'none';
  onConfirm?: () => void;
  onCancel?: () => void;
  /** Called on Escape. */
  onClose?: () => void;
  /** A dialog an extension opened: From Source lookup at the start of the foot, in mute. */
  from?: string;
  /** The way into the guide, Learn more: a plain xs Button with the help icon at the start of the foot (board 138), for a dialog that asks something the owner may not know, such as a model's first download. */
  help?: string;
  onHelp?: () => void;
  /** A quiet Button at the very start of the foot, before from and help, for a choice beside the question's own that is neither Cancel nor the action: Clear in the chooser of an optional field that holds a value (board 205). One at most; never a second primary. */
  secondary?: string;
  onSecondary?: () => void;
  /** Width in px, past 440px: for a dialog that holds a reference rather than a question, such as the keyboard help, its body in text; and for a form of several groups, such as the folder import (board 116), at measure (820px), its groups in two columns of at least column-md that stack under narrow. */
  width?: number;
}
export declare function Dialog(props: DialogProps): JSX.Element;

export interface EmptyStateProps {
  /** What is the case. */
  title?: string;
  /** What to do about it. */
  children?: ReactNode;
  /** Label of the one button. */
  action?: string;
  /** Optional icon above the title. */
  icon?: IconName;
  /** No fill, when it already sits on a panel. */
  plain?: boolean;
  onAction?: () => void;
  /** The button disabled, with its reason (Button reason), or busy while its press is under way (Button busy), as an extension's action item asks (board 198). */
  actionState?: { disabled?: boolean; reason?: string; busy?: boolean };
}
export declare function EmptyState(props: EmptyStateProps): JSX.Element;

export interface SliderProps {
  /** Shown to the left in mute. */
  label?: string;
  /** Names the slider when it has no label. */
  'aria-label'?: string;
  /** The parent keeps the value: a drag asks for a new one through onChange, and the thumb shows it only once the parent sets it. */
  value?: number;
  /** Default 0. */
  min?: number;
  /** Default 100. */
  max?: number;
  /** A slider over a few steps (tile sizes) runs over their indices, 0 to the count less one, with step 1. */
  step?: number;
  /** The value in words, for a screen reader and the tooltip, such as 320 pixels. */
  valueText?: string;
  /** Tooltip; default the value in words. */
  title?: string;
  /** Stretches the track over the width it is given, beside its value in a form (board 198), instead of 96px. */
  fill?: boolean;
  /** Cannot move now: natively disabled and skipped by Tab, the track in line. */
  disabled?: boolean;
  /** Called while the thumb is dragged, with the value it asks for. */
  onChange?: (value: number) => void;
}
export declare function Slider(props: SliderProps): JSX.Element;

export interface PlayerBarProps {
  /** Pause in place of Play. */
  playing?: boolean;
  /** The place, in seconds. */
  at?: number;
  /** How long the video is, in seconds; the place's slider is disabled while it is 0. */
  length?: number;
  /** The place as the language writes it, 3:42, before the slider, in mono. */
  atText?: string;
  /** The length, 24:10, after it. */
  lengthText?: string;
  /** The place for a screen reader, 3:42 of 24:10. */
  placeText?: string;
  /** The sound's level, 0 to 100. */
  volume?: number;
  /** The level in words, 80 %. */
  volumeText?: string;
  /** The sound is off: the speaker crossed, its slider at 0. */
  muted?: boolean;
  /** The button leaves full screen. */
  fullScreen?: boolean;
  /** Over the picture, in full screen: on panel, lifted as a Menu is. Else it lies on raised under the picture. */
  floating?: boolean;
  /** The buttons' tooltips, each with its key, and the names of the two sliders. */
  labels?: { play: string; pause: string; mute: string; unmute: string; fullScreen: string; leaveFullScreen: string; place: string; volume: string };
  /** Play or Pause, also Space on a slider. */
  onToggle?: () => void;
  /** Called while the place is dragged, with the second it asks for. */
  onSeek?: (to: number) => void;
  /** An arrow key on the place's slider: a step back or on, as the screen's own key for it. */
  onStep?: (by: -1 | 1) => void;
  onMute?: () => void;
  onVolume?: (to: number) => void;
  onFullScreen?: () => void;
  /** Between the sound and full screen: the subtitles' MenuButton (board 258). */
  children?: ReactNode;
}
export declare function PlayerBar(props: PlayerBarProps): JSX.Element;

export interface IconPickerProps {
  /** The icons to choose from, six to a row. */
  icons?: IconName[];
  /** The chosen icon. */
  value?: IconName;
  /** Called with the icon pressed. */
  onChange?: (name: IconName) => void;
  /** The name of an icon, read out and shown as a tooltip. Default the icon's own name. */
  iconLabel?: (name: IconName) => string;
  /** The colours to choose from, in a row under the icons; none, no row. */
  tints?: {value: 'ink' | 'cool' | 'warm', label: string}[];
  /** The chosen colour; the icons are drawn in it. Default ink. */
  tint?: 'ink' | 'cool' | 'warm';
  /** Called with the colour pressed. */
  onTint?: (tint: 'ink' | 'cool' | 'warm') => void;
  /** Called on Escape. */
  onClose?: () => void;
  /** Move keyboard focus to the chosen icon when it appears. */
  autoFocus?: boolean;
  /** What the icon is for, such as Icon of the pin. */
  'aria-label'?: string;
}
export declare function IconPicker(props: IconPickerProps): JSX.Element;

export interface BreadcrumbsProps {
  /** The path, from the drive to the current folder. */
  items?: string[];
  /** Short word at the right: Library when the folder is in the library. */
  badge?: string;
  /** Names the landmark. Default Folder path. */
  'aria-label'?: string;
  onNavigate?: (index: number) => void;
}
export declare function Breadcrumbs(props: BreadcrumbsProps): JSX.Element;

export interface FolderTileProps {
  name?: string;
  /** What is inside, such as 640 images. */
  count?: string;
  selected?: boolean;
  /** Tooltip, such as the full name. */
  title?: string;
  /** Makes the tile a button of its own. */
  onClick?: () => void;
  /** On the clipboard, waiting for paste: the opacity-cut token, as an image tile's cut. */
  cut?: boolean;
}
export declare function FolderTile(props: FolderTileProps): JSX.Element;

export interface SelectionBarProps {
  /** How many items are selected. */
  summary?: string;
  /** Their total size, in mono type. */
  detail?: string;
  /** Names the toolbar. Default Selection. */
  'aria-label'?: string;
  /** The More button's words; the buttons that do not fit go into it, at the bar's end. */
  moreLabel?: string;
  /** For a still board: how many buttons before the last are drawn moved into More. The app measures. */
  overflow?: number;
  /** For a still board: More's menu drawn open. */
  moreOpen?: boolean;
  /** Buttons for what can be done with the selection; the last (Clear) always stays. */
  children?: ReactNode;
}
export declare function SelectionBar(props: SelectionBarProps): JSX.Element;

export interface PropertyListProps {
  /** The rows. mono sets the value in mono type, for paths and raw text; clamp shows at most that many lines, then a button. */
  items?: {label, value, mono?, clamp?}[];
  /** Label of the button under a clamped value. Default Show all. */
  moreLabel?: string;
}
export declare function PropertyList(props: PropertyListProps): JSX.Element;

export interface DownloadRowProps {
  /** What is downloaded: a model, the GPU pack, a part of it. */
  name?: string;
  /** A few words beside the name that set it apart, such as Recommended: outlined in line, 12px. Never a state: the state is the status. */
  mark?: string;
  /** Its sizes in mono type, such as 1.27 GB · 2.5 GB of GPU memory. */
  detail?: string;
  /** Sets the colour of the word and the bar. Default waiting. */
  state?: 'waiting' | 'downloading' | 'paused' | 'checking' | 'done' | 'failed';
  /** The state in words, beside the name: Downloading, Paused, Checking, Ready, Failed check. */
  status?: string;
  /** How far, from 0 to max; the bar is drawn while downloading, paused or checking. */
  value?: number;
  /** Default 100. */
  max?: number;
  /** Under the bar: how many of how many, and how long. */
  progress?: string;
  /** Label of the pause button, shown while downloading. */
  pauseLabel?: string;
  onPause?: () => void;
  /** Label of the resume button, shown while paused. */
  resumeLabel?: string;
  onResume?: () => void;
  /** Label of one more button, such as Try again or Remove. */
  action?: string;
  /** Make that button primary, when it is the one thing to do. */
  primary?: boolean;
  onAction?: () => void;
  /** Use on a raised surface, such as a purpose's Card on Models (board 99): the panel fill, so the row still stands out. */
  ground?: 'panel';
  /** A line under it: what failed, what happens next. */
  children?: ReactNode;
}
export declare function DownloadRow(props: DownloadRowProps): JSX.Element;

export interface LicenceBlockProps {
  /** What the licence covers: a model, the runtime, a part of the GPU pack. Left out inside a row that names it already, as a plain block in a model's DownloadRow. */
  name?: string;
  /** The licence's short name or SPDX ID, such as Apache-2.0. */
  licence?: string;
  /** One plain line on what it allows. */
  summary?: string;
  /** Where the files come from, in mono: repository and commit. */
  source?: string;
  /** A warning in warn, such as Non-commercial licence or Licence not clear. */
  note?: string;
  /** Shown in ok once accepted, such as Accepted 30 Nov 2026. */
  accepted?: string;
  /** Label of the plain button that shows the text, such as Read the licence. */
  readLabel?: string;
  onRead?: () => void;
  /** Label of the plain button that opens the model card. */
  cardLabel?: string;
  onCard?: () => void;
  /** Show the text under the block; the read button says aria-expanded with it (Button's expanded). */
  open?: boolean;
  /** No ground and no padding, when it sits inside a raised row, such as a model's DownloadRow on the Models tab. */
  plain?: boolean;
  /** The licence text, shown as written in a scrolling well while open. */
  children?: ReactNode;
}
export declare function LicenceBlock(props: LicenceBlockProps): JSX.Element;

export interface HeadingProps {
  /** 1: the title of a tab's page (20px). 2: what a panel shows (15px, the default). 3: the label over a group of a sidebar or a panel (12px, mute). 4: the header over a group of items in a grid or a list (13px strong, a line under it). */
  level?: 1 | 2 | 3 | 4;
  /** The heading's words. */
  title?: string | ReactNode;
  /** A few words beside the title, in mute, such as the kind and the place. */
  meta?: string;
  /** How many, beside the title, as text the screen formatted (2,104): count type at levels 1 to 3, a count Badge at level 4. */
  count?: string;
  /** Short text at the right, in mute. */
  note?: string;
  /** With it, or with defaultOpen or onToggle, the heading folds: the chevron and the title are one button. Leave out to let it keep its own state. */
  open?: boolean;
  /** Open at first, keeping its own state. */
  defaultOpen?: boolean;
  /** Called with the new state when the fold is pressed. */
  onToggle?: (open: boolean) => void;
  /** Tooltip of the fold, such as Hide sites. */
  toggleLabel?: string;
  /** One line at the right while folded, such as kind, size and dimensions. */
  summary?: string;
  /** Label of one small button at the right, such as Copy all. */
  action?: string;
  onAction?: () => void;
  /** One control at the right in place of action, such as a MenuButton, or a row of them (a fragment of Buttons, such as Models' and the Queue's failures' and Faces' buttons, board 167): space-2 apart, wrapping under the title when narrow. */
  end?: ReactNode;
  /** Stays at the top of the scrolling panel while its group is scrolled; panel ground. */
  sticky?: boolean;
  /** Level 3 only: the label without its 4px by 8px padding, its words in line with the content under it, for a group inside a panel, a card or a box of facts (the viewer's panel, Models' cards, the Queue's image engine). In a sidebar it keeps the padding, in line with the rows' icons. */
  flush?: boolean;
  /** Level 4: makes the whole header a button, such as one that selects the group's items. Not with a fold. A pressed heading draws no action or end, which would be a control inside its button. */
  onClick?: () => void;
  /** Tooltip of the heading. */
  tooltip?: string;
  /** The title kept whole on one line; the meta, the note and the summary give way, cut with an ellipsis (a role's name on Models). */
  oneLine?: boolean;
  /** One or two lines under the title, in mute: what it is, or what to do. Levels 1 and 2. */
  children?: ReactNode;
}
export declare function Heading(props: HeadingProps): JSX.Element;

export interface DisclosureProps {
  /** The name of the section. */
  title?: string;
  /** The Heading's level: 2 in a panel (default), 3 for a section of a sidebar, its rows indented under the heading's words. */
  level?: 2 | 3;
  /** Level 3 only: where the section stands. sidebar (default) indents its rows under the heading's words; panel keeps the body's gap and no indent, for a group inside a panel or a dialog (an extension's section in the viewer). */
  look?: 'sidebar' | 'panel';
  /** As Heading. */
  meta?: string;
  /** As Heading. */
  count?: string;
  /** Leave out to let it keep its own state. */
  open?: boolean;
  /** Default closed. */
  defaultOpen?: boolean;
  /** Called with the new state when the heading is pressed. */
  onToggle?: (open: boolean) => void;
  /** One line shown at the right while it is closed, such as kind, size and dimensions. */
  summary?: string;
  /** Label of one small button at the right, such as Copy all. */
  action?: string;
  onAction?: () => void;
  /** As Heading: one control at the right in place of action, such as a MenuButton. */
  end?: ReactNode;
  /** As Heading: the fold's tooltip, such as Hide pinned. */
  toggleLabel?: string;
  /** Makes the whole section a DropTarget (edge inside), with DropTarget's props: the dashed outline while over. The sidebar's Pinned takes a drag this way; the line where the drop goes between its rows is ap-drop-line. */
  drop?: {over, onDragEnter?, onDragOver?, onDragLeave?, onDrop?};
  /** The body, drawn only while it is open. */
  children?: ReactNode;
}
export declare function Disclosure(props: DisclosureProps): JSX.Element;

export interface BadgeProps {
  /** Plain count, a count needing attention, or a key hint. Default count. */
  variant?: 'count' | 'alert' | 'key';
  /** The number or key name. */
  children?: ReactNode;
  /** A key a search found (the guide's search, board 141): a stroke-strong ring in accent around the key. */
  marked?: boolean;
}
export declare function Badge(props: BadgeProps): JSX.Element;

export interface StatusProps {
  /** Default idle. */
  tone?: 'ok' | 'warn' | 'danger' | 'idle';
  /** Replaces the dot, such as pause or lock, in the tone's colour. */
  icon?: IconName;
  /** A few words after the state, in mute: why, or since when. */
  detail?: string;
  /** Label of one small plain button after it, such as Resume. */
  action?: string;
  onAction?: () => void;
  /** The button disabled, with its reason (Button reason), or busy while its press is under way (Button busy), as an extension's action item asks (board 198). */
  actionState?: { disabled?: boolean; reason?: string; busy?: boolean };
  /** The window's summary of the background work: a 30px pill at the right of the tab strip, panel ground, one per window. */
  shape?: 'pill';
  /** Pill only: on a panel surface. */
  ground?: 'raised';
  /** Pill only: makes the words a button that opens the details. */
  onOpen?: () => void;
  /** Pill only: a small MenuButton in place of the button, such as the one Pause with its lengths (board 174): 22px tall with round ends, as the button. Leave out action with it. */
  menu?: ReactNode;
  /** The state in a word or two. Required: colour never stands alone. */
  children?: ReactNode;
}
export declare function Status(props: StatusProps): JSX.Element;

export interface StatusBarProps {
  /** The segments at the right, in a fixed order: each a Status (tone, icon, the label in a word or two, its detail in mute), a rule between them. With onOpen the segment is a button: a click, Enter or Space opens the place that says the rest (the Queue at its section). It is given the segment's button, so that a Popover can open above it; title is its tooltip, a fact to a line. A segment with nothing to say is left out; the others keep their order. */
  items?: {key, tone, icon?, label, detail?, title?, onOpen?(button)}[];
  /** The screen's own counts at the left, in mute: the open folder's folders, files and selected (Browse). Nothing on other screens. */
  start?: ReactNode;
  /** The app's version at the right, in count type. */
  end?: string;
  /** The key of the segment under the pointer, for a still board. */
  hovered?: string;
  /** The key of the segment holding the keyboard focus, for a still board. */
  focused?: string;
  /** Names the line: Status bar. */
  'aria-label'?: string;
}
export declare function StatusBar(props: StatusBarProps): JSX.Element;

export interface ToastProps {
  /** What just happened, in one line. */
  children?: ReactNode;
  /** At most two, each {label, onClick, variant?, icon?, pressed?, title?, keys?} (UiAction, as JobCard's): Undo where the app can undo it, and one more such as Show the result. A toast draws them all alike, so it reads only label, onClick, title (its tooltip) and keys: the key that does the same, one text per key (['Ctrl', 'Z']), drawn after the label as outlined key faces in the button's own text colour, hidden from screen readers (board 184). */
  actions?: UiAction[];
  /** For a board only: one action by its label. In the app actions is the one way. */
  action?: string;
  onAction?: () => void;
  /** Something failed: a danger bar at the left. The words say what failed. */
  tone?: 'danger';
  /** Adds the close button. */
  onClose?: () => void;
  /** Called when it leaves by itself: after 6 s, or 10 s with an action, or 30 s with long, counted again once the pointer leaves it. Never for a danger toast. */
  onTimeout?: () => void;
  /** For a board only: draws the close button without onClose. */
  closable?: boolean;
  /** Names the close button. Default Close. */
  closeLabel?: string;
  /** An extension's toast: From Source lookup, after the text in a quieter tone, so the owner knows whose words they are. */
  from?: string;
  /** Stays 30 s (TOAST_LONG_MS) in place of 6 or 10: the undo of a step of many files, such as a bulk answer in Duplicates or Review, so it can be reached (board 172). */
  long?: boolean;
}
export declare function Toast(props: ToastProps): JSX.Element;

export interface ToastHostProps {
  /** The Toasts, oldest first; the last three are shown. */
  children?: ReactNode;
  /** Draw in place, for a board; in the app it sits at the bottom centre of the window. */
  inline?: boolean;
}
export declare function ToastHost(props: ToastHostProps): JSX.Element;

export interface PopoverProps {
  /** A short heading at the top, with the close button. */
  title?: string;
  /** What it holds: a list to tick, a short form, a few facts. */
  children?: ReactNode;
  /** Buttons at the bottom right. */
  footer?: ReactNode;
  /** Width in px. Default: its content, at least 240. */
  width?: number;
  /** Where it floats, in px of the window: the pointer, or under the control that opened it. Without it, it is drawn in place. */
  at?: {x, y};
  /** With at: it opens above that point, its foot on it, as over a part of the StatusBar at the window's foot. */
  above?: boolean;
  /** Escape, a press outside, or the close button. */
  onClose?: () => void;
  /** Draws the close button without onClose, for a board only: in the app onClose is always given. */
  closable?: boolean;
  /** Names the close button. Default Close. */
  closeLabel?: string;
  /** Move keyboard focus into it when it appears. */
  autoFocus?: boolean;
  /** Names it when it has no title. */
  'aria-label'?: string;
}
export declare function Popover(props: PopoverProps): JSX.Element;

export interface MenuButtonProps {
  /** The button's words, or the Picker's label before the value. */
  label?: string;
  /** With it, the button looks like a Picker: the current choice in a well. */
  value?: string;
  /** The Menu's items. */
  items?: Menu items;
  /** Called with the item chosen; the menu closes. */
  onSelect?: (value: string) => void;
  /** Leave out to let it keep its own state; defaultOpen draws it open on a board. */
  open?: boolean;
  /** Open at first, keeping its own state. */
  defaultOpen?: boolean;
  onOpenChange?: (open: boolean) => void;
  /** The Button's look when there is no value. Default quiet. */
  variant?: 'quiet' | 'plain';
  /** As Button. */
  size?: 'md' | 'sm' | 'xs';
  /** Icon before the label. */
  icon?: IconName;
  /** Square icon button, such as a row's More; give it an aria-label. */
  iconOnly?: boolean;
  /** Picker look: stretch to the container. */
  fill?: boolean;
  /** Picker look: the value in mono type, for paths. */
  mono?: boolean;
  /** Drawn as a disabled Button or Picker; it does not open. */
  disabled?: boolean;
  /** Which edge of the button the menu lines up with. Default start. */
  align?: 'start' | 'end';
  /** Names the button, such as an icon-only More. */
  'aria-label'?: string;
  /** Names the Menu when it differs from the button: Find similar in. Default the aria-label, else the label. */
  menuLabel?: string;
  /** Tooltip. */
  title?: string;
}
export declare function MenuButton(props: MenuButtonProps): JSX.Element;

export interface PickerProps {
  /** The current choice. */
  value?: string;
  /** Shown before the value in mute, such as Sort. */
  label?: string;
  /** Stretch to the width of the container. */
  fill?: boolean;
  /** 32 or 40px tall. */
  size?: 'md' | 'lg';
  /** Set the value in mono type, for paths. */
  mono?: boolean;
  /** It opens a menu, and whether that is open: aria-haspopup="menu" and aria-expanded. Leave out for a chooser that opens a dialog (a form's folder or file field, the folder dialog), which carries neither. */
  expanded?: boolean;
  /** Tooltip. Default the value, so a value cut with an ellipsis can be read whole. */
  title?: string;
  /** Nothing to open now, such as a form's field the extension turned off or a chooser the place lacks: natively disabled, its value and chevron in mute. */
  disabled?: boolean;
  /** Said in mute while there is no value, never in mono: Choose a folder, an extension's folder or file field not yet filled (board 205). */
  placeholder?: string;
  /** Opens what it chooses from. */
  onClick?: () => void;
}
export declare function Picker(props: PickerProps): JSX.Element;

export interface JobCardProps {
  /** The kind of work in words: Thumbnails and embedded metadata, Tags with PixAI tagger v0.9. */
  name?: string;
  /** A few words beside the name, in mute, such as the role a model holds. */
  detail?: string;
  /** Sets the Status's tone and icon and the bar's tone. Default idle. */
  state?: 'working' | 'waiting' | 'held' | 'paused' | 'failed' | 'idle';
  /** The state in words: Working, Waiting for image similarity, Held: another program is using the graphics card, Paused by you, Up to date. */
  status?: string;
  /** The Status's detail, in mute: since when, or until when. */
  reason?: string;
  /** At the right in count type: 380 of 2,410, Last finished 12:40. */
  count?: string;
  /** How far, from 0 to max; the bar is drawn while it has both and is not idle or failed. */
  value?: number;
  max?: number;
  /** What the work is doing now, in mute: the folder, the batch. */
  now?: string;
  /** Its own buttons at the right of the name, small: the pause toggle (Pause or Resume), Run now, 9 failed. At most three, each {label, onClick, variant?, icon?, pressed?, title?, keys?} (UiAction, as Toast's); variant, pressed and title as Button, default quiet. */
  actions?: UiAction[];
  /** A line under it: what failed, what happens next; on a failed card in danger. */
  children?: ReactNode;
}
export declare function JobCard(props: JobCardProps): JSX.Element;

export interface MediumBadgeProps {
  /** The medium's group in a word: Photo, Art, AI-generated, Screenshot. */
  children?: ReactNode;
  /** Confirmed by a person (filled) or only suggested by a model (dashed). Default confirmed. */
  state?: 'confirmed' | 'suggested';
  /** 0 to 100; shown on a suggested one. */
  confidence?: number;
  /** The state in words, for the tooltip and screen readers: confirmed, suggested. */
  stateLabel?: string;
  /** Tooltip; default the medium and the state. */
  title?: string;
}
export declare function MediumBadge(props: MediumBadgeProps): JSX.Element;

export interface SourceChipProps {
  /** Where it came from; sets the icon. image and caption are the two sources of a search by meaning: the picture itself and its description. */
  source?: 'filename' | 'metadata' | 'sidecar' | 'origin' | 'tagger' | 'description' | 'examples' | 'image' | 'caption' | 'hand' | 'other';
  /** The source in words: File name, Metadata, Sidecar .txt, Download record, Tagger, Image model (SigLIP). Left out on a tile of a search by meaning: the icon and the score stand alone, and title says the words (board 86). */
  label?: string;
  /** What more it says, in mute: the model's name, description, your examples, the site. */
  detail?: string;
  /** Its own score, such as 92%. */
  score?: string;
  /** Tooltip: the whole evidence in a line. */
  title?: string;
  /** Makes it a button, such as one that opens Why. */
  onClick?: () => void;
}
export declare function SourceChip(props: SourceChipProps): JSX.Element;

export interface DropTargetProps {
  /** Something it takes is held over it: the dashed outline in text. The screen sets it from the drag (in the app, Wails' file-drop-target-active class means the same). */
  over?: boolean;
  /** inside (default): the outline 2px inside the edge, for rows, tiles, tabs, a tree line, a sidebar section, so a scrolling box does not cut it. outside: 2px beyond the edge, for a field or a button whose own edge must stay seen (the search field). area: a box that waits for a drop, dashed in line, then in text while something is over it (the image search's popover). */
  edge?: 'inside' | 'outside' | 'area';
  /** What the drop does, in the title type, on a veil over the target while over, such as Copy 14 items to Characters: for a large target, the open folder. */
  veil?: string;
  /** A line under the veil's words, in mute, such as Hold Shift to move them instead. */
  how?: string;
  /** The element. Default div; main for the open folder, the window's main landmark. */
  as?: 'div' | 'span' | 'main';
  onDragEnter?: (event) => void;
  onDragOver?: (event) => void;
  onDragLeave?: (event) => void;
  onDrop?: (event) => void;
  /** What takes the drop. */
  children?: ReactNode;
}
export declare function DropTarget(props: DropTargetProps): JSX.Element;

export interface DragHintProps {
  /** What the drop there does, in a whole sentence with the count: Tag 14 files Yae Miko, Copy 3 items to Characters; over a place that will not take the drag, why: These files are not in the library. */
  what?: string;
  /** A line under it in mute: the key that changes the drop (Hold Shift to move them instead), what is left out and why (2 are not in the library and are left as they are), or what to do (Copy them into a library folder first). */
  how?: string;
  /** Where the pointer is, in the window's pixels: the label follows it, 16px right of and below it, fixed over everything (layer-drag). Leave out with y for a still board: drawn in place. */
  x?: number;
  y?: number;
}
export declare function DragHint(props: DragHintProps): JSX.Element;

export interface TabStateProps {
  /** loading: the content is on its way. empty: there is nothing to show yet, and why. needs: the tab needs something first, a model, a supported graphics card or a switch in Settings. Default loading. */
  state?: 'loading' | 'empty' | 'needs';
  /** One sentence: Loading the duplicate groups…, No duplicates found, Look-alike groups need the image similarity model. */
  title?: string;
  /** Empty and needs: what to do about it, in mute. */
  children?: ReactNode;
  /** Empty: the tab's own icon (images, layers, tag). Needs: lock, always; leave it out. */
  icon?: IconName;
  /** The one button: Open Models, Open Settings, Clear the filter. */
  action?: string;
  onAction?: () => void;
}
export declare function TabState(props: TabStateProps): JSX.Element;

export interface LoadFailedProps {
  /** What could not be loaded, as a lead-in: The licences could not be loaded. */
  title?: string;
  /** Why, in the error's words: The data folder cannot be read. */
  children?: ReactNode;
  /** The one button: Try again, where trying again can help. */
  action?: string;
  onAction?: () => void;
}
export declare function LoadFailed(props: LoadFailedProps): JSX.Element;

export interface SwatchProps {
  /** The colour as #rrggbb. Leave out for no colour: a dashed empty square. */
  color?: string;
  /** 12, 20, 28 or 40px. xs sits in a Chip, sm in a row of text, md in the viewer's panel, lg in the picker's grid. Default md. */
  size?: 'xs' | 'sm' | 'md' | 'lg';
  /** Beside it in mono: the hex code, as #b3402a. */
  label?: string;
  /** After the label in mute: how much of the image it covers, formatted by the screen: 34%. */
  share?: string;
  /** Picked: a check on the colour, in panel or text, whichever reads on it. Makes a pressable swatch a toggle (aria-pressed). */
  selected?: boolean;
  /** Makes it a button: search by the colour, or pick it. */
  onClick?: () => void;
  /** Tooltip: what a press does, Search by #b3402a. */
  title?: string;
  /** Names it when it has no label. */
  'aria-label'?: string;
}
export declare function Swatch(props: SwatchProps): JSX.Element;

export interface PaletteStripProps {
  /** The palette, largest share first. share in any unit (the API's thousandths); each band is as wide as its share, 4px at least. Empty: a dashed bar, no colour. */
  colors?: {hex, share, title?}[];
  /** 8 or 24px tall. sm under a tile, md in a panel or a heading. Default md. */
  size?: 'sm' | 'md';
  /** The hex of the band picked: a panel and accent edge inside it. */
  selected?: string;
  /** Makes each band a button: search by that colour. */
  onPick?: (hex: string) => void;
  /** What the palette is: Palette of dusk_patrol.png. */
  'aria-label'?: string;
}
export declare function PaletteStrip(props: PaletteStripProps): JSX.Element;

export interface PaletteProps {
  /** The palette, largest share first, at most five. share sizes the band (any unit, the API's thousandths); shareText is the share as the screen formatted it (34%), shown beside the code; title is the band's and the swatch's tooltip. */
  colors?: {hex, share, shareText?, title?}[];
  /** md (default): the 24px strip and the codes under it, where the palette is the subject: the viewer's Colours, the head of Like this palette's tab. sm: the 8px strip alone, where it explains a result: under a tile. */
  size?: 'sm' | 'md';
  /** The hex of the colour searched by: its band marked, as PaletteStrip's selected. */
  selected?: string;
  /** Makes each band and each code a button: search by that colour. */
  onPick?: (hex: string) => void;
  /** A right click, the menu key or Shift+F10 on a code: the colour's menu (search by it, copy its code). */
  onMenu?: (hex: string, event: MouseEvent) => void;
  /** No colours: the sentence under the dashed strip, such as why there are none. md only. */
  empty?: string;
  /** What the palette is: Palette of dusk_patrol.png. */
  'aria-label'?: string;
}
export declare function Palette(props: PaletteProps): JSX.Element;

export interface InlineErrorProps {
  /** What failed and, when it helps, what still works, as the screen's text (errorText). Nothing is drawn without it. */
  children?: ReactNode;
  /** Label of one small plain button after the words, such as Try again. */
  action?: string;
  onAction?: () => void;
}
export declare function InlineError(props: InlineErrorProps): JSX.Element;

export interface KeyHintsProps {
  /** The keys, each with what it does. keys are the key names as the screen writes them (Ctrl, Shift, Up): one Badge each, side by side, for a chord or a choice of keys. chord: in table, the keys are pressed together (Ctrl A), so no or stands between them. */
  items?: {keys: string[], text: string, chord?: boolean}[];
  /** row (default): one wrapping line under a list or a review, space-4 between hints. column: one hint under another, beside the thing they act on (a face being drawn, the viewer opened from Review); never a list of a whole screen's keys at a panel's foot (board 222): a control's key is in its own tooltip or menu, the rest in the keyboard help. table: one row per hint, what it does at the left in text, its keys at the right, a raised hair line under each: the keyboard help (board 13) and Settings › Keyboard (board 216) list keys with it. */
  layout?: 'row' | 'column' | 'table';
  /** In table, the word between two keys that each do it (or, from the catalogue): Left or Right. A chord's keys stand side by side without it. */
  or?: string;
  /** Names the list, such as Keys. */
  'aria-label'?: string;
}
export declare function KeyHints(props: KeyHintsProps): JSX.Element;

export interface ReorderListProps {
  /** The rows in the owner's order: the label (a name the user owns, as it is), an Icon before it, or in its place face, a round 20px FaceCutout: a tag's picture, the face a person is recognised by, or with only an icon that icon in the same 20px, so the names line up ({src?, place?, turn?, icon?}, board 230). The Icon is in mute, or in the slate or clay the owner gave a pin (tint: cool, warm), a count after it (alert: as something that needs attention, an alert Badge, as SidebarRow's), a short note at the right (Not found), a tooltip. current: the place the owner is in, drawn as a sidebar's current row with aria-current; pressed: a filter turned on, such as a tag or a site of the sidebar, drawn the same with aria-pressed; muted: cannot be opened now. drop: the row also takes a drop, as a DropTarget ({over, files, onDragOver, onDragLeave, onDrop}): a collection takes files, a tag tags them (board 104); a row of the list dragged over it is never that drop. end: one small control of the row's own after the press and before the cross, such as a MenuButton (xs, plain) with how a part opens (Settings › Viewer panel and Settings › Sidebar, boards 102 and 103). */
  items?: {key, label, icon?, face?, tint?, count?, alert?, note?, title?, current?, pressed?, muted?, drop?, end?}[];
  /** A drop or Ctrl+Shift+Up or Down: the row key goes to position to. The screen stores the order; the list draws it. Without it the rows are not dragged (is-fixed): a list in an order kept elsewhere, such as the most used tags after the chosen ones. */
  onMove?: (key, to: number) => void;
  /** A click, Enter or Space on a row, such as opening a pin. */
  onPress?: (key, event) => void;
  /** A right click on a row, for its menu (a pin's). */
  onContextMenu?: (key, event) => void;
  /** A middle click on a row, such as opening a pin in a new tab. */
  onMiddleClick?: (key) => void;
  /** Adds a small cross at the end of each row, such as Stop showing first. */
  onRemove?: (key) => void;
  /** Names a row's cross, with {name} in it. Default Remove {name}. */
  removeLabel?: string;
  /** How to move a row from the keyboard, in mute under the list and as each row's description, such as Drag, or Ctrl+Shift+Up and Down, to order. */
  moveHint?: string;
  /** One line in mute when there are no rows. */
  empty?: string;
  /** Where the drop line is when the screen says, for a drag from outside the list (the app's items or Explorer's files over the pins) or a still board: before the row at that position; the length for after the last. A drag of a row within the list draws its own. */
  dropAt?: number;
  /** The key of the row being dragged, for a still board: drawn at opacity-cut. */
  dragging?: string | number;
  /** Names the list. */
  'aria-label'?: string;
}
export declare function ReorderList(props: ReorderListProps): JSX.Element;

export interface CardProps {
  /** A level 3 Heading, flush, at the top: what the card is about. */
  title?: string | ReactNode;
  /** The title's Heading level. 3 (default) for a card among others in a section; 2 for a card that is itself a part of a page, with its own lead and state, such as a purpose on Models (board 99): the title in the panel type, space-4 padding. */
  level?: 2 | 3;
  /** Level 2: one or two lines under the title, in mute: what the part gives, what waits without it. */
  lead?: ReactNode;
  /** Short text at the right of the title, in mute. */
  note?: string;
  /** One control at the right of the title, such as a MenuButton. */
  end?: ReactNode;
  /** Buttons at the foot, space-2 apart: what can be done with this one thing. */
  actions?: ReactNode;
  /** Names the card when it has no title. */
  'aria-label'?: string;
  /** What the card holds: a picture and its facts, a few settings, a check's result. */
  children?: ReactNode;
}
export declare function Card(props: CardProps): JSX.Element;

export interface FactsProps {
  /** The facts, in order: a label in the label style over the value; note a line under it in mute; mono for a number; tone (ok, warn, danger) for a value that is a result in words. */
  items?: {label, value, note?, mono?, tone?}[];
  /** At most this many columns, such as the Queue's four: as many when they fit, fewer where a column would be narrower than column-xs, so a narrow window needs no rule of its own. Default: as many as fit at column-xs (160px) each. */
  columns?: number;
  /** One fact to a row for facts that are sentences (the site's Privacy: what goes online, when, and what it sends): the label at the left in the text colour, the value and the note in the two thirds at the right, lines between the rows, no boxes. Under 640px the label stands over them. columns does not apply. */
  rows?: boolean;
}
export declare function Facts(props: FactsProps): JSX.Element;

export interface SnippetProps {
  /** The text, exactly as it is copied: a path, a command, a client's settings. */
  children?: string;
  /** Above the well in label type: Claude Desktop, Claude Code. */
  label?: string;
  /** Names the text when it has no label. */
  'aria-label'?: string;
  /** Default Copy. */
  copyLabel?: string;
  /** Shown for two seconds after a copy, with the check icon. Default Copied. */
  copiedLabel?: string;
  /** The copied state, for a still board; leave out to let it keep its own. */
  copied?: boolean;
  /** The screen copies the text (Go writes the clipboard) and the button says Copied. */
  onCopy?: () => void;
}
export declare function Snippet(props: SnippetProps): JSX.Element;

export interface ArticleProps {
  /** The article's title, in the display style (28/34). */
  title?: string;
  /** Over the title in label type: where the article sits, such as the guide's section (Sequences). */
  kicker?: string;
  /** One or two sentences under the title, in reading type in mute: what the article lets you do. */
  lead?: string;
  /** A line of facts under the lead in count size: the version it was written for, how long it takes. */
  meta?: string;
  /** The body, as plain markup: h2, h3, p, ul, ol, a, code, key Badges, and Callout, Figure, Snippet and KeyHints between the paragraphs. */
  children?: ReactNode;
  /** Under the body, over a hairline: the PageNav, a Was this page useful line, the date. */
  end?: ReactNode;
  /** Names the article when its title does not say enough. */
  'aria-label'?: string;
}
export declare function Article(props: ArticleProps): JSX.Element;

export interface CalloutProps {
  /** note (the info icon): something worth knowing. tip (sparkle): a quicker way. caution (alert, the icon and the word in warn): something that cannot be undone or costs a lot. Default note. */
  tone?: 'note' | 'tip' | 'caution';
  /** The kind in a word, first, in 600: Note, Tip, Caution (the screen's text, so it translates). */
  label?: string;
  /** A few words after the label, in 600, when the box says one thing with a name. */
  title?: string;
  /** One to three sentences. */
  children?: ReactNode;
}
export declare function Callout(props: CalloutProps): JSX.Element;

export interface FigureProps {
  /** The screen shown: the board's own components laid out as the screen, shown at zoom. */
  children?: ReactNode;
  /** In place of children, in the built guide: an image of the app. It fills the frame's width at its own proportions. */
  src?: string;
  /** The image's size in pixels, with height, so its place is kept before it loads. */
  width?: number;
  height?: number;
  /** How small the screen inside is drawn, such as 0.5 for a 1440px screen in a 720px frame. */
  zoom?: number;
  /** The frame's aspect ratio, 16 / 10 for a window; what does not fit is cut at the frame. */
  ratio?: string;
  /** The placeholder's fill while there is no screen (var(--thumb-cool)). */
  tone?: string;
  /** Numbered marks over the screen, x and y in percent of the frame; numbered 1, 2, 3 in order unless n is given. The caption or the text says what each number is. */
  marks?: {n?, x, y}[];
  /** window (default): a 1px line edge on the bg ground, as the app's window. plain: no edge, for a picture that is not a screen. */
  frame?: 'window' | 'plain';
  /** Under the frame in mute: what to look at. */
  caption?: string;
  /** What the picture shows, for a screen reader. */
  alt?: string;
}
export declare function Figure(props: FigureProps): JSX.Element;

export interface PageNavProps {
  /** The article before: its word (Previous) over its title. Leave out on the first. */
  prev?: {label, title};
  /** The article after, at the right. Leave out on the last. */
  next?: {label, title};
  onPrev?: () => void;
  onNext?: () => void;
  /** Names the navigation: Other articles. */
  'aria-label'?: string;
}
export declare function PageNav(props: PageNavProps): JSX.Element;

export interface WordmarkProps {
  /** The product's name; default smidja explorer, as the window, the tray and the installer say. */
  name?: string;
  /** Leave out: the app's mark is drawn, the loupe over pixel tiles (design/icons/07-loupe-pixel.svg). Give one only for a picture of the mark at another size. */
  mark?: ReactNode;
  /** light (default) for a light or unknown ground: the paper tiles keep their stone edge. dark only where the ground is known to be dark: the mark as picked (07-loupe-pixel-on-dark.svg). */
  ground?: 'light' | 'dark';
  /** sm (default): title type, the mark 32px, in the site's bar and foot and the guide's head. lg: display type, the mark 48px, the home page and About. xs: body type, the mark 16px, in the window's TitleBar only (board 180). */
  size?: 'xs' | 'sm' | 'lg';
  /** Tooltip. */
  title?: string;
}
export declare function Wordmark(props: WordmarkProps): JSX.Element;

export interface SiteHeaderProps {
  /** A Wordmark, at the left; it links to the home page. */
  wordmark?: ReactNode;
  /** The site's pages: Features, Guide, Download, Privacy. The page you are on is current: a chip fill and 600, and aria-current. */
  links?: {label, href?, current?}[];
  /** Names the pages' list. */
  navLabel?: string;
  /** The other language in its own words (Čeština on an English page, English on a Czech one); a link to the same page in it. */
  languageLabel?: string;
  languageHref?: string;
  /** The other language's code, for the link's lang. */
  languageLang?: string;
  /** The one primary button, Download, at the right; left out on the download page itself. */
  downloadLabel?: string;
  onDownload?: () => void;
  /** Below the narrow breakpoint: the pages fold into a menu button at the right, opened under the bar; Download moves into the page. */
  narrow?: boolean;
  /** The narrow menu open, for a still board; leave out to let it keep its own. */
  open?: boolean;
  onToggle?: (open: boolean) => void;
  /** Names the menu button: Pages. */
  menuLabel?: string;
}
export declare function SiteHeader(props: SiteHeaderProps): JSX.Element;

export interface SiteFooterProps {
  /** A Wordmark, over a line about the app. */
  wordmark?: ReactNode;
  /** One sentence under the wordmark. */
  about?: string;
  /** Columns of links under their labels: Product, Guide, Project. */
  columns?: {title, links: string[]}[];
  /** The last line over a hairline: the licence, the source, the language. */
  note?: ReactNode;
}
export declare function SiteFooter(props: SiteFooterProps): JSX.Element;

export interface FeatureBlockProps {
  /** What the feature lets you do, in the display style (28/34); hero 40/48. */
  title?: string;
  /** Over the title in label type: the feature's name when the title is a sentence. */
  kicker?: string;
  /** One or two sentences in reading type, mute. */
  children?: ReactNode;
  /** Up to four short points, each with the check icon. */
  points?: string[];
  /** A Figure of the app doing it. */
  figure?: ReactNode;
  /** Where the figure sits; the site alternates them down a page. Default end. */
  side?: 'start' | 'end';
  /** hero: the first block of the home page, the title h1 in hero type and actions under the points. */
  level?: 'section' | 'hero';
  /** Hero only: the DownloadButton and one plain link. */
  actions?: ReactNode;
  /** The figure under the words whatever the width: a narrow board, or a block in one column. */
  stacked?: boolean;
  /** Retired with ScrollStory, which alone sets it (board 203): the point the reader is at, that point in text, the others in mute. Leave out: every point in text. */
  lit?: number;
}
export declare function FeatureBlock(props: FeatureBlockProps): JSX.Element;

export interface DownloadButtonProps {
  /** What you get: Download for Windows. */
  label?: string;
  /** Under it, smaller: the version, the kind of file and its size (Version 0.9 · installer · 41 MB). */
  detail?: string;
  /** The file's address. */
  href?: string;
  /** lg (default): the hero and the download page. md: in a release's notes. */
  size?: 'lg' | 'md';
  onClick?: () => void;
}
export declare function DownloadButton(props: DownloadButtonProps): JSX.Element;

export interface FaceBoxProps {
  /** The box's left edge as a fraction of the picture's width, 0 to 1. */
  x?: number;
  /** Its top edge as a fraction of the picture's height, 0 to 1. */
  y?: number;
  /** Its width as a fraction of the picture's width. */
  width?: number;
  /** Its height as a fraction of the picture's height. */
  height?: number;
  /** yours: a person's, the owner said who it is or the picture's tag takes it as its example (board 147), a full 2px line and the name. suggested: a dashed 2px line, the name and its score. none: no one named, a thin 1px line and no words. unread: too small or unclear to be read, thin and dotted, never pressed. Default none. */
  look?: 'yours' | 'suggested' | 'none' | 'unread';
  /** The name (Mira Hoshi), for a suggestion with its score (Kei Arima? 84%), on a small plate under the lower left corner, on one line. Shown for yours and suggested only. */
  label?: string;
  /** The strong state: the face whose row is under the pointer, or the box under it. */
  active?: boolean;
  /** Makes it a button: opens the face's menu. Not for unread. */
  onClick?: () => void;
  /** Makes it a box the owner drags and sizes, in place of onClick: the square of a tag's picture (board 231). It takes the focus and is a slider to a screen reader, its place and size read out as valueText; the screen moves it. */
  move?: {value, valueText, describedBy?, onPointerDown, onPointerMove, onPointerUp, onWheel, onKeyDown};
  /** Names it: Mira Hoshi, A face, no one named. Default the label. */
  'aria-label'?: string;
}
export declare function FaceBox(props: FaceBoxProps): JSX.Element;

export interface FaceCutoutProps {
  /** The picture the face is cut from: the file's own thumbnail. Without one the frame is empty. */
  src?: string;
  /** Where the picture goes in the frame, in px, so that the face fills it: the picture's size and its offset from the frame's top left. The screen works it out from the face's box. Without one the picture covers the frame. */
  place?: {width, height, left, top};
  /** Quarter turns clockwise the picture is drawn with; place is where it goes once turned. Default 0. */
  turn?: 0 | 1 | 2 | 3;
  /** Without a picture: the icon in its middle at 16px, a tag's kind (board 230). Round it has no ground, so pictures and icons of a list keep one edge; square it stands on the raised ground. */
  icon?: IconName;
  /** The frame's side in px: 20 in a row of a list, 40 in a row of faces, 56 among a tag's faces, 72 beside Why and where a tag is shown alone, 96 in the grid of the Faces view. Default 40. */
  size?: number;
  /** round where the face stands for a person in place of an icon: a tag's row. Default square. */
  shape?: 'square' | 'round';
  /** Dashed and empty: a picture that gave no face yet and waits for the owner's answer. */
  waiting?: boolean;
  /** A flat colour in place of a picture, for a mockup. */
  tone?: string;
  /** Ticked in a grid of faces (the Faces view, board 151): the 3px accent edge of a selected GridTile, and aria-pressed on the button. Leave out where faces are not selected. */
  selected?: boolean;
  /** For a still board: drawn with the ring, the face the keys are on. */
  focused?: boolean;
  /** Only suggested, not yet the owner's: a face the match suggests for a person (board 163). A 1px dashed mute edge inside the frame, as GridTile's suggested; a face the owner confirmed is drawn without it. */
  suggested?: boolean;
  /** In a grid of faces: a short word at the bottom left on a panel fill in mono, as GridTile's badge: the match's score of a suggested face (91%). The screen formats it. */
  badge?: string;
  /** In a grid of faces: one control at the top left over the face, as GridTile's overlay: Review's tick, a Checkbox with onPicture (board 163). Its presses stay in it. With children or badge the cut-out stands in a positioned box of its size, so the tick is never inside the cut-out's button. */
  children?: ReactNode;
  /** Makes it a button: opens the face's picture, or its menu; in a grid of faces the screen reads Ctrl and Shift from the event to tick a run, as Review's tiles. */
  onClick?: (event) => void;
  /** Names it: The matched face, A face used, 3 of 9. Without a name it is decoration beside words that say who it is. */
  'aria-label'?: string;
}
export declare function FaceCutout(props: FaceCutoutProps): JSX.Element;

export interface StripProps {
  /** The tiles in their order. On a board, GridTile props each (src, tone, height, label, suggested; name or alt names the button); in the app any item, drawn by renderTile. */
  items?: T[];
  /** The index of the item shown: chosen (a selected GridTile) and kept in view. Leave out to let it keep its own (defaultCurrent). */
  current?: number;
  /** The tile of an item, a GridTile at the strip's one height: selected when current, with a caption or dashed (suggested) as its screen says, such as a sequence's step and its role. */
  renderTile?: (item: T, current: boolean) => ReactNode;
  /** A click, or Left and Right from a tile: show this item. */
  onShow?: (index: number) => void;
  /** Centre the tiles when they take less than the width, as the viewer's strip does. */
  centred?: boolean;
  /** What the strip shows: Files in this folder, Steps of this sequence. */
  'aria-label'?: string;
}
export declare function Strip(props: StripProps): JSX.Element;

export interface TitleBarProps {
  /** The product's name beside the mark; default smidja explorer, as Wordmark. */
  name?: string;
  /** mark: the mark alone, the name its tooltip and accessible name; the window's use, with tabs. name (default): the mark and the name, a Wordmark xs, for the bar of its own. none: neither. */
  brand?: 'name' | 'mark' | 'none';
  /** As Wordmark: dark only on a known dark ground (Graphite). */
  ground?: 'light' | 'dark';
  /** The tabs (a Tabs with fit shrink, and +) on the bar's own line after the mark: the window's one row. They shrink to tab-min, then scroll, before the empty part after them falls under caption-drag. Leave out only for a bar of its own (board 180's option A, dropped). */
  tabs?: ReactNode;
  /** The window's own items before its buttons: the pills of the work going on and the Tools menu, centred on the bar's line, at the right end of an area at least caption-end wide when the tabs share the line. */
  children?: ReactNode;
  /** Names the minimise button. Default Minimise. */
  minimiseLabel?: string;
  /** Names the maximise button. Default Maximise. */
  maximiseLabel?: string;
  /** The window is maximised: the middle button is Restore, its face the restore icon (two boxes), named by restoreLabel. The screen passes the window's state and changes it on every maximise and restore, by the button, a double click on the caption or Windows' snap. */
  maximised?: boolean;
  /** Names the middle button while maximised. Default Restore. */
  restoreLabel?: string;
  /** Names the close button. Default Close. */
  closeLabel?: string;
  onMinimise?: () => void;
  /** Maximise, or restore a maximised window (with maximised). */
  onMaximise?: () => void;
  onClose?: () => void;
  /** Draws a button under the pointer, for a still board: close turns danger. */
  hovered?: 'minimise' | 'maximise' | 'close';
  /** What the bar is: Window. */
  'aria-label'?: string;
}
export declare function TitleBar(props: TitleBarProps): JSX.Element;

export interface RevealProps {
  /** The part of the page that comes into view: a band's heading, a Card, a Facts item. */
  children?: ReactNode;
  /** Its place in a row of parts revealed together: each waits motion-stagger more than the one before. Default 0. */
  index?: number;
  /** The element it is drawn as. Default div; li in a list. */
  as?: string;
  /** For a still board: false draws it before it came into view, true after. Leave out on a page: it shows itself the first time it is in view. */
  shown?: boolean;
}
export declare function Reveal(props: RevealProps): JSX.Element;

export interface TileWallProps {
  /** The pictures, dealt to the rows in turn; ratio is width over height, default 0.75. The site gives 24 to 36 of the demo library's thumbnails. */
  tiles?: { src?: string; tone?: string; ratio?: number }[];
  /** How many rows. Default 3. */
  rows?: number;
  /** Each tile's height in px. Default 120 (thumb-md). */
  height?: number;
  /** Holds it where it is: a still board, or a page that asks for less. */
  still?: boolean;
}
export declare function TileWall(props: TileWallProps): JSX.Element;

export interface ShowcaseProps {
  /** One per feature: the tab's name and the Figure of the app doing it. */
  items?: { label: string; icon?: IconName; figure: ReactNode }[];
  /** The index shown. Leave out to let it keep its own (defaultValue). */
  value?: number;
  /** The first shown. Default 0. */
  defaultValue?: number;
  /** Called when it moves on or a tab is chosen. */
  onChange?: (index: number) => void;
  /** Moves on by itself every motion-turn, once round and back to the first, then stays. Default true; never under reduced motion. */
  auto?: boolean;
  /** Draws it waiting, as under the pointer: for a still board. */
  paused?: boolean;
  /** For a still board: how far the current tab's line has filled, 0 to 1; it does not move. */
  progress?: number;
  /** What the tabs choose between: What it does. */
  'aria-label'?: string;
}
export declare function Showcase(props: ShowcaseProps): JSX.Element;

export interface FeatureTilesProps {
  /** The features in order, as FeatureBlock's words, and the Figure under them; two or four of them. */
  items?: { kicker?: string; title: string; text?: ReactNode; points?: string[]; figure: ReactNode }[];
  /** The PlayButton of what the tiles play. Leave out where nothing plays. */
  control?: ReactNode;
  /** One column whatever the width: a narrow board. */
  stacked?: boolean;
}
export declare function FeatureTiles(props: FeatureTilesProps): JSX.Element;

export interface PlayButtonProps {
  /** playing: Pause. paused: Play. over: Play again, once all of it has played. idle: nothing to say yet, the button gone and its place kept. Default playing. */
  state?: 'playing' | 'paused' | 'over' | 'idle';
  /** Pause. */
  pauseText?: string;
  /** Play. */
  playText?: string;
  /** Play again. */
  againText?: string;
  /** Its icon alone while it plays or is held, its word kept for a screen reader: over a narrow page's words. */
  compact?: boolean;
  /** A press; what it means is the state's. */
  onClick?: () => void;
}
export declare function PlayButton(props: PlayButtonProps): JSX.Element;

export interface ScrollStoryProps {
  /** The features in order, as FeatureBlock's props: their words, and the Figure shown while each is in the middle of the view. With lens: spots, one per point, where in the frame (percent) that point is seen, null for a point the screen does not show; backdrop, the screenshot's address for the glow behind the frame. */
  steps?: { kicker?: string; title: string; text?: ReactNode; points?: string[]; figure: ReactNode; spots?: ({x: number; y: number} | null)[]; backdrop?: string }[];
  /** Where the frame stays. alternate: the frame two thirds wide, the words a third, changing sides with every step (the site). Default end. */
  side?: 'start' | 'end' | 'alternate';
  /** For a still board: the step shown, the others' words in mute. Leave out on a page: the step in the middle of the view. */
  current?: number;
  /** Each step's height, the scroll it takes. Default the frame's height and 48px; a board gives px. */
  stepHeight?: string;
  /** A column of FeatureBlocks, each with its own figure, whatever the width: a narrow board. */
  stacked?: boolean;
  /** Version 3 (board 203): a counter over each step's words with a line that fills as the step is read; the points lit one by one, the frame moving in on each point's spot (story-zoom, motion-lens), the rest of the frame dimmed round it; the screenshot glowing behind the frame (story-blur, opacity-glow). */
  lens?: boolean;
  /** For a still board with lens: the point lit in the current step, -1 for none (the whole screen). */
  point?: number;
  /** For a still board with lens: how far the current step is read, 0 to 1 (the counter's line). */
  progress?: number;
  /** Names the list of steps. */
  'aria-label'?: string;
}
export declare function ScrollStory(props: ScrollStoryProps): JSX.Element;

export interface TryDemoProps {
  /** The demo's pictures, each with the words it is found by (its tags and the words of its description); 18 to 24 of the demo library's. */
  tiles?: { id: string; src?: string; tone?: string; ratio?: string; title?: string; words: string[] }[];
  /** The searches offered as chips: what the chip says, what it types, a colour's Swatch, and, for a search the page cannot work out (a sentence, a colour), the pictures it finds in their order, as the app found them. */
  samples?: { label: string; query: string; swatch?: string; matches?: string[] }[];
  /** Runs the samples once each when it is in view, with a PlayButton at their end. Never under reduced motion. */
  autoplay?: boolean;
  /** As Field: Try a tag, a word or a sentence. */
  placeholder?: string;
  /** Before the chips: Try. */
  samplesLabel?: string;
  /** Under the grid while a search is in the field, {n} the pictures found and {count} all: {n} of {count} pictures. */
  countText?: string;
  /** Under the grid with nothing in the field: 24 pictures of the demo library. */
  allText?: string;
  /** Under the grid when nothing matches: No picture here has that word. The app would also search by meaning. */
  emptyText?: string;
  /** For a still board: the text in the field. */
  value?: string;
  /** The button while the samples run: Pause. */
  pauseText?: string;
  /** The button once held: Play. */
  playText?: string;
  /** The button once all have run: Play again. */
  againText?: string;
  /** For a still board: draws the button in that state, with nothing running. */
  playing?: 'playing' | 'paused' | 'over' | 'idle';
  /** For a still board: the chip pressed, its matches the answer. */
  sample?: number;
  /** Names the field: Search the demo pictures. */
  'aria-label'?: string;
}
export declare function TryDemo(props: TryDemoProps): JSX.Element;

export interface BlockFrameProps {
  /** The place's title, from the extension's manifest: Source lookup. */
  title?: string;
  /** The view's own title, in mute after the place's: 3 matches. */
  viewTitle?: string;
  /** The extension's icon of the system, from its manifest. Default extension. */
  icon?: IconName;
  /** Or the extension's own picture, from its package, through ExtensionIcon; falls back to icon if it does not load. */
  iconSrc?: string;
  /** 3 in a panel (the viewer's info panel), 2 in a tool tab. Default 3. */
  level?: 2 | 3;
  /** Default ready. loading with children keeps the last view under a dimmed body; without, three bars. */
  state?: 'ready' | 'loading' | 'failed' | 'unreachable' | 'needs' | 'off';
  /** The state's line: Source lookup could not answer, Not reachable, Needs something to run, Switched off. */
  stateTitle?: string;
  /** Under it in mute: the reason, the extension's own message. */
  reason?: string;
  /** With needs: what to run, as a Snippet to copy (pip install "pillow>=10"). */
  needs?: string;
  /** The needs Snippet's button, in the app's words. Default Copy. */
  copyLabel?: string;
  /** The button's words for two seconds after a copy. Default Copied. */
  copiedLabel?: string;
  /** The needs Snippet's copy: the app puts the text on the clipboard. */
  onCopy?: () => void;
  /** The state's one button: Try again, Start again, Switch on. */
  action?: string;
  onAction?: () => void;
  /** The head's menu, in the place's words: Refresh, Open log, Settings of this extension. Leave out for none (a dialog's frame). */
  menu?: Menu items;
  /** Names the head's menu button: More for Source lookup. Default More. */
  menuLabel?: string;
  onMenu?: (value: 'refresh' | 'log' | 'settings') => void;
  /** Under the body in mute: From Source lookup, in a dialog or where the title is not the extension's name. */
  from?: string;
  /** Draws it as a raised panel with its own edge, for a tool tab. */
  panel?: boolean;
  /** The view's blocks, drawn by the system's components. */
  children?: ReactNode;
  /** Default Loading. */
  loadingLabel?: string;
  /** Folds, as a part of the viewer's panel does: the chevron, icon and title become one button with aria-expanded, inside the heading; folded, only the head is drawn and the view is not asked for. */
  open?: boolean;
  /** Folds, open or folded at first, keeping its own state. */
  defaultOpen?: boolean;
  onToggle?: (open: boolean) => void;
  /** While folded, in mute after the title in place of the view's title: 3 matches, Not asked yet. */
  summary?: string;
}
export declare function BlockFrame(props: BlockFrameProps): JSX.Element;

export interface ImageMapProps {
  /** The picture the extension made, from the app's route. */
  src?: string;
  /** Required by the block: what the picture shows. */
  alt?: string;
  /** The picture's own width in pixels: the hotspots' coordinates are in these. */
  width?: number;
  /** The picture's own height in pixels. */
  height?: number;
  /** Places to press: rect [x1, y1, x2, y2], poly [x, y, …]. preview, a CSS background shown over the label in the tooltip: the thumbnail of the file it names, a colour on a board. */
  hotspots?: {shape: 'rect' | 'poly', coords: number[], label: string, preview?: string}[];
  /** For a board: the hotspot under the pointer. */
  hovered?: number;
  /** For a board: the hotspot with the focus ring. */
  focused?: number;
  /** A press, Enter or Space on a hotspot. */
  onHotspot?: (index: number) => void;
  /** For a board without a picture: the stage's colour. */
  tone?: string;
  /** Under the picture in mute. */
  caption?: string;
  /** With onZoom: names a quiet xs icon Button with zoom-in at the picture's top right, its tooltip too (View larger), the last Tab stop after the hotspots; the picture takes the zoom-in pointer. */
  zoomLabel?: string;
  /** The zoom button pressed, or the picture pressed outside the hotspots: the place opens the picture whole in a Lightbox. A place that already takes a press on the picture (an image block's clickable) keeps that press; only the button opens it. */
  onZoom?: () => void;
  /** Whether a press on the picture outside the hotspots zooms too. Default true; false where the place takes that press itself (an image block's clickable): then only the button opens it. */
  zoomOnPicture?: boolean;
  /** For a board without a picture: drawn on the stage. */
  children?: ReactNode;
}
export declare function ImageMap(props: ImageMapProps): JSX.Element;

export interface ChartProps {
  /** Default bar. */
  kind?: 'bar' | 'line' | 'scatter' | 'heatmap';
  /** At most 10 series. The first in chart-1 (accent), the next five in chart-2 to chart-6; the seventh to the tenth take the six colours again in a second pass, a line dashed (chart-dash) and a bar or a dot hollow (a stroke-strong edge in the colour on panel), their legend keys hollow too. */
  series?: {name: string, points: {x: string | number, y: number, label?: string}[]}[];
  /** A heatmap's cells, shaded by v in chart-1. */
  cells?: {x: string, y: string, v: number}[];
  /** Above, in label weight. */
  title?: string;
  /** Names the x axis in the table. */
  xLabel?: string;
  /** Names the y axis, under the chart and in the table. */
  yLabel?: string;
  /** Default 240. */
  height?: number;
  /** The width before it is measured; it then fills its place. */
  width?: number;
  /** For a board: the point with the focus, its value drawn beside it. */
  focus?: {series: number, point: number};
  /** Shows the numbers as a Table; the head's button turns it. */
  asTable?: boolean;
  onTable?: (table: boolean) => void;
  /** Default Show as table. */
  tableLabel?: string;
  /** The names of the table's columns when the axes have none: over the series, a heatmap's rows and values, x and y. */
  labels?: {series?: string, row?: string, value?: string, x?: string, y?: string};
  /** A bar chart's series on top of each other, not side by side. */
  stacked?: boolean;
  /** An x as it is written under the plot and in the table: a date, a number in the owner's language. */
  formatX?: (x: string | number) => string;
  /** A value as it is written at the gridlines, beside a mark and in the table. */
  formatY?: (y: number) => string;
  /** A mark's name for a screen reader, from its series, its x and its value as written. Default x: y. */
  pointName?: (series: string, x: string, y: string) => string;
  /** A press, Enter or Space on a mark; of a heatmap, series 0 and the cell's index. */
  onPoint?: (at: {series: number, point: number}) => void;
  /** What the chart shows, for screen readers. */
  'aria-label'?: string;
}
export declare function Chart(props: ChartProps): JSX.Element;

export interface CanvasFrameProps {
  /** On a board, a picture of the extension's component; in the app, its sandboxed iframe. */
  children?: ReactNode;
  /** The component's height in px, 40 to 2,000. Default 320. */
  height?: number;
  /** The extension's name, shown in the corner while the pointer is over it. */
  from?: string;
  /** For a board: the pointer over it. */
  hovered?: boolean;
  /** The focus is inside: the ring on its edge. */
  focused?: boolean;
  /** While focused, bottom left: Esc gives the focus back. */
  escapeHint?: string;
  /** For a board: the component asked past the place's limit; a warn line at the foot. */
  resizing?: boolean;
}
export declare function CanvasFrame(props: CanvasFrameProps): JSX.Element;

export interface PermissionListProps {
  /** Grouped: What it is given, What it may read, What it may change, Where it shows, What it hears. A Permission is {id, label, line?, kind?, granted?, always?, added?, warn?}; kind is give, write, place or event; warn marks one the profile asks with a warning (paths, the files themselves, the place). open sets a group's fold at first in a long list. */
  groups?: {title: string, items: Permission[], open?: boolean}[];
  /** Its words in the app's language, in one object: newLabel the mark of a permission added (New); givenLabel(given, of) a group's count in a long list (n of m given); allLabel(group) the group tick's name, a whole sentence with the group's title (All of <group>); moreLabel(n) the button under an open group's rows that need a decision (Show the other n); noneLabel said when nothing matches the find field (No permission matches). Each defaults to the English in brackets on a board. */
  words?: {newLabel, givenLabel, allLabel, moreLabel, noneLabel};
  /** One line over the list, from the screen: how many are asked, how many are new, how many may change the library, how many are off. Give it whenever the list folds. */
  summary?: string;
  /** More rows than this and the groups fold. Default 12. */
  foldAt?: number;
  /** With it, a long list has a search Field over it (its name and placeholder), matching label, name and line; groups with a match open while it is typed in. */
  findLabel?: string;
  /** Text in the find field at first, for a board. */
  defaultQuery?: string;
  /** A check or a cross in place of each Checkbox, for a list to read (the extension's Overview). */
  readOnly?: boolean;
  /** Called once per permission, also for each one a group tick changes. */
  onChange?: (id: string, granted: boolean) => void;
  'aria-label'?: string;
}
export declare function PermissionList(props: PermissionListProps): JSX.Element;

export interface ProseProps {
  /** Paragraphs and lists: p, ul, ol, li, strong, em, code, a; never raw HTML from elsewhere. */
  children?: ComponentChildren;
  /** body (13/20) by default; reading (15/24) for a long text in its own tab. */
  variant?: 'body' | 'reading';
  /** In mute, for a note under something else. */
  muted?: boolean;
  /** div (default) for parsed paragraphs and lists; p for one plain paragraph, so the text is not a paragraph inside a box. */
  as?: 'p' | 'div';
}
export declare function Prose(props: ProseProps): JSX.Element;

export interface ExtensionIconProps {
  /** An icon of the system, by name, as the manifest's icon names it. Default extension; also the fallback when src fails. */
  name?: IconName;
  /** The extension's own picture, when the manifest's icon is {"file"}: SVG or PNG from its package, checked by the app and served from the app's own route, never an outside address. */
  src?: string;
  /** 16 in a row, a menu and a frame's head; 32 on the extension's page, in a review and in Installed's list; 48 on a card of the catalogue; 64 on a large card of Discover's gallery (board 225). Default 16. */
  size?: 16 | 20 | 24 | 32 | 48 | 64;
  /** For a board: the picture failed the app's check or did not load, so the system's icon is shown. */
  failed?: boolean;
  /** Alternative text; without it the mark is decorative, as the name always stands beside it. */
  label?: string;
  /** Tooltip, for a board's note. */
  title?: string;
}
export declare function ExtensionIcon(props: ExtensionIconProps): JSX.Element;

export interface TrustMarkProps {
  /** Default unsigned. verified-publisher is verified under the marketplace index's own word, so Go passes the index's level as it is. revoked: the version or its key was revoked by the marketplace; it replaces the level wherever the installed one is named (board 211). */
  level?: 'unsigned' | 'signed' | 'verified' | 'verified-publisher' | 'reviewed' | 'refused' | 'revoked';
  /** After the level in mute: the key's fingerprint, the publisher's name, the version reviewed. */
  detail?: string;
  /** The detail in mono, for a fingerprint. */
  mono?: boolean;
  /** Replaces the level's word, for another language. */
  label?: string;
  /** Tooltip: what the level means, in one line. */
  title?: string;
}
export declare function TrustMark(props: TrustMarkProps): JSX.Element;

export interface ChooserProps {
  /** What is chosen: a library folder (only folders are listed), or a library file (folders to open, then files). Default folder. */
  pick?: 'folder' | 'file';
  /** Where it is, from the top of what may be seen (Rule engine may see, or the library), to the folder open: Breadcrumbs. */
  crumbs?: string[];
  /** A crumb pressed: go to that folder. */
  onNavigate?: (index: number) => void;
  /** At the end of the path, as text the screen formatted: 1,284 pictures, 14 folders. */
  badge?: string;
  /** The rows Go sent, in its order: kind folder (the default) or file; count at the right in mono (a folder's pictures); detail in mute after the name (a found row's folder while finding); src a file's thumbnail (24 px), tint cool or warm its place while it loads; title the whole path. Only what the extension may see and nothing the never-send rules hold back: the chooser never filters. */
  items?: {key, name, kind?, count?, detail?, src?, tint?, muted?, title?}[];
  /** The key of the row picked: the chip fill and the 3px bar, as a current SidebarRow. */
  value?: string;
  /** A row clicked, or the pick moved by the keys. */
  onPick?: (key: string) => void;
  /** A folder opened: double-click, Right, or Enter when files are chosen. */
  onOpen?: (key: string) => void;
  /** Left or Backspace in the rows: the folder above, never above the top crumb. */
  onUp?: () => void;
  /** Enter on a file (files) or on a folder (folders), or a file double-clicked: the same as the Dialog's confirm. */
  onChoose?: (key: string) => void;
  /** With it, a find Field beside the path (its name and placeholder): Find in anatomy. Go finds by name below the open folder, within what may be seen, and sends the rows with detail. Give it wherever the library is large. */
  findLabel?: string;
  /** The words in the find field. */
  query?: string;
  /** The find field typed in; Escape in it with words clears them, and only then does it close the dialog. */
  onQuery?: (text: string) => void;
  /** In place of the rows: loading the first read past wait-slow (a Status), empty (no folders or files here), none (nothing found), failed (LoadFailed with Try again). Default ready; no rows is empty. */
  state?: 'ready' | 'loading' | 'empty' | 'none' | 'failed';
  /** Its words in the app's language, in one object; each defaults to the English of the boards. */
  words?: {path, list, loading, empty, emptyDetail, none, noneDetail, failed, failedDetail, retry};
  /** Try again, in the failed state. */
  onRetry?: () => void;
  /** One line under the rows in mute: what is held to, Only the folders Rule engine may see. Files your never-send rules hold back are not shown. */
  note?: string;
  /** Rows in view before the list scrolls. Default 9. */
  rows?: number;
  /** What is chosen, as the field's label: Folder. */
  'aria-label'?: string;
}
export declare function Chooser(props: ChooserProps): JSX.Element;

export interface ExtensionCardProps {
  /** The extension's title in the app's language, from the index; its press opens the extension's page (onOpen), and that press covers the whole card. */
  name?: string;
  /** The publisher's name, after it in mute. */
  publisher?: string;
  /** Where it is listed, after the publisher: smidja marketplace, smidja-explorer-extensions. Give it while more than one source is switched on. */
  source?: string;
  /** One line of what it does (the index's about, cut): two lines at most on a card, one on a row. */
  summary?: string;
  /** As ExtensionIcon name: the index's icon, also the fallback of src. */
  icon?: IconName;
  /** As ExtensionIcon src: its own picture, read from the index's iconUrl and checked against iconSha256, served from the app's own route. */
  src?: string;
  /** The level of the version it would install (the newest the owner may install): a TrustMark. */
  level?: TrustMark level;
  /** The level's word in the app's language, as TrustMark label; without it the system's English word. */
  levelLabel?: string;
  /** After the level: the version reviewed, the publisher verified. */
  levelDetail?: string;
  /** What the level means, in one line: the TrustMark's tooltip. */
  levelTitle?: string;
  /** How it stands on this computer, as a Status after the level: installed (ok), update (an update to review, the download icon), revoked (danger: the installed version was revoked), below (warn: under the least level set), needs (warn: needs a newer smidja explorer), off (idle: switched off, where no switch is drawn), failed (danger: stopped after failing, list). Default none: nothing drawn. */
  state?: 'none' | 'installed' | 'update' | 'revoked' | 'below' | 'needs' | 'off' | 'failed';
  /** The state's words: Installed, 0.2.0 to review, 0.4.1 revoked, Below your least level, Needs smidja explorer 1.6. */
  stateLabel?: string;
  /** One quiet button at the foot: Install, Update, Open. Its press never installs: it opens the review. */
  action?: string;
  /** As Banner: disabled with its reason (below the least level), or busy while the package downloads. */
  actionState?: { disabled?: boolean; reason?: string; busy?: boolean };
  onAction?: () => void;
  /** The name pressed, or Enter on it: the extension's page. */
  onOpen?: () => void;
  /** card (default) in Discover's grid; row, one line, in Discover under 720 px and in a list of results; list, Installed's row (board 224): the mark at 32, the name over publisher and version, the line, a Status only when something waits (an update, a failure, a revoked version), the toggle and Open. */
  layout?: 'card' | 'row' | 'list';
  /** Card only. lg (board 225): Discover's gallery: the mark at 64, the name at 15 px, space-4 inside, and asks under the line. Default md. */
  size?: 'md' | 'lg';
  /** lg only: what it asks for at a glance, from its manifest's permissions, two or three short items in mute with an icon each: Reads file facts, Reaches saucenao.com, Adds tags. The full list stays on its page and in the review. */
  asks?: (string | { icon?: IconName; label: string })[];
  /** The installed version, after the publisher (list). */
  version?: string;
  /** list only: the extension's own on and off, a Switch before Open, named by label (Source lookup on). Off, the row is muted. */
  toggle?: { checked: boolean; label: string; onChange?: (on: boolean) => void; disabled?: boolean; reason?: string };
  /** Name and line in mute: listed, but cannot be installed here (needs); on list, an extension switched off. */
  muted?: boolean;
  /** For a board: the ring, as when the name has the keyboard's focus. */
  focus?: boolean;
  /** For a board: its picture failed the app's check, the system icon is shown. */
  failed?: boolean;
}
export declare function ExtensionCard(props: ExtensionCardProps): JSX.Element;

export interface SettingRowProps {
  /** What the setting is, in 500: Extensions on. With controlId it is the control's <label>, so a click on it presses the switch. */
  title?: string;
  /** What it does, one or two short sentences under the title in mute, never inline after it: Off stops them all: their parts, commands and background lines go until you switch them on. */
  hint?: string;
  /** The control, at the row's right end: a Switch (with aria-label the title), a SegmentedControl, a MenuButton, a Slider, a small Button. One control; a setting with two is two rows. */
  control?: ReactNode;
  /** The control's id: the title becomes its label and the hint its description (aria-describedby <id>-hint). */
  controlId?: string;
  /** What belongs to the setting under its hint: a Status, an InlineError, a path in mono, a short list. Not another setting. */
  children?: ReactNode;
  /** raised (default): its own raised ground, radius-md, space-2 space-3 inside, a setting on a section's panel. plain: no ground, space-2 above and below, a setting inside a Card or a panel that already has one (an extension's page, board 191). */
  variant?: 'raised' | 'plain';
  /** The title in mute; give the control its own disabled and reason. */
  disabled?: boolean;
}
export declare function SettingRow(props: SettingRowProps): JSX.Element;

export interface SparklineProps {
  /** The figures, oldest first, at even steps (a snapshot every five minutes over the day). An empty list draws a dashed line: nothing measured yet. */
  values?: number[];
  /** line (default) for a level over time (the heap, the goroutines); bars for a count per step (queries in five minutes). */
  kind?: 'line' | 'bars';
  /** In px. Default 96. */
  width?: number;
  /** In px. Default 20, one line of a Table. */
  height?: number;
  /** The foot of the scale. Default the least value; give 0 for counts so a flat line is not drawn as a climb. */
  min?: number;
  /** The top of the scale. Default the greatest value. */
  max?: number;
  /** A dashed line at a figure that matters (the slow-query threshold, a heap the app warns over). */
  limit?: number;
  /** The line in warn or danger, when the figure it follows is past its limit; the figure beside it says so in words too. */
  tone?: 'warn' | 'danger';
  /** Tooltip: the range in words, 182 to 240 MB since 09:10. */
  title?: string;
  /** What it follows and its range in words, read in place of the line. */
  'aria-label'?: string;
}
export declare function Sparkline(props: SparklineProps): JSX.Element;

export interface LayoutMapProps {
  /** One value from 0 to 1 per cell, row by row: how much edge the cell holds, 1 the most. Go sends them (16 by 16 from the 32 by 32 greys the perceptual hash reads). */
  cells?: number[];
  /** Cells across and down. Default the square root of the count. */
  side?: number;
  /** The map's side in px. Default 96. */
  size?: number;
  /** The cells, by index, two pictures differ in most: outlined in warn, at most a handful. */
  marked?: number[];
  /** Under the map in mute: the file's name or what it is (The sketch). */
  caption?: string;
  /** What it shows, in words: The layout of sketch_04.png. */
  'aria-label'?: string;
}
export declare function LayoutMap(props: LayoutMapProps): JSX.Element;

export interface LightboxProps {
  /** The picture, from the app's own route. */
  src?: string;
  /** What the picture shows: the image's name for a screen reader, and the title when none is given. */
  alt?: string;
  /** The picture's own width in pixels: its size at 100%. */
  width?: number;
  /** The picture's own height in pixels. */
  height?: number;
  /** In the head, in label weight: the place's heading. Default alt. */
  title?: string;
  /** Under the picture in mute. */
  caption?: string;
  /** At its own size (100%) rather than fitted. Leave out to let it keep its own state; it opens fitted. */
  actual?: boolean;
  onActual?: (actual: boolean) => void;
  /** The first segment. Default Fit, as the viewer's. */
  fitLabel?: string;
  /** The second segment. Default 100%, as the viewer's. */
  actualLabel?: string;
  /** Names the segments, as the viewer's: Size of the picture. */
  sizeLabel?: string;
  /** Names the close button and is its tooltip. Default Close. */
  closeLabel?: string;
  /** Close, Escape, or a press on the ground around it. The parent takes it away and the focus goes back to what opened it. */
  onClose?: () => void;
  /** For a board without a picture: the stage's colour. */
  tone?: string;
}
export declare function Lightbox(props: LightboxProps): JSX.Element;
