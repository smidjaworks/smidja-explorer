// The sixteen stroke icons: a 16px grid, a 1.5px stroke, in the colour of the text beside them.

import type { JSX } from "preact";

type Rect = { x: number; y: number; width: number; height: number; rx: number };
type Shape = ["path", { d: string }] | ["circle", { cx: number; cy: number; r: number }] | ["rect", Rect];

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
} satisfies Record<string, Shape[]>;

export type IconName = keyof typeof ICONS;

export interface IconProps {
  name: IconName;
  /** Default 16. */
  size?: number;
  /** Only when the icon stands alone and carries meaning. */
  label?: string;
}

function shape(s: Shape): JSX.Element {
  if (s[0] === "path") return <path {...s[1]} />;
  if (s[0] === "circle") return <circle {...s[1]} />;
  return <rect {...s[1]} />;
}

/** One of the sixteen stroke icons. */
export function Icon({ name, size = 16, label }: IconProps): JSX.Element {
  const parts: Shape[] = ICONS[name];
  return (
    <svg
      class="ap-icon"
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
