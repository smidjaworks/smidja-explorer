// The thumbnail settings in Settings › Thumbnails (design board 7, 176): the size
// and the quality, the switch for playing animations on the tiles (board
// 150), how far the refill is after one changed (ADR 0026), and
// the clean-up of the thumbnails of files the library no longer has (ADR
// 0031). The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import * as anim from "../animations";
import type { JobStatus } from "../api";
import * as tidy from "../cleanup";
import { formatDate, formatSize, t } from "../i18n";
import { thumbnails } from "../jobs";
import * as set from "../settings";
import { Button, Dialog, Progress, SegmentedControl, SettingRow, Status, Switch } from "../ui";
import * as videos from "../videos";
import { segments } from "./segments";

/** A size and quality chosen, waiting for the answer to the question: a change remakes every thumbnail. */
interface Remake {
  size: number;
  quality: number;
}

export interface RemakeQuestionProps {
  remake: Remake | null;
  onDone: () => void;
}

/** The question before every thumbnail is made again; nothing changes until it is answered yes. */
function RemakeQuestion({ remake, onDone }: RemakeQuestionProps): JSX.Element | null {
  if (!remake) return null;
  const yes = (): void => {
    void set.setThumbs(remake.size, remake.quality);
    onDone();
  };
  return (
    <Dialog
      title={t("settings.thumbs.ask.title")}
      confirm={t("settings.thumbs.ask.confirm")}
      cancel={t("settings.thumbs.ask.cancel")}
      onConfirm={yes}
      onCancel={onDone}
    >
      <p>{t("settings.thumbs.ask.body")}</p>
    </Dialog>
  );
}

/** The size and quality of the thumbnails, asked about first since a change remakes all of them, and the refill while one runs. */
export function ThumbSettings(): JSX.Element {
  const jobs = thumbnails.value;
  const [remake, setRemake] = useState<Remake | null>(null);
  const ask = (size: number, quality: number): void => {
    if (size !== set.thumbSize() || quality !== set.thumbQuality()) setRemake({ size, quality });
  };
  return (
    <>
      <RemakeQuestion remake={remake} onDone={() => setRemake(null)} />
      <SettingRow
        title={t("settings.thumbs.size")}
        hint={t("settings.thumbs.sizeHint")}
        control={
          <SegmentedControl<set.ThumbSizeChoice>
            aria-label={t("settings.thumbs.size")}
            options={set.thumbSizes.map((value) => ({ value, label: t("settings.thumbs.px", { size: value }) }))}
            value={set.thumbSizeChoice()}
            onChange={(next) => ask(Number(next), set.thumbQuality())}
          />
        }
      />
      <SettingRow
        title={t("settings.thumbs.quality")}
        hint={t("settings.thumbs.qualityHint")}
        control={
          <SegmentedControl<set.ThumbQualityChoice>
            aria-label={t("settings.thumbs.quality")}
            options={segments(set.thumbQualities, "settings.thumbs.quality")}
            value={set.thumbQualityChoice()}
            onChange={(next) => ask(set.thumbSize(), Number(next))}
          />
        }
      />
      <p class="hint">{t("settings.thumbs.large")}</p>
      <VideoSupportRow />
      <SettingRow
        title={t("settings.animations.play")}
        hint={t("settings.animations.hint")}
        controlId="thumbs-animations"
        control={<Switch checked={anim.playSetting()} onChange={(on) => void anim.setPlaySetting(on)} />}
      />
      <PlayVideosRow />
      {jobs?.refill ? <Refill jobs={jobs} /> : null}
      <Cleanup />
    </>
  );
}

/** Whether a video plays a short preview on its tile (board 253); nothing to choose while no ffmpeg can make one. */
function PlayVideosRow(): JSX.Element {
  const none = videos.support.value?.source === "none";
  return (
    <SettingRow
      title={t("settings.videos.play")}
      hint={t(none ? "settings.videos.needs" : "settings.videos.hint")}
      controlId="thumbs-videos"
      control={
        <Switch
          checked={anim.playVideosSetting()}
          disabled={none}
          onChange={(on) => void anim.setPlayVideosSetting(on)}
        />
      }
    />
  );
}

/** The ffmpeg the videos get their pictures from (board 255): the one on this computer, or that there is none. */
function VideoSupportRow(): JSX.Element {
  const now = videos.support.value;
  const found = now?.source === "path";
  return (
    <SettingRow title={t("settings.video.title")} hint={t("settings.video.hint")}>
      {now === null || now.source === "looking" ? null : (
        <Status tone={found ? "ok" : "idle"} detail={found ? now.version : t("settings.video.none.detail")}>
          {t(found ? "settings.video.path" : "settings.video.none")}
        </Status>
      )}
    </SettingRow>
  );
}

/** How often the thumbnails are cleaned up, what the last run did, and the button that runs one now. */
function Cleanup(): JSX.Element {
  useEffect(() => tidy.watch(), []);
  const status = tidy.cleanup.value;
  return (
    <>
      <SettingRow
        title={t("settings.cleanup.label")}
        hint={t("settings.cleanup.hint")}
        control={
          <SegmentedControl<set.CleanupChoice>
            aria-label={t("settings.cleanup.label")}
            options={segments(set.cleanupIntervals, "settings.cleanup.every")}
            value={set.cleanupChoice()}
            onChange={(next) => void set.setThumbCleanup(next)}
          />
        }
      />
      <div class="settings__row settings__row--plain">
        <span class="settings__line hint">{cleanupText(tidy.line(status))}</span>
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
