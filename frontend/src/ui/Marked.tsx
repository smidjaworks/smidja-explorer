import type { JSX } from "preact";

/** A range of a text to mark: from start up to but not including end, as offsets into the string (UTF-16 units). */
export interface MarkRange {
  start: number;
  end: number;
}

/** One piece of the text, marked or not. */
export interface MarkedPart {
  text: string;
  marked: boolean;
}

export interface MarkedProps {
  /** The line of text, shown as it is: never read as markup. */
  text: string;
  /** The ranges to mark. Overlapping or touching ones are joined, ones out of the text cut to it, empty ones dropped. */
  marks: readonly MarkRange[];
}

/** An offset made whole and kept within the text; NaN stays NaN, so the range is dropped. */
const clamp = (at: number, length: number): number => Math.max(0, Math.min(length, Math.floor(at)));

/** The ranges cut to the text, empty ones dropped, in order, overlapping or touching ones joined. */
export function markRanges(marks: readonly MarkRange[], length: number): MarkRange[] {
  const cut = marks
    .map((m) => ({ start: clamp(m.start, length), end: clamp(m.end, length) }))
    .filter((m) => m.end > m.start)
    .sort((a, b) => a.start - b.start);
  const joined: MarkRange[] = [];
  for (const m of cut) {
    const last = joined.at(-1);
    if (last && m.start <= last.end) last.end = Math.max(last.end, m.end);
    else joined.push(m);
  }
  return joined;
}

/** The text in pieces, each marked or not, in order; joined they give the text back. */
export function markParts(text: string, marks: readonly MarkRange[]): MarkedPart[] {
  const parts: MarkedPart[] = [];
  let at = 0;
  for (const m of markRanges(marks, text.length)) {
    if (m.start > at) parts.push({ text: text.slice(at, m.start), marked: false });
    parts.push({ text: text.slice(m.start, m.end), marked: true });
    at = m.end;
  }
  if (at < text.length) parts.push({ text: text.slice(at), marked: false });
  return parts;
}

/** A line of text with the words a search matched marked, for a tile's caption or a cell of the details view. */
export function Marked({ text, marks }: MarkedProps): JSX.Element {
  return (
    <span class="ap-marked">
      {markParts(text, marks).map((part, i) =>
        part.marked ? (
          <mark key={i} class="ap-mark">
            {part.text}
          </mark>
        ) : (
          part.text
        ),
      )}
    </span>
  );
}
