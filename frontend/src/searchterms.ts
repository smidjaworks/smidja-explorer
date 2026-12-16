// The terms of the search field that stand as chips (ADR 0045, board 37):
// a tag (tag:, artist:, character:, series:, with or without a minus), a
// person (person:, and cosplayer: and model: written as person:; board
// 159), a
// medium (medium:art or medium:sketch, with or without a minus; board 58),
// a site, a batch and a sentence (like:"…", board 73). Pure. Go parses the
// whole text; the UI only cuts a finished term off the typed text, shows it
// as a chip and writes it back in the syntax. A tag term becomes a chip
// only when the vocabulary has the tag: a name no tag has stays in the
// text, where Go names it back and the field shows the error. A size term
// (width:, height:, long:, ratio:, orientation:; board 114) becomes a chip
// only when Go can read its value.

import type { Tag } from "./api";
import { shownTagName } from "./shipped";
import { isSizeKey, readSize, sizeChoices, SIZE_KEYS, type SizeKey } from "./sizes";

/** The keys that make a chip; a colour (color:, colour: the same, ADR 0057) is kept as "color". */
export type TermKey =
  "tag" | "artist" | "character" | "series" | "person" | "medium" | "site" | "batch" | "like" | "color" | SizeKey;
/** The keys of a tag; the others name its kind. person: also finds the pictures where the face was recognised (board 159). */
export type TagKey = Extract<TermKey, "tag" | "artist" | "character" | "series" | "person">;

const tagKeys: readonly TagKey[] = ["tag", "artist", "character", "series", "person"];
const termKeys: readonly TermKey[] = [...tagKeys, "medium", "site", "batch", "like", "color", ...SIZE_KEYS];

/** The keys as typed that the chips keep under another: colour: is color:; cosplayer: and model:, the person kind's other keys, are person: (Go's search.TagKind). */
const sameKeys: Readonly<Record<string, TermKey>> = { colour: "color", cosplayer: "person", model: "person" };

/** A key as typed, as the chips keep it. */
const keyOf = (typed: string): string => sameKeys[typed] ?? typed;

