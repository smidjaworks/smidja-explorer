// What the Descriptions tab lists (board 96): the words or the sentence
// searched, the filters and the order, as Go reads them and as they are
// kept with the tab between runs. Pure: no signal and no call.

import * as api from "./api";

/** Searched by its words, or a sentence by its meaning. */
export type By = "words" | "meaning";
/** When the description was made: any time, today, the last 7 or 30 days. */
export type When = "any" | "today" | "week" | "month";
export const WHENS: readonly When[] = ["any", "today", "week", "month"];

/** What the tab lists. */
export interface Query {
  text: string;
  by: By;
  sort: api.DescriptionSort;
  /** "" all models, a model's ID, or api.MODEL_BY_YOU. */
  model: string;
  when: When;
  /** The folder and below; 0 the whole library. */
  dir: number;
  /** The folder's path, for the menu's value. */
  dirPath: string;
  show: api.Show;
  /** The description group listed, by the file it is named by (board 241); 0 every description. */
  group: number;
  /** The description the group is named by, for its chip. */
  groupText: string;
}

/** The list as it first opens: the described ones, the newest first. */
export const DEFAULT: Query = {
  text: "",
  by: "words",
  sort: "newest",
  model: "",
  when: "any",
  dir: 0,
  dirPath: "",
  show: "described",
  group: 0,
  groupText: "",
};

const DAY = 86_400_000;

/** Since when a When keeps descriptions; 0 for any time. */
export function sinceOf(when: When, now = Date.now()): number {
  if (when === "any") return 0;
  if (when === "today") return new Date(new Date(now).setHours(0, 0, 0, 0)).getTime();
  return now - (when === "week" ? 7 : 30) * DAY;
}

/** The query as Go reads it. */
export function toApi(q: Query, now = Date.now()): api.DescriptionQuery {
  return {
    text: q.text,
    meaning: q.by === "meaning",
    model: q.model,
    sinceMs: sinceOf(q.when, now),
    dir: q.dir,
    state: q.show,
    sort: q.sort,
    group: q.group,
  };
}

const BYS: readonly By[] = ["words", "meaning"];
const isBy = (v: unknown): v is By => BYS.some((b) => b === v);
const isWhen = (v: unknown): v is When => WHENS.some((w) => w === v);
const isShow = (v: unknown): v is api.Show => api.SHOWS.some((x) => x === v);
const isSort = (v: unknown): v is api.DescriptionSort => api.DESCRIPTION_SORTS.some((x) => x === v);

/** What is kept of a query between runs: the choices, not the text, the folder nor the group. */
export function keptOf({ by, sort, model, when, show }: Query): string {
  return JSON.stringify({ by, sort, model, when, show });
}

/** The query that was kept, what does not read as it is by default; null for a text that is none. */
export function queryFrom(text: string): Query | null {
  let v: unknown;
  try {
    v = JSON.parse(text);
  } catch {
    return null;
  }
  if (typeof v !== "object" || v === null) return null;
  const get = (key: string): unknown => Reflect.get(v, key);
  const [by, sort, model, when, show] = [get("by"), get("sort"), get("model"), get("when"), get("show")];
  return {
    ...DEFAULT,
    by: isBy(by) ? by : DEFAULT.by,
    sort: isSort(sort) ? sort : DEFAULT.sort,
    model: typeof model === "string" ? model : DEFAULT.model,
    when: isWhen(when) ? when : DEFAULT.when,
    show: isShow(show) ? show : DEFAULT.show,
  };
}
