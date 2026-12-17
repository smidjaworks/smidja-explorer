// The stroke icons of the design system: a 16px grid, a 1.5px stroke, in the colour of the text beside them.
// The interface's own, the icons a pin in the sidebar can take, and the viewer's tools.
// dimensions is a picture's size, the button of search by size. alert is the warning mark beside words, file the page of a SourceChip, find-similar GridTile's action; mask, target and info are kinds of tag. One is filled: heart-filled, the heart of a pressed toggle (a picture in favourites).

import type { JSX } from "preact";
import { cx } from "./cx";

type Rect = { x: number; y: number; width: number; height: number; rx: number };
/** A path is filled only where the icon is the filled form of another. */
type Path = { d: string; fill?: "currentColor" };
type Circle = { cx: number; cy: number; r: number; fill?: "currentColor" };
type Shape = ["path", Path] | ["circle", Circle] | ["rect", Rect];

const HEART = "M8 13S2.5 9.8 2.5 6a2.75 2.75 0 0 1 5.5-.8A2.75 2.75 0 0 1 13.5 6c0 3.8-5.5 7-5.5 7z";

const ICONS = {
  search: [
    ["circle", { cx: 7, cy: 7, r: 4.5 }],
    ["path", { d: "M10.5 10.5 14 14" }],
  ],
  close: [["path", { d: "M4 4l8 8M12 4l-8 8" }]],
  folder: [["path", { d: "M2 4.5h4l1.5 1.5H14v6.5H2z" }]],
  check: [["path", { d: "M3.5 8.5 6.5 11.5 12.5 4.5" }]],
  "chevron-down": [["path", { d: "M4 6l4 4 4-4" }]],
  "chevron-right": [["path", { d: "M6 4l4 4-4 4" }]],
  "chevron-left": [["path", { d: "M10 4 6 8l4 4" }]],
  "arrow-left": [["path", { d: "M13 8H3M7 4 3 8l4 4" }]],
  "arrow-right": [["path", { d: "M3 8h10M9 4l4 4-4 4" }]],
  "arrow-up": [["path", { d: "M8 13V3M4 7l4-4 4 4" }]],
  plus: [["path", { d: "M8 3v10M3 8h10" }]],
  pause: [["path", { d: "M5.5 3.5v9M10.5 3.5v9" }]],
  play: [["path", { d: "M5.5 3.5v9L12 8z" }]],
  lock: [
    ["rect", { x: 3.5, y: 7.5, width: 9, height: 6, rx: 1.5 }],
    ["path", { d: "M5.5 7.5V5.5a2.5 2.5 0 0 1 5 0v2" }],
  ],
  tag: [
    ["path", { d: "M2.5 2.5h5l6 6-5 5-6-6z" }],
    ["circle", { cx: 5.5, cy: 5.5, r: 0.8 }],
  ],
  image: [
    ["rect", { x: 2, y: 3, width: 12, height: 10, rx: 1.5 }],
    ["path", { d: "M2 11l3.5-3.5L8.5 10.5l2-2L14 12" }],
  ],
  trash: [["path", { d: "M3 4.5h10M6.5 4.5V3h3v1.5M4.5 4.5l.5 8.5h6l.5-8.5" }]],
  pin: [["path", { d: "M6 2.5h4M7 2.5v4L4.5 9h7L9 6.5v-4M8 9v4.5" }]],
  star: [["path", { d: "M8 2l1.76 3.57 3.94.57-2.85 2.78.67 3.93L8 11l-3.52 1.85.67-3.93L2.3 6.14l3.94-.57z" }]],
  heart: [["path", { d: HEART }]],
  "heart-filled": [["path", { d: HEART, fill: "currentColor" }]],
  bookmark: [["path", { d: "M4.5 2.5h7v11L8 10.5l-3.5 3z" }]],
  images: [
    ["rect", { x: 2, y: 5.5, width: 9.5, height: 8, rx: 1.5 }],
    ["path", { d: "M4.5 3h8a1.5 1.5 0 0 1 1.5 1.5V11M2 11.5l3-3 3.5 3.5" }],
  ],
  palette: [
    [
      "path",
      {
        d: "M8 2.5a5.5 5.5 0 0 0 0 11c1 0 1.5-.6 1.5-1.4 0-1 .7-1.6 1.6-1.6h1a1.9 1.9 0 0 0 1.4-1.9A5.8 5.8 0 0 0 8 2.5z",
      },
    ],
    ["circle", { cx: 5.5, cy: 7.8, r: 0.5 }],
    ["circle", { cx: 7, cy: 5.4, r: 0.5 }],
    ["circle", { cx: 9.8, cy: 5.6, r: 0.5 }],
  ],
  brush: [
    [
      "path",
      {
        d: "M13.5 2.5 8.5 7.5M8.5 7.5c-1.5-.5-3 0-3.3 1.8-.3 1.7-1.2 3-2.7 4.2 2.5.3 5.3-.3 6.1-2.3.5-1.2.4-2.6-.1-3.7z",
      },
    ],
  ],
  pencil: [["path", { d: "M10.5 2.5l3 3L6 13H3v-3zM9 4l3 3" }]],
  user: [
    ["circle", { cx: 8, cy: 5.5, r: 2.5 }],
    ["path", { d: "M3 13.5c.6-2.6 2.6-4 5-4s4.4 1.4 5 4" }],
  ],
  users: [
    ["circle", { cx: 6, cy: 5.5, r: 2.2 }],
    [
      "path",
      { d: "M2 13c.5-2.3 2.1-3.6 4-3.6s3.5 1.3 4 3.6M10.5 3.4a2.2 2.2 0 0 1 0 4.2M11.5 9.6c1.3.4 2.2 1.6 2.5 3.4" },
    ],
  ],
  camera: [
    ["path", { d: "M2 5.5h3l1.2-2h3.6l1.2 2h3v7.5H2z" }],
    ["circle", { cx: 8, cy: 9, r: 2.3 }],
  ],
  film: [
    ["rect", { x: 2.5, y: 2.5, width: 11, height: 11, rx: 1.5 }],
    ["path", { d: "M5.5 2.5v11M10.5 2.5v11M2.5 6h3M2.5 10h3M10.5 6h3M10.5 10h3" }],
  ],
  book: [
    [
      "path",
      { d: "M8 4.5C6.8 3.5 5 3 2.5 3v9.5c2.5 0 4.3.5 5.5 1.5 1.2-1 3-1.5 5.5-1.5V3C11 3 9.2 3.5 8 4.5zM8 4.5V14" },
    ],
  ],
  flag: [["path", { d: "M3.5 14V2.5M3.5 3H12l-2 3 2 3H3.5" }]],
  box: [["path", { d: "M2.5 5 8 2.5 13.5 5v6.5L8 14l-5.5-2.5zM2.5 5 8 7.5 13.5 5M8 7.5V14" }]],
  home: [["path", { d: "M2.5 7.5 8 3l5.5 4.5M4 6.5V13h3v-3.5h2V13h3V6.5" }]],
  download: [["path", { d: "M8 2.5v8M4.5 7 8 10.5 11.5 7M3 13.5h10" }]],
  cloud: [["path", { d: "M4.5 12.5a3 3 0 0 1-.4-6 4 4 0 0 1 7.7-.9 3.4 3.4 0 0 1 .2 6.9z" }]],
  sparkle: [
    ["path", { d: "M8 2.5c.4 3 1.5 4.6 5.5 5.5-4 .9-5.1 2.5-5.5 5.5-.4-3-1.5-4.6-5.5-5.5 4-.9 5.1-2.5 5.5-5.5z" }],
  ],
  eye: [
    ["path", { d: "M1.5 8S4 3.5 8 3.5 14.5 8 14.5 8 12 12.5 8 12.5 1.5 8 1.5 8z" }],
    ["circle", { cx: 8, cy: 8, r: 2 }],
  ],
  layers: [["path", { d: "M8 2.5l5.5 3L8 8.5l-5.5-3zM2.5 8.5 8 11.5l5.5-3M2.5 11 8 14l5.5-3" }]],
  "rotate-left": [["path", { d: "M2.5 8A5.5 5.5 0 1 0 4.1 4.1M3.5 1.5v3h3" }]],
  "rotate-right": [["path", { d: "M13.5 8A5.5 5.5 0 1 1 11.9 4.1M12.5 1.5v3h-3" }]],
  "flip-horizontal": [["path", { d: "M8 2.5v11M5.5 4.5v8H2zM10.5 4.5v8H14z" }]],
  "flip-vertical": [["path", { d: "M2.5 8h11M4.5 5.5h8V2zM4.5 10.5h8V14z" }]],
  "zoom-in": [
    ["circle", { cx: 7, cy: 7, r: 4.5 }],
    ["path", { d: "M10.5 10.5 14 14M5 7h4M7 5v4" }],
  ],
  "zoom-out": [
    ["circle", { cx: 7, cy: 7, r: 4.5 }],
    ["path", { d: "M10.5 10.5 14 14M5 7h4" }],
  ],
  "full-screen": [["path", { d: "M2.5 6V2.5H6M10 2.5h3.5V6M13.5 10v3.5H10M6 13.5H2.5V10" }]],
  "exit-full-screen": [["path", { d: "M6 2.5V6H2.5M13.5 6H10V2.5M10 13.5V10h3.5M2.5 10H6v3.5" }]],
  // A video's player (board 256): its sound, off, and its subtitles.
  speaker: [["path", { d: "M2.5 6v4h2.5L8.5 13V3L5 6H2.5M11 5.8a3 3 0 0 1 0 4.4M12.8 4a5.5 5.5 0 0 1 0 8" }]],
  "speaker-off": [["path", { d: "M2.5 6v4h2.5L8.5 13V3L5 6H2.5M11 6.5l3 3M14 6.5l-3 3" }]],
  subtitles: [["path", { d: "M2 3.5h12v9H2zM4.5 7.5h3M9.5 7.5h2M4.5 10h2M8.5 10h3" }]],
  // A mark that something waits for an answer, in warn beside its words.
  alert: [
    ["path", { d: "M8 2.5 14 13H2z" }],
    ["path", { d: "M8 6.5v3M8 11.5v.01" }],
  ],
  // A page: a file's name, a sidecar file (SourceChip).
  file: [["path", { d: "M4 2.5h5l3 3v8H4zM9 2.5v3h3M6 9h4M6 11h3" }]],
  // Find similar: a picture with a magnifier (GridTile's action).
  "find-similar": [
    ["rect", { x: 1.5, y: 2.5, width: 9, height: 7.5, rx: 1.5 }],
    ["path", { d: "M1.5 8.5 4.5 5.5 7 8" }],
    ["circle", { cx: 11, cy: 11, r: 2.5 }],
    ["path", { d: "M12.8 12.8 14.5 14.5" }],
  ],
  // A tag's kind where kinds are mixed: a character's mask, a subject's target, meta's info mark (the other kinds
  // take book, user, pencil and tag; a medium its group's icon).
  mask: [
    ["path", { d: "M2.5 3.5c3.6 1.2 7.4 1.2 11 0V8c0 3.2-2.4 5.5-5.5 5.5S2.5 11.2 2.5 8z" }],
    ["path", { d: "M5 7.5h1.8M9.2 7.5H11M6.3 10.4c1 .7 2.4.7 3.4 0" }],
  ],
  target: [
    ["circle", { cx: 8, cy: 8, r: 5.5 }],
    ["circle", { cx: 8, cy: 8, r: 2.5 }],
    ["path", { d: "M8 8v.01" }],
  ],
  help: [
    ["circle", { cx: 8, cy: 8, r: 5.5 }],
    ["path", { d: "M6.4 6.4a1.7 1.7 0 1 1 2.4 1.5c-.5.3-.8.6-.8 1.2v.3M8 11.3v.01" }],
  ],
  info: [
    ["circle", { cx: 8, cy: 8, r: 5.5 }],
    ["path", { d: "M8 7.5V11M8 5.2v.01" }],
  ],
  // The window's own caption buttons (board 101): a line and a box, as Windows draws them.
  minimise: [["path", { d: "M3 8h10" }]],
  maximise: [["path", { d: "M3.5 3.5h9v9h-9z" }]],
  // A maximised window's Restore (board 180): two boxes, as Windows draws them.
  restore: [
    ["path", { d: "M3.5 5.5h7v7h-7z" }],
    ["path", { d: "M5.5 5.5v-2h7v7h-2" }],
  ],
  // A row's or a group's More (board 151, section 13): three lines.
  menu: [["path", { d: "M2.5 4.5h11M2.5 8h11M2.5 11.5h11" }]],
  // A picture's size (board 114): a portrait frame and a landscape frame, overlapping.
  dimensions: [
    ["rect", { x: 2.5, y: 2.5, width: 6, height: 11, rx: 1 }],
    ["rect", { x: 5.5, y: 7.5, width: 8, height: 6, rx: 1 }],
  ],
  external: [["path", { d: "M9.5 2.5h4v4M13.5 2.5 7.5 8.5M11.5 9.5v4h-9v-9h4" }]],
  // Extensions (boards 189 to 200): a puzzle piece for an extension, a shield and a key for who made it, a turn
  // of arrows for refresh, three dots for a frame's menu, a prompt for a command it starts.
  extension: [
    [
      "path",
      {
        d: "M3 5.5h2.2a1.3 1.3 0 1 1 2.6 0H10v2.2a1.3 1.3 0 1 1 0 2.6V13H7.8a1.3 1.3 0 1 0-2.6 0H3V10.3a1.3 1.3 0 1 0 0-2.6z",
      },
    ],
  ],
  shield: [
    ["path", { d: "M8 2 13 4v3.5c0 3-2.2 5.3-5 6.5-2.8-1.2-5-3.5-5-6.5V4z" }],
    ["path", { d: "m5.8 8 1.6 1.6L10.4 6.6" }],
  ],
  key: [
    ["circle", { cx: 5.5, cy: 10.5, r: 2.5 }],
    ["path", { d: "M7.3 8.7 13 3M11 5l1.5 1.5M9.5 6.5 11 8" }],
  ],
  refresh: [["path", { d: "M13 8a5 5 0 1 1-1.5-3.6M13 2.5v3h-3" }]],
  more: [
    ["circle", { cx: 3.5, cy: 8, r: 0.6, fill: "currentColor" }],
    ["circle", { cx: 8, cy: 8, r: 0.6, fill: "currentColor" }],
    ["circle", { cx: 12.5, cy: 8, r: 0.6, fill: "currentColor" }],
  ],
  terminal: [
    ["rect", { x: 2, y: 3, width: 12, height: 10, rx: 1.5 }],
    ["path", { d: "m4.5 6.5 2 1.5-2 1.5M8 10h3" }],
  ],
} satisfies Record<string, Shape[]>;

export type IconName = keyof typeof ICONS;

/** Whether a name from outside, such as an extension's, is one of the icons. */
export function isIconName(name: string): name is IconName {
  return Object.hasOwn(ICONS, name);
}

export interface IconProps {
  name: IconName;
  /** Default 16. */
  size?: number;
  /** Only when the icon stands alone and carries meaning. */
  label?: string;
  /** A class beside ap-icon, such as the sort's arrow in a table's header. */
  class?: string;
}

/** One part of an icon's drawing as its SVG element. */
function shape(s: Shape): JSX.Element {
  if (s[0] === "path") return <path {...s[1]} />;
  if (s[0] === "circle") return <circle {...s[1]} />;
  return <rect {...s[1]} />;
}

/** One of the stroke icons. */
export function Icon({ name, size = 16, label, class: extra }: IconProps): JSX.Element {
  const parts: Shape[] = ICONS[name];
  return (
    <svg
      class={cx("ap-icon", extra)}
      width={size}
      height={size}
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      stroke-width="1.5"
      stroke-linecap="round"
      stroke-linejoin="round"
      role={label ? "img" : undefined}
      aria-label={label}
      aria-hidden={label ? undefined : true}
    >
      {parts.map(shape)}
    </svg>
  );
}
