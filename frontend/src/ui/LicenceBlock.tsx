import type { ComponentChildren, JSX } from "preact";
import { Button } from "./Button";
import { cx, has } from "./cx";
import { Status } from "./Status";

export interface LicenceBlockProps {
  /** What the licence covers: a model, the runtime, a part of the GPU pack; the block is named by it. Left out inside a row that names it already. */
  name?: string;
  /** The licence's short name or SPDX ID, such as Apache-2.0. */
  licence?: string;
  /** One plain line on what it allows. */
  summary?: string;
  /** Where the files come from, in mono: repository and commit. */
  source?: string;
  /** A warning in warn, such as a non-commercial licence. */
  note?: string;
  /** Shown in ok once accepted, with the date. */
  accepted?: string;
  /** Label of the plain button that shows or hides the text. */
  readLabel?: string;
  onRead?: () => void;
  /** Label of the plain button that opens the model card. */
  cardLabel?: string;
  onCard?: () => void;
  /** Show the text under the block. */
  open?: boolean;
  /** No ground and no padding, inside a raised row such as a model's DownloadRow. */
  plain?: boolean;
  /** The licence text, shown as written in a scrolling well while open. */
  children?: ComponentChildren;
}

/** The plain buttons under the block: the text and the model card. */
function Links({ readLabel, onRead, cardLabel, onCard, open = false }: LicenceBlockProps): JSX.Element | null {
  if (!has(readLabel) && !has(cardLabel)) return null;
  return (
    <div class="ap-licence__links">
      {has(readLabel) ? (
        <Button size="xs" variant="plain" expanded={open} onClick={() => onRead?.()}>
          {readLabel}
        </Button>
      ) : null}
      {has(cardLabel) ? (
        <Button size="xs" variant="plain" onClick={() => onCard?.()}>
          {cardLabel}
        </Button>
      ) : null}
    </div>
  );
}

/** The terms of a download: the licence's name, a plain line, the source, a warning, and the text when open. */
export function LicenceBlock(props: LicenceBlockProps): JSX.Element {
  const { name, licence, summary, source, note, accepted, open = false, plain = false, children } = props;
  return (
    <section class={cx("ap-licence", plain && "ap-licence--plain")} aria-label={name}>
      <div class="ap-licence__line">
        {has(name) ? <span class="ap-licence__name">{name}</span> : null}
        {has(licence) ? <span class="ap-licence__id">{licence}</span> : null}
        {has(note) ? <Status tone="warn">{note}</Status> : null}
        {has(accepted) ? <Status tone="ok">{accepted}</Status> : null}
      </div>
      {has(summary) ? <p class="ap-licence__summary">{summary}</p> : null}
      {has(source) ? <span class="ap-licence__source">{source}</span> : null}
      <Links {...props} />
      {open && children !== undefined && children !== null ? (
        <pre class="ap-licence__text" tabIndex={0}>
          {children}
        </pre>
      ) : null}
    </section>
  );
}
