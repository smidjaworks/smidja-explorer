// What a place hands the blocks of an extension's view (step 4.6 fills it
// from the service): where they are drawn, the one way a press goes back to
// the tool, the presses still waiting, and the app's own doings the blocks
// call on (copy, open a link or a file, the library's tags and choosers),
// and the bridge of its canvases (stage 6). Blocks never call Go themselves.

import type { ComponentChildren, JSX } from "preact";
import type { HeadingLevel } from "../Heading";

/** The kinds of place a view is drawn in. */
export type Place = "viewer" | "tab" | "dialog" | "settings";

/** What a press sends besides its action: components §3, "What an action sends". */
export type Values = Readonly<Record<string, unknown>>;

/** A place on an image block, in the image's own pixels. */
export interface PicturePoint {
  x: number;
  y: number;
}

/** A press of a control: the action sent, its values, and the key that marks the control busy while it waits; point, where a clickable image was pressed outside its hotspots. */
export interface Press {
  action: string;
  values: Values;
  key: string;
  point?: PicturePoint;
}

/** A file of the library as a block draws it: its name and, once made, its thumbnail; its folder (from its library folder's name down) when the app's chooser chose it. */
export interface FileInfo {
  name: string;
  src?: string;
  folder?: string;
}

/** The folder or file field a chooser is opened for: its form's id, its name in the form and its label, and whether it may be cleared: not required, and holding a value (board 205). */
export interface ChooserAt {
  form: string;
  field: string;
  label: string;
  clearable: boolean;
}

/** What the tag field of a form is handed: the app's own tag field draws it, with the chosen names as chips. A disabled field never reaches it (a disabled Field draws the chips). */
export interface TagInputProps {
  label: string;
  hint?: string;
  error?: string;
  /** A new name may be given; else only names the library has. */
  create: boolean;
  /** The names chosen, which the list leaves out. */
  names: readonly string[];
  /** A name chosen: inLibrary when the library has it, false for a new one (with create). */
  onAdd: (name: string, inLibrary: boolean) => void;
  /** The chosen names as Chips, to draw inside the field. */
  chips: ComponentChildren;
}

/** How a component's ask ended: a value, or one of the bridge's codes (denied, not_found, limit, invalid, failed, cancelled). */
export type CanvasAnswer = { value: unknown } | { error: string };

/**
 * What a place hands the canvases of its view (board 199): the bridge's way
 * to Go and to the app. The place checks nothing here that Go does not check
 * again; a canvas block draws only with it.
 */
export interface CanvasHost {
  /** The extension's name, for the frame's corner. */
  from: string;
  /** The theme shown, told to the component on load and when it changes. */
  theme: "light" | "dark";
  /** The place's file (the viewer's part), told when it changes; 0 for none. */
  item: number;
  /** The data of the place's last action reply that gave some, counted so the same data twice is told twice. */
  handed?: { count: number; data: unknown } | undefined;
  /** One of the bridge's operations, checked against the extension's permissions in Go. */
  call: (op: string, args: Readonly<Record<string, unknown>>) => Promise<CanvasAnswer>;
  /** The extension's own tool (canvas.call), for the component of that ID ("" for an inline one). */
  tool: (component: string, name: string, payload: unknown) => Promise<CanvasAnswer>;
  /** An action of the place, as a button's press: the reply applies, and its data is the value. */
  action: (id: string, values: Values) => Promise<CanvasAnswer>;
  /** Opens a file in the viewer, if the app shows it and the extension may see it. */
  open: (ref: number) => void;
  /** The app's toast with the component's words, the extension named. */
  toast: (text: string) => void;
  /** The component asked for more height than the place gives. */
  overgrown: (height: number) => void;
}

/** What a place hands its blocks. */
export interface BlockHost {
  place: Place;
  /** A press: the place sends the action and marks the key busy until the reply. */
  press: (press: Press) => void;
  /** The keys of the presses waiting (pressKey). */
  busy: ReadonlySet<string>;
  /** Puts text on the clipboard (the app's, not the tool's). */
  copy: (text: string) => void;
  /** Opens an http or https address in the default browser. */
  openLink: (url: string) => void;
  /** A file the view names, or undefined when the app shows it not. */
  file: (ref: number) => FileInfo | undefined;
  /** Opens a file in the viewer, as everywhere. */
  openFile: (ref: number) => void;
  /** The names the library has, of those the view gives. */
  knownTags: ReadonlySet<string>;
  /** What a library tag's chip does everywhere: opens the files with it. */
  openTag: (name: string) => void;
  /** What a swatch does in the viewer: search by this colour. */
  searchColour: (hex: string) => void;
  /** The app's folder chooser for a field, held to the extension's folders and opened on the folder the field holds; "" when it was cleared, null when nothing was chosen. */
  chooseFolder?: (at: ChooserAt, current: string) => Promise<string | null>;
  /** The app's file chooser of the library for a field (never the system's dialog), opened on the file the field holds; undefined when it was cleared, null when nothing was chosen. */
  chooseFile?: (at: ChooserAt, current: number | undefined) => Promise<number | undefined | null>;
  /** The app's tag field, for a form's tag field. */
  tagInput?: (props: TagInputProps) => JSX.Element;
  /** The bridge of the view's canvases; without it a canvas block is not drawn. */
  canvas?: CanvasHost | undefined;
}

/** The key of a press: its action, and the row or the thing it was pressed on. */
export function pressKey(action: string, on?: string | number): string {
  return on === undefined ? action : `${action}@${on}`;
}

/** The levels of a view's headings by place (components §12): a part of the viewer never shouts. */
const LEVELS: Readonly<Record<Place, readonly [HeadingLevel, HeadingLevel]>> = {
  viewer: [3, 4],
  tab: [2, 3],
  dialog: [3, 4],
  settings: [2, 3],
};

/** The Heading level a heading block of level 1 or 2 is drawn at in a place. */
export function headingLevel(place: Place, level: 1 | 2 = 1): HeadingLevel {
  return LEVELS[place][level - 1] ?? 3;
}

/** The level of a section's fold by place (components §8): 2 in a tab or the settings, 3 in a panel (the viewer, a dialog). */
export function sectionLevel(place: Place): 2 | 3 {
  return place === "tab" || place === "settings" ? 2 : 3;
}
