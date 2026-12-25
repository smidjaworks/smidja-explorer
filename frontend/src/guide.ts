// The Guide tab (boards 139 and 141): the contents, the article read and the
// place in it, back and forward through what was read, and the search with
// the matches marked in the article. The guide follows the app's language at
// once, on the same article and section (board 142, D8). The tab keeps its
// article and section between runs.

import { effect, signal, untracked } from "@preact/signals";
import * as api from "./api";
import { toApiError, type ApiError } from "./apiError";
import { GUIDE_START } from "./guidelinks";
import { language } from "./i18n";
import { latest } from "./latest";
import * as problem from "./problem";
import { guideShown, screen, type GuidePlace } from "./tabs";

/** The guide's chapters, in the language on screen; null until read. */
export const contents = signal<api.GuideContents | null>(null);
/** Where the tab is: the article and the section asked for. */
export const at = signal<GuidePlace>({ id: GUIDE_START });
/** The article read, with the matches of the search marked; null while it is read or is not in the guide. */
export const article = signal<api.GuideArticle | null>(null);
/** The article asked for is not in this version's guide (board 139, D7). */
export const missing = signal(false);
/** Why the guide could not be read. */
export const failed = signal<ApiError | null>(null);
/** What the search field holds. */
export const query = signal("");
/** What the search found, best first; null while nothing is searched. */
export const hits = signal<readonly api.GuideHit[] | null>(null);
/** The result the cursor is on. */
export const cursor = signal(0);
/** The match of the article in view, from 0; its strip counts from 1. */
export const match = signal(0);
/** Asks the view to bring a place into view: a section, the match in view, or the top. Its count changes each time. */
export const scroll = signal<{ to: "section" | "match" | "top"; n: number }>({ to: "top", n: 0 });
/** The section in view, as the article is scrolled (On this page). */
export const inView = signal("");
/** The search field takes the focus: Ctrl+F. Its count changes each time. */
export const findFocus = signal(0);
/** In a narrow tab, whose contents are a picker: the search is open over the article. */
export const searching = signal(false);

/** Ctrl+F, and the narrow tab's search icon: the search open, the focus in its field. */
export function find(): void {
  searching.value = true;
  findFocus.value++;
}

const lang = (): api.GuideLang => language.value;
const reads = latest();
const searches = latest();
let back: GuidePlace[] = [];
let forward: GuidePlace[] = [];
let opened = false;

/** A place, its section left out when it has none. */
const placeOf = (id: string, section: string | undefined): GuidePlace => (section ? { id, section } : { id });

/** Where the tab is now: its article, at the section in view. */
const here = (): GuidePlace => placeOf(at.value.id, inView.value || at.value.section);

/** Asks the view to scroll. */
function scrollTo(to: "section" | "match" | "top"): void {
  scroll.value = { to, n: scroll.value.n + 1 };
}

/** Reads the contents, in the language on screen. */
async function readContents(): Promise<void> {
  await reads.read(
    () => api.guideContents(lang()),
    (c) => (contents.value = c),
  );
}

/** Reads the article the tab is at, with the search's matches marked, and brings its section or first match into view. */
export async function readArticle(): Promise<void> {
  const place = at.value;
  await api.guideArticle(lang(), place.id, query.value).then(
    (a) => {
      if (at.value.id !== place.id) return;
      article.value = a;
      missing.value = false;
      failed.value = null;
      match.value = 0;
      scrollTo(query.value.trim() !== "" && a.matches > 0 ? "match" : place.section ? "section" : "top");
    },
    (err: unknown) => {
      const e = toApiError(err);
      article.value = null;
      missing.value = e.code === "not_found";
      failed.value = missing.value ? null : e;
    },
  );
}

/** The tab comes on screen: the contents and the article, read afresh. */
export async function open(): Promise<void> {
  opened = true;
  await Promise.all([readContents(), readArticle()]);
}

/** Goes to an article and a section, remembering where it was for Back. */
export function go(place: GuidePlace): void {
  if (place.id === at.value.id && place.section === at.value.section && article.value) {
    if (place.section) scrollTo("section");
    return;
  }
  back = [...back, here()];
  forward = [];
  at.value = place;
  void readArticle();
}

