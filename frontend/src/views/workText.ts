// What the pill, the queue and the settings write about the models' work
// (boards 6 and 7): a time left, the work of each role, an hour of the day.
// Why they are held is in holds.ts. Go sends codes; every sentence is in the
// catalogue.

import * as bg from "../bgrules";
import { formatTime, t } from "../i18n";
import type { Role } from "../modelwork";

/** A time left in minutes: "52 min", "1 h 52 min". */
export function leftText(minutes: number): string {
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  if (hours === 0) return t("work.minutes", { count: rest });
  return rest === 0 ? t("work.hours", { count: hours }) : t("work.hoursMinutes", { hours, minutes: rest });
}

/** An hour of the day in the owner's language: "01:00". */
export const hourText = (hour: number): string => formatTime(bg.hourMs(hour));

/** The work of a role, as the backlog names it: "Image similarity", "Tags", "Photo tags". */
export const roleWork = (role: Role): string => t(`work.role.${role}`);

/** A role's work with its count, for the pill: "Tags 31,960 of 150,000". */
export const roleCount = (role: Role, done: number, total: number): string => t(`work.count.${role}`, { done, total });

/** About how long something takes, in words (board 91, rule 3): under a minute, about N minutes, about H hours M minutes; never seconds. */
export function aboutText(seconds: number): string {
  const minutes = Math.round(seconds / 60);
  if (minutes < 1) return t("time.about.under");
  if (minutes < 60) return t("time.about.minutes", { count: minutes });
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  if (rest === 0) return t("time.about.hours", { count: hours });
  return t("time.about.hoursMinutes", {
    hours: t("time.about.hoursPart", { count: hours }),
    minutes: t("time.about.minutesPart", { count: rest }),
  });
}
