// A tag's context (board 111): the web pages the owner keeps about it, its
// description's first sentence as a tooltip, how it is suggested from the
// pictures' descriptions, and the tags under "Used often, no description".
// A link opens in the browser on a click, never fetched (D2).

import { signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import * as problem from "./problem";
import { tagById } from "./tagging";
import type { Point, ReorderItem } from "./ui";
import { compareText } from "./i18n";

/** The most links a tag keeps (Go's contracts.MaxTagLinks). */
export const MAX_LINKS = 10;

/** A tag's links, none for null. */
export const linksOf = (tag: api.Tag): readonly api.TagLink[] => tag.links ?? [];

/** The kinds matched against the pictures' descriptions (D6): never a character, series, person or artist. */
const DESCRIBING: readonly string[] = ["medium", "subject", "general", "meta"];

/** Whether a tag of the kind is matched against the descriptions. */
export const describes = (kind: string): boolean => DESCRIBING.includes(kind);

/** On how many files a tag without a description is listed under "Used often, no description" (D13). */
export const OFTEN = 20;

/** The tags under "Used often, no description": a describing kind, on OFTEN files or more, the most files first. */
export function undescribed(tags: readonly api.Tag[]): api.Tag[] {
  return tags
    .filter((t) => describes(t.type) && t.count >= OFTEN && t.description.trim() === "")
    .sort((a, b) => b.count - a.count || compareText(a.name, b.name));
}

/** A description's first sentence, for a tooltip: up to its first full stop, question or exclamation mark followed by a space, or the whole of its first line. */
export function firstSentence(text: string): string {
  const line = text.trim().split("\n")[0] ?? "";
  const end = /[.!?](\s|$)/.exec(line);
  return end ? line.slice(0, end.index + 1) : line;
}

/** A tag chip's tooltip (D3): the first sentence of the tag's description; none without one. */
export function tipOf(tag: number | api.Tag): { title?: string } {
  const known = typeof tag === "number" ? tagById(tag) : tag;
  const first = firstSentence(known?.description ?? "");
  return first === "" ? {} : { title: first };
}

/** A link's address without its scheme and path: what it is shown with beside its title. */
export function hostOf(url: string): string {
  try {
    return new URL(url).host;
  } catch {
    return url;
  }
}

/** Whether a typed address can be a link: http or https with a host, as Go checks it. */
export function webAddress(text: string): boolean {
  try {
    const u = new URL(text.trim());
    return (u.protocol === "http:" || u.protocol === "https:") && u.host !== "";
  } catch {
    return false;
  }
}

/** A link as a row of a ReorderList: its title (its address without one), its host, the whole address as the tooltip. */
export const linkRow = (l: api.TagLink, at: number): ReorderItem<number> => ({
  key: at,
  label: l.title || l.url,
  note: hostOf(l.url),
  title: l.url,
});

/** The links with one at `from` moved to `to`. */
export function moved(links: readonly api.TagLink[], from: number, to: number): api.TagLink[] {
  const out = [...links];
  const [link] = out.splice(from, 1);
  if (link) out.splice(to, 0, link);
  return out;
}

/** Opens a link in the browser; a failure is the window's problem (board 111, "An address that will not open"). */
export async function openLink(url: string): Promise<void> {
  try {
    await api.openURL(url);
  } catch (err) {
    problem.problem.value = api.toApiError(err);
  }
}

/** How the tag in the manager's panel is suggested from the descriptions; null until read. */
export const how = signal<api.TagSuggestedBy | null>(null);

const howReads = latest();

/** Reads how the tag is suggested; a failure leaves the part out. */
export function loadHow(tag: number): Promise<void> {
  how.value = null;
  return howReads.read(
    () => api.howSuggested(tag),
    (h) => (how.value = h),
    () => (how.value = null),
  );
}

/** "About this tag" (board 111, D3): the tag whose context floats at the point of its menu; null while closed. */
export const about = signal<{ tag: number; at: Point } | null>(null);

/** Opens About this tag at the point of the tag's menu. */
export const openAbout = (tag: number, at: Point): void => void (about.value = { tag, at });

/** Closes About this tag. */
export const closeAbout = (): void => void (about.value = null);
