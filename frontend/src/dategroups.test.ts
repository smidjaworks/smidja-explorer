import { describe, expect, it } from "vitest";
import { boundsAt, dateGroups, groupStart, SUNDAY, type DateGroup } from "./dategroups";

/** A local time: month from 1, as written. */
const at = (y: number, mo: number, d: number, h = 0, mi = 0, s = 0, ms = 0): number =>
  new Date(y, mo - 1, d, h, mi, s, ms).getTime();

const groupsOf = (times: readonly number[], now: Date, weekStart?: number): DateGroup[] =>
  dateGroups(times.length, (i) => times[i] ?? 0, now, weekStart);

const keysAndCounts = (groups: readonly DateGroup[]): string[] => groups.map((g) => `${g.key}:${g.count}`);

// Wednesday 25 November 2026, in the afternoon: the week began on Monday the 23rd.
const wednesday = new Date(2026, 10, 25, 15, 0);

const newestFirst = [
  at(2026, 11, 25, 0, 0), // today, at midnight
  at(2026, 11, 24, 23, 59, 59, 999), // yesterday, its last moment
  at(2026, 11, 24, 0, 0),
  at(2026, 11, 23, 23, 59), // earlier this week
  at(2026, 11, 23, 0, 0), // the week's first moment
  at(2026, 11, 22, 23, 59), // last week
  at(2026, 11, 16, 0, 0), // last week's first moment
  at(2026, 11, 15, 23, 59), // earlier this month
  at(2026, 11, 1, 0, 0),
  at(2026, 10, 31, 23, 59), // October
  at(2026, 10, 1, 0, 0),
  at(2026, 1, 1, 0, 0), // January
  at(2025, 12, 31, 23, 59), // 2025
  at(2019, 6, 1), // 2019
];

describe("dateGroups", () => {
  it("cuts a list sorted newest first at each boundary, in local time", () => {
    expect(keysAndCounts(groupsOf(newestFirst, wednesday))).toEqual([
      "today:1",
      "yesterday:2",
      "thisWeek:2",
      "lastWeek:2",
      "thisMonth:2",
      "month-2026-9:2",
      "month-2026-0:1",
      "year-2025:1",
      "year-2019:1",
    ]);
  });

  it("gives each group the position of its first file", () => {
    const starts = groupsOf(newestFirst, wednesday).map((g) => g.start);
    expect(starts).toEqual([0, 1, 3, 5, 7, 9, 11, 12, 13]);
  });

  it("follows a list sorted oldest first, the groups the other way round", () => {
    const oldestFirst = [...newestFirst].reverse();
    const groups = groupsOf(oldestFirst, wednesday);
    expect(keysAndCounts(groups)).toEqual(keysAndCounts(groupsOf(newestFirst, wednesday)).reverse());
    expect(groups.map((g) => g.start)).toEqual([0, 1, 2, 3, 5, 7, 9, 11, 13]);
  });

  it("puts the moment before midnight in yesterday and midnight in today", () => {
    const groups = groupsOf([at(2026, 11, 25), at(2026, 11, 24, 23, 59, 59, 999)], wednesday);
    expect(keysAndCounts(groups)).toEqual(["today:1", "yesterday:1"]);
  });

  it("has no earlier this week on the week's first day: Sunday is yesterday, the Monday before last week", () => {
    const monday = new Date(2026, 10, 23, 9, 0);
    const times = [at(2026, 11, 23, 8), at(2026, 11, 22, 12), at(2026, 11, 21, 12), at(2026, 11, 16), at(2026, 11, 15)];
    expect(keysAndCounts(groupsOf(times, monday))).toEqual(["today:1", "yesterday:1", "lastWeek:2", "thisMonth:1"]);
  });

  it("starts the week on Sunday when told to", () => {
    expect(boundsAt(wednesday, SUNDAY).week).toBe(at(2026, 11, 22));
    expect(boundsAt(wednesday).week).toBe(at(2026, 11, 23));
    const times = [at(2026, 11, 22, 12), at(2026, 11, 21, 12), at(2026, 11, 15, 12), at(2026, 11, 14, 12)];
    expect(keysAndCounts(groupsOf(times, wednesday, SUNDAY))).toEqual(["thisWeek:1", "lastWeek:2", "thisMonth:1"]);
  });

  it("lets last week reach into the month before, which keeps the rest of it", () => {
    const tuesday = new Date(2026, 11, 2, 10, 0); // 2 December; the week began on 30 November
    const times = [at(2026, 12, 1, 9), at(2026, 11, 30, 9), at(2026, 11, 23), at(2026, 11, 22, 23, 59)];
    expect(keysAndCounts(groupsOf(times, tuesday))).toEqual([
      "yesterday:1",
      "thisWeek:1",
      "lastWeek:1",
      "month-2026-10:1",
    ]);
  });

  it("gives the days of last year in this week to the week, and the rest to the year", () => {
    const friday = new Date(2027, 0, 1, 10, 0); // New Year's Day; the week began on 28 December
    const times = [
      at(2027, 1, 1, 9),
      at(2026, 12, 31),
      at(2026, 12, 28),
      at(2026, 12, 27, 23),
      at(2026, 12, 21),
      at(2026, 12, 20),
    ];
    expect(keysAndCounts(groupsOf(times, friday))).toEqual([
      "today:1",
      "yesterday:1",
      "thisWeek:1",
      "lastWeek:2",
      "year-2026:1",
    ]);
  });

  it("puts a time after now, from a clock set wrong, in today", () => {
    expect(keysAndCounts(groupsOf([at(2027, 3, 1), at(2026, 11, 25, 1)], wednesday))).toEqual(["today:2"]);
  });

  it("has no groups for no files", () => {
    expect(groupsOf([], wednesday)).toEqual([]);
  });

  it("carries a time inside a month and a year for their names", () => {
    const [october, older] = groupsOf([at(2026, 10, 3), at(2024, 2, 1)], wednesday);
    expect(october?.when).toEqual({ kind: "month", at: at(2026, 10, 3) });
    expect(older?.when).toEqual({ kind: "year", at: at(2024, 2, 1) });
  });
});

describe("groupStart", () => {
  const groups = groupsOf(newestFirst, wednesday); // starts 0, 1, 3, 5, 7, 9, 11, 12, 13

  it("goes to the first file of the next group from anywhere in a group", () => {
    expect(groupStart(groups, 1, 1)).toBe(3);
    expect(groupStart(groups, 2, 1)).toBe(3);
    expect(groupStart(groups, 0, 1)).toBe(1);
  });

  it("goes to the first file of the group before", () => {
    expect(groupStart(groups, 4, -1)).toBe(1);
    expect(groupStart(groups, 3, -1)).toBe(1);
  });

  it("stays at the ends", () => {
    expect(groupStart(groups, 13, 1)).toBeUndefined();
    expect(groupStart(groups, 0, -1)).toBeUndefined();
    expect(groupStart(groups, 99, 1)).toBeUndefined();
  });

  it("goes from no file, or a folder, to the first group going down, and nowhere going up", () => {
    expect(groupStart(groups, -1, 1)).toBe(0);
    expect(groupStart(groups, -3, -1)).toBeUndefined();
    expect(groupStart([], -1, 1)).toBeUndefined();
  });
});
