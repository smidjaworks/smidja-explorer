import type { JSX } from "preact";
import { cx, has } from "./cx";
import { Icon, type IconName } from "./Icon";

/** Where a suggestion came from. */
export type Source =
  | "filename"
  | "metadata"
  | "sidecar"
  | "origin"
  | "tagger"
  | "description"
  | "examples"
  | "image"
  | "caption"
  | "hand"
  | "other";

/** The icon of each source: a page for a file name or a sidecar, a box for metadata, a download for an origin, a sparkle for a tagger, an eye for the image model; in a search by meaning a picture for the picture's own source and a book for the descriptions' (board 86). */
const ICONS = {
  filename: "file",
  sidecar: "file",
  metadata: "box",
  origin: "download",
  tagger: "sparkle",
  description: "eye",
  examples: "eye",
  image: "image",
  caption: "book",
  hand: "user",
  other: "search",
} as const satisfies Record<Source, IconName>;

export interface SourceChipProps {
  /** Where it came from; sets the icon. */
  source: Source;
  /** The source in words: File name, Metadata, Sidecar .txt, Download record, Tagger, Image model (SigLIP). Left out on a tile, where the icon and the score stand alone and the title says the words (board 86). */
  label?: string;
  /** What more it says, in mute: the model's name, description, your examples, the site. */
  detail?: string;
  /** Its own score, already formatted, such as 92%. */
  score?: string;
  /** Tooltip: the whole evidence in a line. */
  title?: string;
  /** Makes it a button, such as one that opens Why. */
  onClick?: () => void;
}

/** Where a suggestion came from, beside it: the source in words, the model or the format, its own score. Never reads as a tag. */
export function SourceChip({ source, label, detail, score, title, onClick }: SourceChipProps): JSX.Element {
  const classes = cx("ap-source", `ap-source--${source}`, onClick && "is-pressable");
  const parts = (
    <>
      <Icon name={ICONS[source]} size={12} />
      {has(label) ? <span class="ap-source__label">{label}</span> : null}
      {has(detail) ? <span class="ap-source__detail">{detail}</span> : null}
      {has(score) ? <span class="ap-source__score">{score}</span> : null}
    </>
  );
  if (!onClick) {
    return (
      <span class={classes} title={title}>
        {parts}
      </span>
    );
  }
  return (
    <button type="button" class={classes} title={title} onClick={onClick}>
      {parts}
    </button>
  );
}
