// Model work given a rest in the Queue (board 184): the warn Banner at the
// top with Start again as its only button, and the image engine's fact of
// when it ends and how long the next rest would be. The only markup written
// here is layout.

import type { JSX } from "preact";
import { formatDuration, formatTime, t } from "../i18n";
import * as jobs from "../jobs";
import * as rest from "../modelrest";
import { Banner, type PropertyItem } from "../ui";

/** The banner while model work rests: until when, why, what goes on; Start again lets the models load now. Nothing while it does not rest. */
export function RestBanner(): JSX.Element | null {
  const until = rest.restUntil();
  if (until === 0) return null;
  return (
    <Banner
      tone="warn"
      title={t("queue.rest.title", { time: formatTime(until) })}
      action={t("lines.startAgain")}
      primary
      onAction={() => void jobs.restartWorker()}
    >
      {t("queue.rest.text", { count: rest.STOPS })}
    </Banner>
  );
}

/** The image engine's fact of model work while it rests: until when, after how many stops, and the next rest; none while it does not. */
export function restFacts(): PropertyItem[] {
  const until = rest.restUntil();
  if (until === 0) return [];
  const next = formatDuration(rest.nextRest(), "left");
  return [
    {
      label: t("queue.worker.modelWork"),
      value: t("queue.worker.modelWork.resting", { time: formatTime(until), count: rest.STOPS, next }),
    },
  ];
}
