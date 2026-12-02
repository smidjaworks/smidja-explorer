// The four facts under the summary strip's heading (board 61, rule 7):
// light work, the models, the kinds paused by you, and your override, each
// read from BackgroundState and said in one status style. The only markup
// written here is layout.

import type { JSX } from "preact";
import * as api from "../api";
import { holdWhy, pastWhy, stopWhy } from "../holds";
import { formatList, formatTime, t } from "../i18n";
import * as jobs from "../jobs";
import * as lines from "../queuelines";
import * as s from "../state";
import { Heading, Status, type IconName, type Tone } from "../ui";
import { cardName, sinceText } from "./linesText";

/** One fact: its state in a word or two, its tone and icon, and a few words after. */
export interface Fact {
  tone: Tone;
  icon?: IconName;
  state: string;
  detail: string;
}

const until = (ms: number): string => t("facts.until", { time: formatTime(ms) });

/** Light work: running, held by the machine, paused by you, or stopped. */
export function lightFact(): Fact {
  const bg = jobs.background.value;
  const stop = jobs.stop(s.worker.value?.state);
  if (stop && stop !== "worker")
    return { tone: "danger", icon: "alert", state: t("facts.stopped"), detail: stopWhy(stop) };
  if (bg?.override === api.OVERRIDE_PAUSE)
    return { tone: "warn", icon: "pause", state: t("facts.paused"), detail: until(bg.untilMs) };
  if (bg?.reason === api.REASON_USER_PAUSE)
    return { tone: "warn", icon: "pause", state: t("facts.paused"), detail: t("facts.byYou") };
  const hold = bg?.light === "paused" ? (jobs.heavyHold(bg.reason)?.hold ?? null) : null;
  if (hold) return { tone: "warn", state: t("facts.held"), detail: holdWhy(hold) };
  return { tone: "ok", state: t("facts.running"), detail: t("facts.light.detail") };
}

/** When the models were first held: the earliest since of their held cards; "" for not known. */
function modelsSince(): string {
  const held = lines.lines.value.filter((l) => l.kind === "describe" && l.sinceMs > 0).map((l) => l.sinceMs);
  return held.length > 0 ? sinceText(Math.min(...held)) : "";
}

/** The models: running now, held and why since when, paused by you, at work or up to date. */
export function modelsFact(): Fact {
  const bg = jobs.background.value;
  if (jobs.stop(s.worker.value?.state) === "worker")
    return { tone: "danger", icon: "alert", state: t("facts.stopped"), detail: stopWhy("worker") };
  const held = jobs.heavyHold(bg?.heavyReason);
  if (held) {
    const why = holdWhy(held.hold, held.program);
    const since = modelsSince();
    return { tone: "warn", state: t("facts.held"), detail: since ? t("facts.since", { why, since }) : why };
  }
  if (lines.modelsPaused()) return { tone: "warn", icon: "pause", state: t("facts.paused"), detail: t("facts.byYou") };
  if (jobs.runningNow() && bg) return { tone: "ok", state: t("facts.runningNow"), detail: until(bg.untilMs) };
  const working = lines.lines.value.some((l) => l.kind === "describe" && l.state === "working");
  return working
    ? { tone: "ok", state: t("facts.running"), detail: t("facts.models.detail") }
    : { tone: "idle", state: t("facts.upToDate"), detail: t("facts.models.detail") };
}

/** The kinds paused by you: all work, how many kinds and which, or none. */
export function pausedFact(): Fact {
  const bg = jobs.background.value;
  if (bg?.override === api.OVERRIDE_PAUSE)
    return { tone: "warn", icon: "pause", state: t("facts.allWork"), detail: until(bg.untilMs) };
  if (bg?.reason === api.REASON_USER_PAUSE)
    return { tone: "warn", icon: "pause", state: t("facts.allWork"), detail: t("facts.untilResumed") };
  const kinds = lines.pausedLines();
  if (kinds.length === 0) return { tone: "idle", state: t("facts.none"), detail: t("facts.paused.none") };
  const names = formatList(kinds.map(cardName));
  return { tone: "warn", icon: "pause", state: t("facts.kinds", { count: kinds.length }), detail: names };
}

/** What your override runs past, named by the hold Go says it overrides now: "Run now, past the hold: a full-screen program is in front". */
function pastState(bg: api.BackgroundState): string {
  const why = pastWhy(bg.overriddenReason);
  const run = jobs.runningNow();
  if (why) return run ? t("facts.override.runNowPast", { why }) : t("facts.override.resumedPast", { why });
  if (bg.overrideHolds) return run ? t("facts.override.runNowHolds") : t("facts.override.resumedHolds");
  return t("work.runNow");
}

/** Your override: Run now, the work run past the battery and a full-screen program (with Run now or after Resume now), each naming the hold it runs past, Pause all, or none. */
export function overrideFact(): Fact {
  const bg = jobs.background.value;
  if (jobs.overriding() && bg) return { tone: "warn", icon: "alert", state: pastState(bg), detail: until(bg.untilMs) };
  if (jobs.runningNow() && bg) return { tone: "ok", state: pastState(bg), detail: until(bg.untilMs) };
  if (bg?.override === api.OVERRIDE_PAUSE)
    return { tone: "warn", icon: "pause", state: t("work.pauseAll"), detail: until(bg.untilMs) };
  return { tone: "idle", state: t("facts.none"), detail: t("facts.override.none") };
}

/** The facts in the board's order, with their labels. */
const FACTS = [
  { key: "light", of: lightFact },
  { key: "models", of: modelsFact },
  { key: "paused", of: pausedFact },
  { key: "override", of: overrideFact },
] as const;

/** The four facts, side by side. */
export function QueueFacts(): JSX.Element {
  return (
    <div class="queue__facts-row">
      {FACTS.map(({ key, of }) => (
        <FactBox key={key} label={t(`facts.label.${key}`)} fact={of()} />
      ))}
    </div>
  );
}

export interface FactBoxProps {
  label: string;
  fact: Fact;
}

/** One fact: its label as a level 3 heading, its state as a Status. */
function FactBox({ label, fact }: FactBoxProps): JSX.Element {
  return (
    <div class="queue__fact">
      <Heading level={3} flush title={label} />
      <Status tone={fact.tone} {...(fact.icon ? { icon: fact.icon } : {})} detail={fact.detail}>
        {fact.state}
      </Status>
    </div>
  );
}
