// The thumbnail settings in "Data and thumbnails" (design board 7): the size
// and the quality, the switch for playing animations on the tiles (board
// 150), how far the refill is after one changed (ADR 0026), and
// the clean-up of the thumbnails of files the library no longer has (ADR
// 0031). The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import * as anim from "../animations";
import type { JobStatus } from "../api";
import * as tidy from "../cleanup";
import { formatDate, formatSize, t } from "../i18n";
import { thumbnails } from "../jobs";
import * as set from "../settings";
import { Button, Progress, SegmentedControl, Switch } from "../ui";
import { segments } from "./segments";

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
          options={segments(set.thumbQualities, "settings.thumbs.quality")}
          value={set.thumbQualityChoice()}
          onChange={(next) => void set.setThumbs(set.thumbSize(), Number(next))}
        />
      </div>
      <p class="hint">{t("settings.thumbs.large")}</p>
      <Switch
        label={t("settings.animations.play")}
        checked={anim.playSetting()}
        onChange={(on) => void anim.setPlaySetting(on)}
      />
      <p class="hint">{t("settings.animations.hint")}</p>
      {jobs?.refill ? <Refill jobs={jobs} /> : null}
      <Cleanup />
    </>
  );
}

/** How often the thumbnails are cleaned up, what the last run did, and the button that runs one now. */
function Cleanup(): JSX.Element {
  useEffect(() => tidy.watch(), []);
  const status = tidy.cleanup.value;
  return (
    <>
      <div class="settings__row settings__row--plain">
        <span class="settings__label">
          {t("settings.cleanup.label")} <span class="hint">{t("settings.cleanup.hint")}</span>
        </span>
        <SegmentedControl<set.CleanupChoice>
          aria-label={t("settings.cleanup.label")}
          options={segments(set.cleanupIntervals, "settings.cleanup.every")}
          value={set.cleanupChoice()}
          onChange={(next) => void set.setThumbCleanup(next)}
        />
      </div>
      <div class="settings__row settings__row--plain">
        <span class="settings__label hint">{cleanupText(tidy.line(status))}</span>
        <Button variant="quiet" size="sm" disabled={status?.running ?? false} onClick={() => void tidy.cleanUpNow()}>
          {t("settings.cleanup.now")}
        </Button>
      </div>
    </>
  );
}

/** The sentence for the line beside the button. */
function cleanupText(line: tidy.CleanupLine): string {
  if (line.kind === "running") return t("settings.cleanup.running");
  if (line.kind === "never") return t("settings.cleanup.never");
  return t("settings.cleanup.last", { date: formatDate(line.at), count: line.files, size: formatSize(line.bytes) });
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