/** Alt+Left and Alt+Right: back and forward through what was read, as a browser does. */
export function step(way: "back" | "forward"): void {
  const from = way === "back" ? back : forward;
  const to = from.at(-1);
  if (!to) return;
  const now = here();
  if (way === "back") {
    back = back.slice(0, -1);
    forward = [...forward, now];
  } else {
    forward = forward.slice(0, -1);
    back = [...back, now];
  }
  at.value = to;
  void readArticle();
}

/** Whether there is somewhere to go back or forward to. */
export const canStep = (way: "back" | "forward"): boolean => (way === "back" ? back : forward).length > 0;

/** Every article in the contents' order. */
export const order = (): readonly api.GuideEntry[] => (contents.value?.chapters ?? []).flatMap((c) => c.articles ?? []);

/** Up and Down: the article before or after in the contents, or the result before or after while searching. */
export function stepArticle(by: 1 | -1): void {
  const found = hits.value;
  if (found) {
    chooseHit(cursor.value + by);
    return;
  }
  const list = order();
  const next = list[list.findIndex((e) => e.id === at.value.id) + by];
  if (next) go({ id: next.id });
}

/** Searches the guide as the field changes; an empty field gives the contents back. */
export async function search(text: string): Promise<void> {
  query.value = text;
  if (text.trim() === "") {
    clearSearch();
    return;
  }
  await searches.read(
    () => api.searchGuide(lang(), text),
    (found) => {
      hits.value = found;
      cursor.value = 0;
    },
  );
}

/** Puts the cursor on a result, kept within the list. */
export function chooseHit(i: number): void {
  const n = hits.value?.length ?? 0;
  if (n > 0) cursor.value = Math.min(Math.max(i, 0), n - 1);
}

/** Opens a result at its first match: Enter or a click. */
export function openHit(i = cursor.value): void {
  const hit = hits.value?.[i];
  if (!hit) return;
  cursor.value = i;
  if (hit.id === at.value.id) void readArticle();
  else go({ id: hit.id });
}

/** Esc, or Clear the search: the contents back, at the article read, its marks gone. */
export function clearSearch(): void {
  searches.drop();
  const had = query.value.trim() !== "" || hits.value !== null;
  query.value = "";
  hits.value = null;
  cursor.value = 0;
  if (had && article.value?.matches) void readArticle();
}

/** F3 and Shift+F3: the next or the previous match in the article, round. */
export function stepMatch(by: 1 | -1): void {
  const n = article.value?.matches ?? 0;
  if (n === 0) return;
  match.value = (match.value + by + n) % n;
  scrollTo("match");
}

/** The tab is aimed at a place: F1, a Learn more, a line of Help; undefined keeps the article read last. */
function aim(place: GuidePlace | undefined): void {
  if (!place) return;
  if (opened) go(place);
  else at.value = place;
}

/** What the tab keeps between runs: its article and section. */
const kept = (): string => JSON.stringify({ id: at.value.id, section: inView.value || at.value.section || "" });

/** Takes back the article and section kept. */
function restore(list: string): void {
  try {
    const v: unknown = JSON.parse(list);
    if (typeof v !== "object" || v === null) return;
    const id: unknown = Reflect.get(v, "id");
    const section: unknown = Reflect.get(v, "section");
    if (typeof id === "string") at.value = placeOf(id, typeof section === "string" ? section : undefined);
  } catch {
    // kept by an older run in another shape: the guide opens at its start
  }
}

/** The tab was closed: what it read goes, and the history with it. */
function closed(): void {
  opened = false;
  back = [];
  forward = [];
  searching.value = false;
  clearSearch();
}

screen("guide", {
  shown: () => void open(),
  again: () => void readArticle(),
  aim,
  kept,
  restore,
  closed,
});

// The guide follows the app's language at once, at the same article and section, the search searched again.
effect(() => {
  void language.value;
  untracked(() => {
    if (!opened || !guideShown()) return;
    at.value = here();
    void readContents();
    if (query.value.trim() !== "") void search(query.value);
    void readArticle();
  });
});

/** Copies a snippet of an article; a refusal is said as any other. */
export function copySnippet(text: string): void {
  api.copyText(text).catch(problem.complain);
}

/** Opens an article's link to the web; a refusal is said as any other. */
export function openLink(url: string): void {
  api.openURL(url).catch(problem.complain);
}
