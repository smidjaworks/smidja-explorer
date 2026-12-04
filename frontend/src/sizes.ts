// Search by a picture's size (board 114): the size terms of the search
// line read as Go reads them (internal/search/size.go), their chips in
// words, and what the popover reads back from the line and writes into
// it. Pure. Go parses the whole text; the UI reads a term only to make
// its chip, to fill the popover and to offer values while one is typed.

/** The keys of size terms: three sizes in pixels, the ratio and the orientation. */
export type SizeKey = "width" | "height" | "long" | "ratio" | "orientation";
/** The keys that take a number of pixels. */
export type PixelKey = Extract<SizeKey, "width" | "height" | "long">;

export const SIZE_KEYS: readonly SizeKey[] = ["width", "height", "long", "ratio", "orientation"];
export const PIXEL_KEYS: readonly PixelKey[] = ["width", "height", "long"];

export const isSizeKey = (key: string): key is SizeKey => SIZE_KEYS.some((k) => k === key);
export const isPixelKey = (key: string): key is PixelKey => PIXEL_KEYS.some((k) => k === key);

/** The orientations, as orientation: names them. */
export type Orientation = "landscape" | "portrait" | "square";
export const ORIENTATIONS: readonly Orientation[] = ["landscape", "portrait", "square"];

/** The usual ratios the popover's menu and the list under the field offer, wide then tall. */
export const RATIOS: readonly string[] = ["1:1", "4:3", "3:2", "16:9", "21:9", "3:4", "2:3", "9:16"];

/** The thresholds the list offers after width:, height: or long:. */
export const THRESHOLDS: readonly string[] = [">=1920", ">=2560", ">=3840", "<1000"];

/** How a value bounds its size: alone, a comparison, or a range with one side or both. */
export type SizeForm = "exact" | "atLeast" | "over" | "atMost" | "under" | "between" | "from" | "upTo";

/** A size value read: its form and its numbers as typed (a ratio's as 16:9, 3/2 or 1.5). */
export interface SizeValue {
  form: SizeForm;
  from: string;
  to: string;
}

const PIXELS = /^[0-9]{1,9}$/;
const NUMBER = /^[0-9]{1,9}(\.[0-9]{1,6})?$/;

/** A ratio's value as a number: 16:9, 16/9 or 1.78, over 0; undefined for anything else. */
export function ratioOf(text: string): number | undefined {
  const [w = "", h, ...rest] = text.split(/[:/]/);
  if (rest.length > 0 || !NUMBER.test(w) || (h !== undefined && !NUMBER.test(h))) return undefined;
  const v = h === undefined ? Number(w) : Number(w) / Number(h);
  return v > 0 && Number.isFinite(v) ? v : undefined;
}

/** A number of the key's kind, or undefined: pixels are whole numbers, digits only. */
const numberOf = (key: Exclude<SizeKey, "orientation">, text: string): number | undefined =>
  key === "ratio" ? ratioOf(text) : PIXELS.test(text) ? Number(text) : undefined;

const COMPARISONS: readonly [string, SizeForm][] = [
  [">=", "atLeast"],
  ["<=", "atMost"],
  [">", "over"],
  ["<", "under"],
];

/** A range a..b: either side may be left out, not both, and a is not over b. */
function rangeOf(key: Exclude<SizeKey, "orientation">, from: string, to: string): SizeValue | undefined {
  const a = from === "" ? undefined : numberOf(key, from);
  const b = to === "" ? undefined : numberOf(key, to);
  if ((from !== "" && a === undefined) || (to !== "" && b === undefined) || (a === undefined && b === undefined))
    return undefined;
  if (a !== undefined && b !== undefined && a > b) return undefined;
  const form: SizeForm = a === undefined ? "upTo" : b === undefined ? "from" : "between";
  return { form, from, to };
}

/** The value of a size term read as Go reads it; undefined when Go would name it back as not a size, a ratio or an orientation. */
export function readSize(key: SizeKey, value: string): SizeValue | undefined {
  const text = value.trim();
  if (key === "orientation") {
    const o = text.toLowerCase();
    return ORIENTATIONS.some((x) => x === o) ? { form: "exact", from: o, to: "" } : undefined;
  }
  const at = text.indexOf("..");
  if (at >= 0) return rangeOf(key, text.slice(0, at), text.slice(at + 2));
  for (const [op, form] of COMPARISONS) {
    if (text.startsWith(op)) {
      const rest = text.slice(op.length);
      return numberOf(key, rest) === undefined ? undefined : { form, from: rest, to: "" };
    }
  }
  return numberOf(key, text) === undefined ? undefined : { form: "exact", from: text, to: "" };
}

