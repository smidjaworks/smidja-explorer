// The thumbnail settings in "Data and thumbnails" (design board 7): the size
// and the quality, and how far the refill is after one changed (ADR 0026).
// The only markup written here is layout.

import type { JSX } from "preact";
import type { JobStatus } from "../api";
import { t } from "../i18n";
import { thumbnails } from "../jobs";
import * as set from "../settings";
import { Progress, SegmentedControl } from "../ui";

/** The size and quality of the thumbnails, and the refill while one runs. */
export function ThumbSettings(): JSX.Element {
  const jobs = thumbnails.value;
  return (
    <>
      <div class="settings__row settings__row--plain">
        <span class="settings__label">
          {t("settings.thumbs.size")} <span class="hint">{t("settings.thumbs.sizeHint")}</span>
        </span>
        <SegmentedControl<set.ThumbSizeChoice>
          aria-label={t("settings.thumbs.size")}
          options={set.thumbSizes.map((value) => ({ value, label: t("settings.thumbs.px", { size: value }) }))}
          value={set.thumbSizeChoice()}
          onChange={(next) => void set.setThumbs(Number(next), set.thumbQuality())}
        />
      </div>
      <div class="settings__row settings__row--plain">
        <span class="settings__label">
          {t("settings.thumbs.quality")} <span class="hint">{t("settings.thumbs.qualityHint")}</span>
        </span>
        <SegmentedControl<set.ThumbQualityChoice>
          aria-label={t("settings.thumbs.quality")}
          options={set.thumbQualities.map((value) => ({ value, label: t(`settings.thumbs.quality.${value}`) }))}
          value={set.thumbQualityChoice()}
          onChange={(next) => void set.setThumbs(set.thumbSize(), Number(next))}
        />
      </div>
      <p class="hint">{t("settings.thumbs.large")}</p>
      {jobs?.refill ? <Refill jobs={jobs} /> : null}
    </>
  );
}

export interface RefillProps {
  jobs: JobStatus;
}

/** How far the thumbnails are made again after the settings changed. */
function Refill({ jobs }: RefillProps): JSX.Element {
  const total = jobs.done + jobs.pending + jobs.running;
  const key = jobs.paused ? "settings.thumbs.refillPaused" : "settings.thumbs.refill";
  return (
    <>
      <Progress
        value={jobs.done}
        max={total}
        tone={jobs.paused ? "warn" : "accent"}
        label={t(key, { done: jobs.done, total })}
      />
      <p class="hint">{t("settings.thumbs.refillHint")}</p>
    </>
  );
}
