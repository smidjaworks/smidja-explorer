// A release's notes (board 120, D6): its Markdown read in a small subset,
// headings, list items, paragraphs, bold and italic. A link is shown as its
// text and an image as its alternative text: nothing in the notes opens or
// loads anything; the release page opens in the browser from its own button.

/** A run of text, bold or italic or plain. */
export interface NoteRun {
  text: string;
  strong: boolean;
  em: boolean;
}

/** One block of the notes: a heading, a list item or a paragraph. */
export interface NoteBlock {
  kind: "heading" | "item" | "text";
  runs: readonly NoteRun[];
}

const HEADING = /^#{1,6}\s+(.*?)\s*#*\s*$/;
const ITEM = /^\s*(?:[-*+]|\d+[.)])\s+(.*)$/;
const RULE = /^\s*(?:[-*_]\s*){3,}$/;

/** The notes as blocks, in order; empty for none. */
export function parseNotes(markdown: string): NoteBlock[] {
  const blocks: NoteBlock[] = [];
  let para: string[] = [];
  const flush = (): void => {
    if (para.length > 0) blocks.push({ kind: "text", runs: parseInline(para.join(" ")) });
    para = [];
  };
  for (const line of markdown.replace(/\r\n?/g, "\n").split("\n")) {
    const heading = HEADING.exec(line);
    const item = ITEM.exec(line);
    if (line.trim() === "" || RULE.test(line)) flush();
    else if (heading) {
      flush();
      blocks.push({ kind: "heading", runs: parseInline(heading[1] ?? "") });
    } else if (item) {
      flush();
      blocks.push({ kind: "item", runs: parseInline(item[1] ?? "") });
    } else para.push(line.trim());
  }
  flush();
  return blocks.filter((b) => b.runs.some((r) => r.text.trim() !== ""));
}

/** A line's text without its links, images, code marks and HTML: what is left is read for bold and italic. */
const plainOf = (text: string): string =>
  text
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/<[^>]+>/g, "")
    .replace(/`([^`]*)`/g, "$1");

const EMPHASIS = /(\*\*[^*]+\*\*|__[^_]+__|\*[^*\s][^*]*\*|_[^_\s][^_]*_)/;

/** A line in runs of plain, bold and italic text. */
export function parseInline(text: string): NoteRun[] {
  const runs: NoteRun[] = [];
  for (const part of plainOf(text).split(EMPHASIS)) {
    if (part === "") continue;
    const strong = /^(\*\*|__).+\1$/.test(part);
    const em = !strong && /^([*_]).+\1$/.test(part);
    const inner = strong ? part.slice(2, -2) : em ? part.slice(1, -1) : part;
    runs.push({ text: inner.replace(/\\([\\`*_{}[\]()#+\-.!])/g, "$1"), strong, em });
  }
  return runs;
}