/** A size term of the line: its key, value and minus, as the chips keep them. */
export interface SizeTerm {
  readonly key: string;
  readonly value: string;
  readonly negated: boolean;
}

/** The smallest and largest number of pixels a term allows, as the popover's fields show them; "" for an open side. */
export interface PixelRange {
  min: string;
  max: string;
}

/** A term's value as a range of whole pixels: >1920 is at least 1,921, <800 at most 799. */
function pixelRangeOf(v: SizeValue): PixelRange {
  const n = Number(v.from);
  switch (v.form) {
    case "exact":
      return { min: v.from, max: v.from };
    case "atLeast":
    case "from":
      return { min: v.from, max: "" };
    case "over":
      return { min: String(n + 1), max: "" };
    case "atMost":
      return { min: "", max: v.from };
    case "under":
      return { min: "", max: String(n - 1) };
    case "upTo":
      return { min: "", max: v.to };
    case "between":
      return { min: v.from, max: v.to };
  }
}

/** What the popover shows for a key of pixels: the range of the first term of that key with no minus; empty fields when there is none. */
export function pixelRange(terms: readonly SizeTerm[], key: PixelKey): PixelRange {
  const term = terms.find((t) => t.key === key && !t.negated);
  const read = term ? readSize(key, term.value) : undefined;
  return read ? pixelRangeOf(read) : { min: "", max: "" };
}

/** The value a key of pixels is written with from the popover's two fields; undefined when both are empty or one is not a number. */
export function pixelValue(range: PixelRange): string | undefined {
  const min = range.min.trim();
  const max = range.max.trim();
  if ((min !== "" && !PIXELS.test(min)) || (max !== "" && !PIXELS.test(max))) return undefined;
  if (min !== "" && max !== "") return min === max ? min : `${min}..${max}`;
  if (min !== "") return `>=${min}`;
  return max === "" ? undefined : `<=${max}`;
}

/** The orientation the line asks for, without a minus; undefined for any. */
export function orientationOf(terms: readonly SizeTerm[]): Orientation | undefined {
  const term = terms.find((t) => t.key === "orientation" && !t.negated);
  const o = term?.value.trim().toLowerCase();
  return ORIENTATIONS.find((x) => x === o);
}

/** The ratio the line asks for, as typed, without a minus and alone (no comparison or range); undefined for any. */
export function ratioIn(terms: readonly SizeTerm[]): string | undefined {
  const term = terms.find((t) => t.key === "ratio" && !t.negated);
  return term && readSize("ratio", term.value)?.form === "exact" ? term.value.trim() : undefined;
}

/** The terms with those of one key and no minus replaced by one of this value, or taken out when there is none; those with a minus stay. */
export function withSize<T extends SizeTerm>(
  terms: readonly T[],
  key: SizeKey,
  value: string | undefined,
  make: (v: string) => T,
): T[] {
  const kept = terms.filter((t) => t.key !== key || t.negated);
  return value === undefined ? kept : [...kept, make(value)];
}

/** The line holds a size term, with or without a minus. */
export const anySize = (terms: readonly SizeTerm[]): boolean => terms.some((t) => isSizeKey(t.key));

/** The values the list under the field offers while a size key is typed: thresholds after a key of pixels, the values that start with what is typed after orientation: and ratio:. */
export function sizeChoices(key: SizeKey, typed: string): readonly string[] {
  const part = typed.trim().toLowerCase();
  if (key === "orientation") return ORIENTATIONS.filter((o) => o.startsWith(part));
  if (key === "ratio") return RATIOS.filter((r) => r.startsWith(part));
  return THRESHOLDS.filter((v) => v.startsWith(part));
}

/** A picture's size as shown, after the owner's quarter turns (the width and height Go stores are as the picture's own orientation shows it); undefined while not known. */
export function shownSize(row: {
  width: number;
  height: number;
  turn: number;
  kind: string;
}): { width: number; height: number } | undefined {
  if (row.width <= 0 || row.height <= 0 || row.kind === "video") return undefined;
  return row.turn % 2 === 1 ? { width: row.height, height: row.width } : { width: row.width, height: row.height };
}