/** A hex code as typed, "#rrggbb", "rrggbb", "#rgb" or "rgb" in any case, written "#rrggbb" in lower case (Go's palette.HexCode); undefined for anything else. */
export function hexCode(text: string): string | undefined {
  const h = text.trim().replace(/^#/, "").toLowerCase();
  const six = h.length === 3 ? [...h].map((c) => c + c).join("") : h;
  return /^[0-9a-f]{6}$/.test(six) ? `#${six}` : undefined;
}

/** The colours of a color: value, split at commas; undefined when one of them is no hex code. */
export function hexCodes(value: string): string[] | undefined {
  const codes = value.split(",").map(hexCode);
  return codes.every((c): c is string => c !== undefined) ? codes : undefined;
}

/** A colour's chip: color:#rrggbb, with a minus for images without it. */
export const colourTerm = (hex: string, negated = false): SearchTerm => ({ key: "color", value: hex, negated });

/** The colours the chips search by, not those the files must not have. */
export const coloursOf = (terms: readonly SearchTerm[]): string[] =>
  terms.filter((t) => t.key === "color" && !t.negated).map((t) => t.value);

/** The text holds a colour term, finished or being typed. */
export const typesColour = (text: string): boolean =>
  text.split(/\s+/).some((piece) => readTerm(piece)?.key === "color");

/** The groups of the medium filter, as medium: names them (board 58; Go's search.MediumGroups), and Video, the files of that kind (board 253; search.MediumVideo). */
export type MediumKey = "photo" | "art" | "ai" | "screenshot" | "video";
export const MEDIUM_KEYS: readonly MediumKey[] = ["photo", "art", "ai", "screenshot", "video"];

/** A value of medium: that names a group, read without regard to case; undefined for one that names a tag. */
export const mediumGroupOf = (value: string): MediumKey | undefined =>
  MEDIUM_KEYS.find((k) => k === value.trim().toLowerCase());

/** The medium tags of the vocabulary a name names, by name or alias. */
export const mediaNamed = (name: string, vocabulary: readonly Tag[]): Tag[] =>
  tagsNamed("tag", name, vocabulary).filter((t) => t.type === "medium");

/** Whether medium: has something to take with this value: a group, or a medium tag. */
export const mediumKnown = (value: string, vocabulary: readonly Tag[]): boolean =>
  mediumGroupOf(value) !== undefined || mediaNamed(value, vocabulary).length > 0;

/** One chip of the field: a key, its value as typed or picked, and a minus (only before a tag). */
export interface SearchTerm {
  readonly key: TermKey;
  readonly value: string;
  readonly negated: boolean;
}

export const isTagKey = (key: string): key is TagKey => tagKeys.some((k) => k === key);
const isTermKey = (key: string): key is TermKey => termKeys.some((k) => k === key);

/** A name as tags are looked up: NFKC, lower case, `_` as a space, one space between words (Go's alias key). */
export const tagKeyOf = (name: string): string =>
  name.normalize("NFKC").toLowerCase().replace(/_/g, " ").trim().replace(/\s+/g, " ");

/** A name typed in a term, as the field shows it back: `_` as a space. */
export const shownName = (name: string): string => name.replace(/_/g, " ");

/** A term in the syntax Go reads: quoted when it holds a space, a sentence always; quotes inside it are dropped. */
export function termText(term: SearchTerm): string {
  const bare = term.value.replace(/"/g, "");
  const value = /\s/.test(bare) || bare === "" || term.key === "like" ? `"${bare}"` : bare;
  return `${term.negated ? "-" : ""}${term.key}:${value}`;
}

/** The text sent to Go: the chips in the syntax, then what is typed, without a sentence still being typed. */
export function queryText(terms: readonly SearchTerm[], typed: string): string {
  return [...terms.map(termText), withoutSentence(typed)].filter((part) => part !== "").join(" ");
}

/**
 * The typed text without its like: terms. A sentence is searched once it
 * is a chip (board 73): a sentence embedded at every key would keep the
 * model busy with half-written ones.
 */
export function withoutSentence(typed: string): string {
  return pieces(typed)
    .filter((piece) => readTerm(piece)?.key !== "like")
    .join(" ");
}

/** The text's pieces: split at spaces outside quotes; an open quote runs to the end. */
function pieces(text: string): string[] {
  const out: string[] = [];
  let piece = "";
  let quoted = false;
  for (const ch of text) {
    if (ch === '"') quoted = !quoted;
    if (!quoted && /\s/.test(ch)) {
      if (piece !== "") out.push(piece);
      piece = "";
    } else piece += ch;
  }
  if (piece !== "") out.push(piece);
  return out;
}

/** Where the last piece of the text starts: after the last space outside quotes. */
export function lastTokenStart(text: string): number {
  let start = 0;
  let quoted = false;
  for (let i = 0; i < text.length; i++) {
    const ch = text.charAt(i);
    if (ch === '"') quoted = !quoted;
    else if (!quoted && /\s/.test(ch)) start = i + 1;
  }
  return start;
}

/** A term as it is being typed: its key, minus and the value so far; closed once a quoted value has its end quote. */
export interface PartialTerm {
  key: TermKey;
  negated: boolean;
  value: string;
  quoted: boolean;
  closed: boolean;
}

const TERM = /^(-?)([a-z]+):("?)([^"]*)("?)$/i;

/** A minus may stand before a tag, a medium, a colour or a size, not before a site or a batch. */
const takesMinus = (key: TermKey): boolean => isTagKey(key) || key === "medium" || key === "color" || isSizeKey(key);

/** A piece of text read as a term of a chip key; undefined for any other. A minus counts only before a tag, a medium, a colour or a size. */
export function readTerm(token: string): PartialTerm | undefined {
  const m = TERM.exec(token);
  if (!m) return undefined;
  const [, minus = "", rawKey = "", open = "", value = "", close = ""] = m;
  const key = keyOf(rawKey.toLowerCase());
  if (!isTermKey(key) || (minus !== "" && !takesMinus(key))) return undefined;
  if (open === "" && close !== "") return undefined;
  return { key, negated: minus !== "", value, quoted: open !== "", closed: open === "" || close !== "" };
}

/** The tags of the vocabulary a term names: by name or alias, of its kind unless it is tag:. */
export function tagsNamed(key: TagKey, name: string, vocabulary: readonly Tag[]): Tag[] {
  const want = tagKeyOf(name);
  if (want === "") return [];
  const kindFits = (t: Tag): boolean => key === "tag" || t.type === key;
  const names = (t: Tag): boolean => tagKeyOf(t.name) === want || (t.aliases ?? []).some((a) => tagKeyOf(a) === want);
  return vocabulary.filter((t) => kindFits(t) && names(t));
}

/** What the field holds after a finished term was cut off it: the chip, and the text left; several colours typed at once (color:#a,#b) give a chip each, the others in `more`. */
export interface Completed {
  term: SearchTerm;
  text: string;
  more?: readonly SearchTerm[];
}

/** A finished color: term as its chips: one per colour, each a hex code; undefined when a value is none, which stays text for Go to name. */
function colourChips(read: PartialTerm, text: string): Completed | undefined {
  const codes = hexCodes(read.value);
  const [first, ...rest] = (codes ?? []).map((hex) => colourTerm(hex, read.negated));
  if (!first) return undefined;
  return rest.length > 0 ? { term: first, text, more: rest } : { term: first, text };
}

/**
 * The last piece of the text as a chip, once it is finished: a space typed
 * after it (`space`), or Enter. A tag no tag has stays text; so does a term
 * without a value or with a quote still open.
 */
export function complete(text: string, vocabulary: readonly Tag[], space: boolean): Completed | undefined {
  const body = space ? text.replace(/\s$/, "") : text;
  if (space && body === text) return undefined;
  const start = lastTokenStart(body);
  const read = readTerm(body.slice(start));
  if (!read || !read.closed || read.value.trim() === "") return undefined;
  if (read.key === "color") return colourChips(read, body.slice(0, start));
  if (isTagKey(read.key) && tagsNamed(read.key, read.value, vocabulary).length === 0) return undefined;
  if (read.key === "medium" && !mediumKnown(read.value, vocabulary)) return undefined;
  if (isSizeKey(read.key) && readSize(read.key, read.value) === undefined) return undefined;
  const term: SearchTerm = { key: read.key, value: read.value.trim(), negated: read.negated };
  return { term, text: body.slice(0, start) };
}

/** The terms with this one added; a site or a batch replaces the site or batch there, a sentence the sentence (the last counts). */
export function addTerm(terms: readonly SearchTerm[], term: SearchTerm): SearchTerm[] {
  const source = term.key === "site" || term.key === "batch";
  const replaced = (t: SearchTerm): boolean =>
    (source && (t.key === "site" || t.key === "batch")) || (term.key === "like" && t.key === "like");
  const kept = terms.filter((t) => !replaced(t) && !sameTerm(t, term));
  return [...kept, term];
}

/** The typed text as a sentence: its quotes dropped, one space between words; "" when nothing is typed. */
export const asSentence = (typed: string): string => typed.replace(/"/g, "").trim().replace(/\s+/g, " ");

/** The chip of a sentence typed as plain text. */
export const sentenceTerm = (typed: string): SearchTerm => ({ key: "like", value: asSentence(typed), negated: false });

/** Plain text is typed that the list may offer as a sentence: something, and its last piece is not a key's term. */
export const offersSentence = (typed: string): boolean =>
  asSentence(typed) !== "" && readTerm(typed.slice(lastTokenStart(typed))) === undefined;

const sameTerm = (a: SearchTerm, b: SearchTerm): boolean =>
  a.key === b.key && a.negated === b.negated && tagKeyOf(a.value) === tagKeyOf(b.value);

/** The terms without this one. */
export const removeTerm = (terms: readonly SearchTerm[], term: SearchTerm): SearchTerm[] =>
  terms.filter((t) => !sameTerm(t, term));

/** A site or a batch is among the terms: the search looks across the library. */
export const namesSource = (terms: readonly SearchTerm[]): boolean =>
  terms.some((t) => t.key === "site" || t.key === "batch");

/** How a chip looks: crossed out for a tag, a medium, a colour or a size the files must not have. */
export const chipVariant = (term: SearchTerm): "filter" | "excluded" => (term.negated ? "excluded" : "filter");

/** The name a tag chip shows: the tag's own, when the vocabulary has it; else the name typed, `_` as a space. */
export function tagChipName(term: SearchTerm, vocabulary: readonly Tag[]): string {
  if (!isTagKey(term.key)) return term.value;
  const tag = tagsNamed(term.key, term.value, vocabulary)[0];
  return tag ? shownTagName(tag) : shownName(term.value);
}

/** The key a picked tag is written with: its kind's for an artist, a character, a series or a person (board 159: picking a person asks for the person), tag: for any other. */
export const keyForTag = (tag: Tag): TagKey => (isTagKey(tag.type) ? tag.type : "tag");

/** One line of the list under the field: a tag, and the alias that found it when its name did not. */
export interface Suggestion {
  tag: Tag;
  /** What the line says: the key and the tag's name, as it would be typed. */
  label: string;
  alias: string | undefined;
}

/** How many tags the list offers. */
export const SUGGESTED = 8;

/** A part of a name, compared as tag keys are. */
const holds = (name: string, part: string): boolean => tagKeyOf(name).includes(part);

/**
 * The tags the last piece of the text may be meant as, while it is a tag
 * term being typed (`tag:arm`): by name or alias, most used first, of the
 * key's kind unless it is tag:. Nothing for any other text.
 */
export function suggest(text: string, vocabulary: readonly Tag[], limit = SUGGESTED): Suggestion[] {
  const read = readTerm(text.slice(lastTokenStart(text)));
  if (!read || !isTagKey(read.key) || (read.quoted && read.closed)) return [];
  const part = tagKeyOf(read.value);
  if (part === "") return [];
  const key = read.key;
  const fits = vocabulary.filter((t) => key === "tag" || t.type === key);
  const found = fits.filter((t) => holds(t.name, part) || (t.aliases ?? []).some((a) => holds(a, part)));
  return found.slice(0, limit).map((tag) => ({
    tag,
    label: `${read.negated ? "-" : ""}${key === "tag" ? keyForTag(tag) : key}:${tag.name}`,
    alias: holds(tag.name, part) ? undefined : (tag.aliases ?? []).find((a) => holds(a, part)),
  }));
}

/** The text and chips after a suggestion is picked: the piece being typed goes, the tag comes as a chip. */
export function pick(text: string, suggestion: Suggestion): Completed {
  const start = lastTokenStart(text);
  const read = readTerm(text.slice(start));
  const key = read && read.key !== "tag" && isTagKey(read.key) ? read.key : keyForTag(suggestion.tag);
  return { term: { key, value: suggestion.tag.name, negated: read?.negated ?? false }, text: text.slice(0, start) };
}

/** The last piece of the text, for the line that searches it as text. */
export const lastToken = (text: string): string => text.slice(lastTokenStart(text));

/** How many recent colours the list under the field offers. */
export const COLOURS_SUGGESTED = 8;

/**
 * The recent colours the last piece of the text may be meant as, while a
 * color: term is typed (board 78): those whose code starts with what is
 * typed after the last comma, # or not. undefined for any other text, so
 * the list shows no colour lines.
 */
export function suggestColours(text: string, recent: readonly string[]): string[] | undefined {
  const read = readTerm(lastToken(text));
  if (read?.key !== "color") return undefined;
  const part = (read.value.split(",").at(-1) ?? "").trim().replace(/^#/, "").toLowerCase();
  return recent.filter((hex) => hex.slice(1).startsWith(part)).slice(0, COLOURS_SUGGESTED);
}

/** The text and chip after a recent colour is picked from the list: the piece being typed goes, the colour comes as a chip with its minus. */
export function pickColour(text: string, hex: string): Completed {
  const start = lastTokenStart(text);
  const read = readTerm(text.slice(start));
  return { term: colourTerm(hex, read?.negated ?? false), text: text.slice(0, start) };
}

/** A size key being typed and what is typed after it (board 114): the list offers its values; undefined for any other text. */
export interface SizeTyping {
  key: SizeKey;
  negated: boolean;
  choices: readonly string[];
}

/** The size key the last piece of the text is a term of, with the values the list offers for what is typed after it; undefined for any other text. */
export function typingSize(text: string): SizeTyping | undefined {
  const read = readTerm(lastToken(text));
  if (!read || !isSizeKey(read.key) || read.quoted) return undefined;
  return { key: read.key, negated: read.negated, choices: sizeChoices(read.key, read.value) };
}

/** The text and chip after a value is picked from the list while a size key is typed: the piece being typed goes, the term comes as a chip with its minus. */
export function pickSize(text: string, key: SizeKey, value: string): Completed {
  const start = lastTokenStart(text);
  const read = readTerm(text.slice(start));
  return { term: { key, value, negated: read?.negated ?? false }, text: text.slice(0, start) };
}

/** The text holds a size term, finished or being typed. */
export const typesSize = (text: string): boolean =>
  text.split(/\s+/).some((piece) => {
    const key = readTerm(piece)?.key;
    return key !== undefined && isSizeKey(key);
  });
