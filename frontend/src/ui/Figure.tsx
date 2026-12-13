import type { JSX } from "preact";

export interface FigureProps {
  /** The picture of the app. */
  src: string;
  /** Its size in pixels, so its place is kept before it loads. */
  width: number;
  height: number;
  /** What it shows: its caption, and its text for a screen reader. */
  caption: string;
}

/** A picture of the app in an article: the screen framed, its caption under it. */
export function Figure({ src, width, height, caption }: FigureProps): JSX.Element {
  return (
    <figure class="ap-figure">
      <div class="ap-figure__frame">
        <img src={src} alt={caption} width={width} height={height} loading="lazy" />
      </div>
      <figcaption class="ap-figure__caption">{caption}</figcaption>
    </figure>
  );
}
