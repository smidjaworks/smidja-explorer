// Markdown someone else wrote (the app's release notes, an extension's
// README and release notes) in the app's small subset (releasenotes.ts):
// headings, list items and paragraphs, bold and italic. A link is its
// words and an image its alternative text, HTML is dropped: nothing in it
// opens or loads anything. Drawn as elements in Prose, never as HTML.

import type { JSX } from "preact";
import { parseNotes, type NoteBlock, type NoteRun } from "../releasenotes";
import { Prose } from "../ui";

export interface MarkdownTextProps {
  /** The Markdown, as its writer wrote it. */
  markdown: string;
  /** body by default; reading for a long text such as a README. */
  variant?: "body" | "reading";
}

/** A group of blocks drawn as one element: a paragraph or heading alone, or a run of list items. */
type Group = { kind: "block"; block: NoteBlock } | { kind: "list"; items: NoteBlock[] };

/** The blocks with each run of list items gathered into one list. */
function grouped(blocks: readonly NoteBlock[]): Group[] {
  const out: Group[] = [];
  for (const b of blocks) {
    const last = out.at(-1);
    if (b.kind !== "item") out.push({ kind: "block", block: b });
    else if (last?.kind === "list") last.items.push(b);
    else out.push({ kind: "list", items: [b] });
  }
  return out;
}

/** The text in Prose: headings in bold, lists as lists, paragraphs; nothing when it has no words. */
export function MarkdownText({ markdown, variant = "body" }: MarkdownTextProps): JSX.Element | null {
  const groups = grouped(parseNotes(markdown));
  if (groups.length === 0) return null;
  return (
    <Prose variant={variant}>
      {groups.map((g, i) =>
        g.kind === "list" ? (
          <ul key={i}>
            {g.items.map((b, j) => (
              <li key={j}>
                <Runs runs={b.runs} />
              </li>
            ))}
          </ul>
        ) : (
          <p key={i}>
            {g.block.kind === "heading" ? (
              <strong>
                <Runs runs={g.block.runs} />
              </strong>
            ) : (
              <Runs runs={g.block.runs} />
            )}
          </p>
        ),
      )}
    </Prose>
  );
}

export interface RunsProps {
  runs: readonly NoteRun[];
}

/** Runs of text, each bold, italic or plain. */
function Runs({ runs }: RunsProps): JSX.Element {
  return (
    <>
      {runs.map((r, i) =>
        r.strong ? <strong key={i}>{r.text}</strong> : r.em ? <em key={i}>{r.text}</em> : <span key={i}>{r.text}</span>,
      )}
    </>
  );
}
