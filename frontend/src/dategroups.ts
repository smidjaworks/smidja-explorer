// The date groups of the browser (board 30): the files of a list sorted by
// a date, cut into Today, Yesterday, Earlier this week, Last week, Earlier
// this month, each earlier month of this year and each earlier year. Pure:
// the dates and "now" in, the groups out; everything is in local time.
//
// The week starts on Monday. The app's language is English without a region
// and the language of Windows is not read (ADR 0030), so the locale cannot
// say where a week starts; Monday is the ISO 8601 start. `weekStart` takes
// another day when the app learns one.

/** Which group a file falls in, as the header names it. A month and a year carry a time inside them. */
export type GroupWhen =
  { kind: "today" | "yesterday" | "thisWeek" | "lastWeek" | "thisMonth" } | { kind: "month" | "year"; at: number };

/** One run of files under a header. */
export interface DateGroup {
  /** Names the group among the others of its list: "today", "month-2026-9", "year-2025". */
  key: string;
  when: GroupWhen;
  /** The position of its first file in the list. */
  start: number;
  count: number;
}

/** Days of the week as `Date.getDay` counts them. */
export const SUNDAY = 0;
export const MONDAY = 1;

/** Where the groups that move with today begin, in Unix ms. */
export interface Bounds {
  today: number;
  yesterday: number;
  week: number;
  lastWeek: number;
  month: number;
  year: number;
}

/** Local midnight `days` after the day of `now`; a day is not always 24 hours. */
const midnight = (now: Date, days = 0): number =>
  new Date(now.getFullYear(), now.getMonth(), now.getDate() + days).getTime();

/** The starts of the groups that move with today, for a week that starts on `weekStart`. */
export function boundsAt(now: Date, weekStart: number = MONDAY): Bounds {
  const intoWeek = (now.getDay() - weekStart + 7) % 7;
  return {
    today: midnight(now),
    yesterday: midnight(now, -1),
    week: midnight(now, -intoWeek),
    lastWeek: midnight(now, -intoWeek - 7),
    month: new Date(now.getFullYear(), now.getMonth(), 1).getTime(),
    year: new Date(now.getFullYear(), 0, 1).getTime(),
  };
}

/** A group with the times it holds: from `from` up to, not including, `to`. */
export interface Slot {
  key: string;
  when: GroupWhen;
  from: number;
  to: number;
}

type Moving = "today" | "yesterday" | "thisWeek" | "lastWeek" | "thisMonth";

/** The groups that move with today, newest first, each with where it begins. */
const movingStarts = (b: Bounds): readonly (readonly [Moving, number])[] => [
  ["today", b.today],
  ["yesterday", b.yesterday],
  ["thisWeek", b.week],
  ["lastWeek", b.lastWeek],
  ["thisMonth", b.month],
];

/** The month or the year a time before this month falls in. */
function calendarSlot(ms: number, b: Bounds, below: number): Slot {
  const at = new Date(ms);
  const y = at.getFullYear();
  if (ms >= b.year) {
    const m = at.getMonth();
    const from = new Date(y, m, 1).getTime();
    return {
      key: `month-${y}-${m}`,
      when: { kind: "month", at: ms },
      from,
      to: Math.min(below, new Date(y, m + 1, 1).getTime()),
    };
  }
  const from = new Date(y, 0, 1).getTime();
  return {
    key: `year-${y}`,
    when: { kind: "year", at: ms },
    from,
    to: Math.min(below, new Date(y + 1, 0, 1).getTime()),
  };
}

/**
 * The group of a time. The groups are tried newest first, so one that
 * overlaps a newer one (last week reaching into the month before) keeps
 * only what the newer ones left: every group is one run of time. A time
 * after today, from a clock set wrong, is today's.
 */
export function slotOf(ms: number, b: Bounds): Slot {
  let below = Infinity;
  for (const [kind, from] of movingStarts(b)) {
    if (ms >= from && from < below) return { key: kind, when: { kind }, from, to: below };
    below = Math.min(below, from);
  }
  return calendarSlot(ms, b, below);
}

/**
 * The files of a list cut into groups by their dates, in the list's order:
 * newest first or oldest first, as it is sorted. `timeAt` is the date of the
 * file at a position, in Unix ms. A group without files is not there.
 * Each file costs two comparisons; only a file in another group than the
 * one before works out its group.
 */
export function dateGroups(
  count: number,
  timeAt: (index: number) => number,
  now: Date,
  weekStart: number = MONDAY,
): DateGroup[] {
  const b = boundsAt(now, weekStart);
  const groups: DateGroup[] = [];
  let slot: Slot | undefined;
  for (let i = 0; i < count; i++) {
    const ms = timeAt(i);
    if (slot && ms >= slot.from && ms < slot.to) continue;
    const next = slotOf(ms, b);
    const last = groups.at(-1);
    if (last && last.key === next.key) {
      slot = next;
      continue;
    }
    if (last) last.count = i - last.start;
    groups.push({ key: next.key, when: next.when, start: i, count: 0 });
    slot = next;
  }
  const last = groups.at(-1);
  if (last) last.count = count - last.start;
  return groups;
}

/**
 * Where Ctrl+Up (`by` -1) or Ctrl+Down (1) takes the cursor: the first file
 * of the group before or after the one the file at `position` is in. From
 * no file (-1, or a folder above the files) Ctrl+Down goes to the first
 * group. Undefined when there is no group that way.
 */
export function groupStart(groups: readonly DateGroup[], position: number, by: -1 | 1): number | undefined {
  if (position < 0) return by === 1 ? groups[0]?.start : undefined;
  const at = groups.findIndex((g) => position >= g.start && position < g.start + g.count);
  return at < 0 ? undefined : groups[at + by]?.start;
}
