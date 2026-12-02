// Days on this computer's calendar: midnight to midnight, local time. A day
// is not always 24 hours (the clocks change twice a year), so a day is
// counted by the calendar, never by adding hours.

/** The local midnight that begins the day of ms. */
export const midnight = (ms: number): number => new Date(ms).setHours(0, 0, 0, 0);

/** The local midnight n days after (or before) the day of ms, whatever the clocks did between. */
export function addDays(ms: number, n: number): number {
  const d = new Date(midnight(ms));
  d.setDate(d.getDate() + n);
  return d.getTime();
}

/** Which day a moment was on, seen from now: today (or later), yesterday, or an earlier day. */
export function dayFrom(ms: number, now = Date.now()): "today" | "yesterday" | "earlier" {
  const today = midnight(now);
  if (ms >= today) return "today";
  return ms >= addDays(today, -1) ? "yesterday" : "earlier";
}
