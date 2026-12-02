// Days by the calendar, over the two changes of the clocks of 2026 in
// Prague, the zone vitest.config.ts sets for every run: a day of 23 hours
// on 29 March and one of 25 hours on 25 October.

import { describe, expect, it } from "vitest";
import { addDays, dayFrom, midnight } from "./days";

/** A local time in 2026. */
const at = (month: number, day: number, hour = 0, minute = 0): number =>
  new Date(2026, month - 1, day, hour, minute).getTime();

describe("the days", () => {
  it("run in a zone whose clocks change", () => {
    expect(new Date(at(3, 28, 12)).getTimezoneOffset()).toBe(-60);
    expect(new Date(at(3, 30, 12)).getTimezoneOffset()).toBe(-120);
  });

  it("count whole days over a change of the clocks", () => {
    expect(addDays(at(3, 28, 15), 2)).toBe(at(3, 30));
    expect(addDays(at(10, 26, 9), -1)).toBe(at(10, 25));
    expect(midnight(at(10, 25, 23, 30))).toBe(at(10, 25));
  });

  it("tell today, yesterday and earlier days by the calendar", () => {
    const now = at(11, 30, 10);
    expect(dayFrom(at(11, 30), now)).toBe("today");
    expect(dayFrom(at(11, 29), now)).toBe("yesterday");
    expect(dayFrom(at(11, 28, 23, 59), now)).toBe("earlier");
  });

  it("keep yesterday a whole day after a day of 23 hours", () => {
    const now = at(3, 30, 10);
    expect(dayFrom(at(3, 29, 0, 30), now)).toBe("yesterday");
    expect(dayFrom(at(3, 28, 23, 30), now)).toBe("earlier"); // 24 hours back would call it yesterday
  });

  it("keep yesterday a whole day after a day of 25 hours", () => {
    const now = at(10, 26, 10);
    expect(dayFrom(at(10, 25, 0, 30), now)).toBe("yesterday"); // 24 hours back would call it earlier
    expect(dayFrom(at(10, 24, 23, 30), now)).toBe("earlier");
  });
});
