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

// Every pattern here runs in time linear in its input: the notes come from
// someone else (a README of up to 128 KB), so none may backtrack on a long
// line. Lines are cut at MAX_LINE before any pattern sees them.

const ITEM = /^\s*(?:[-*+]|\d+[.)])\s+(.*)$/;
const RULE = /^\s*(?:[-*_]\s*){3,}$/;
/** Every line break, so `.` in a line matches every character of it. */
const BREAK = /\r\n|[\r\n\u2028\u2029]/;
/** The longest line read; the rest of a longer one is dropped. */
export const MAX_LINE = 2000;
/** How many parsed notes are kept, by their text. */
const KEPT = 8;
const parsed = new Map<string, readonly NoteBlock[]>();

/** A heading's text, or null when the line is not a heading: one to six #, a space, the text, optional closing #. */
function headingOf(line: string): string | null {
  let level = 0;
  while (level < line.length && line[level] === "#") level++;
  if (level < 1 || level > 6 || (line[level] !== " " && line[level] !== "\t")) return null;
  let text = line.slice(level).trim();
  let end = text.length;
  while (end > 0 && text[end - 1] === "#") end--;
  if (end === 0) return "";
  if (end < text.length && (text[end - 1] === " " || text[end - 1] === "\t")) text = text.slice(0, end).trimEnd();
  return text;
}

/** The notes as blocks, in order; empty for none. The same text is parsed once. */
export function parseNotes(markdown: string): readonly NoteBlock[] {
  const kept = parsed.get(markdown);
  if (kept) return kept;
  const blocks = parseBlocks(markdown);
  if (parsed.size >= KEPT) parsed.delete(parsed.keys().next().value ?? "");
  parsed.set(markdown, blocks);
  return blocks;
}

/** The notes as blocks, parsed. */
function parseBlocks(markdown: string): readonly NoteBlock[] {
  const blocks: NoteBlock[] = [];
  let para: string[] = [];
  const flush = (): void => {
    if (para.length > 0) blocks.push({ kind: "text", runs: parseInline(para.join(" ")) });
    para = [];
  };
  for (const whole of markdown.split(BREAK)) {
    const line = whole.length > MAX_LINE ? whole.slice(0, MAX_LINE) : whole;
    const heading = headingOf(line);
    const item = heading === null ? ITEM.exec(line) : null;
    if (line.trim() === "" || RULE.test(line)) flush();
    else if (heading !== null) {
      flush();
      blocks.push({ kind: "heading", runs: parseInline(heading) });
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
    .replace(/!\[([^[\]]*)\]\([^()]*\)/g, "$1")
    .replace(/\[([^[\]]*)\]\([^()]*\)/g, "$1")
    .replace(/<[^<>]+>/g, "")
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
