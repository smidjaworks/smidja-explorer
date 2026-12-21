// Video support in Settings › Thumbnails (board 255): the ffmpeg the videos
// get their pictures from, and the download of the app's own.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { VideoDownload } from "../api";
import { formatSize, t } from "../i18n";
import { allowDelete } from "../settings";
import { Button, Dialog, Progress, SettingRow, Status } from "../ui";
import * as own from "../videopack";
import { support } from "../videos";

/** The ffmpeg in use and what can be done about it; the questions before the download and before removing it. */
export function VideoSupportRow(): JSX.Element {
  useEffect(() => own.watch(), []);
  const pack = own.pack.value;
  return (
    <>
      <SettingRow
        title={t("settings.video.title")}
        hint={t("settings.video.hint")}
        control={<PackButton pack={pack} />}
      >
        <PackStatus pack={pack} />
      </SettingRow>
      {pack ? <PackQuestion pack={pack} /> : null}
    </>
  );
}

export interface PackPartProps {
  /** The download; null until it is known. */
  pack: VideoDownload | null;
}

/** The one button of the row, by where the download is. */
function PackButton({ pack }: PackPartProps): JSX.Element | null {
  if (!pack) return null;
  switch (own.stage(pack)) {
    case "unavailable":
      return null;
    case "offered":
      return <OfferButton />;
    case "queued":
    case "loading":
      return (
        <Button size="sm" onClick={() => void own.cancel()}>
          {t("settings.video.cancel")}
        </Button>
      );
    case "ready":
      return (
        <Button size="sm" onClick={() => (own.asking.value = "remove")}>
          {t("settings.video.remove")}
        </Button>
      );
    default:
      return (
        <Button size="sm" onClick={() => void own.again(pack)}>
          {t("settings.video.again")}
        </Button>
      );
  }
}

/** Download, quiet when an ffmpeg of this computer serves already. */
function OfferButton(): JSX.Element {
  const found = support.value?.source === "path";
  return (
    <Button size="sm" variant={found ? "plain" : "quiet"} onClick={() => (own.asking.value = "download")}>
      {t(found ? "settings.video.downloadOurs" : "settings.video.download")}
    </Button>
  );
}

/** What the row says: how the download goes or why it does not, else the ffmpeg in use. */
function PackStatus({ pack }: PackPartProps): JSX.Element | null {
  if (!pack) return <InUse pack={pack} />;
  switch (own.stage(pack)) {
    case "queued":
      return <Status tone="idle">{t("settings.video.queued")}</Status>;
    case "loading":
      return <Loading pack={pack} />;
    case "stopped":
      return (
        <Status tone="warn" {...stoppedWhy(pack.detail)}>
          {t("settings.video.stopped")}
        </Status>
      );
    case "damaged":
      return <Status tone="danger">{t("settings.video.damaged")}</Status>;
    case "changed":
      return (
        <Status tone="danger" detail={t("settings.video.changed.detail", { file: own.detailFile(pack.detail) })}>
          {t("settings.video.changed")}
        </Status>
      );
    case "inTheWay":
      return (
        <Status tone="danger" detail={own.detailFile(pack.detail)}>
          {t("settings.video.inTheWay")}
        </Status>
      );
    default:
      return <InUse pack={pack} />;
  }
}

/** Why a download stopped, where that is known. */
function stoppedWhy(detail: string): { detail?: string } {
  if (detail === "network" || detail === "disk_full" || detail === "folder") {
    return { detail: t(`settings.video.stopped.${detail}`) };
  }
  return {};
}

export interface LoadingProps {
  pack: VideoDownload;
}

/** How far the download is, and where it comes from. */
function Loading({ pack }: LoadingProps): JSX.Element {
  const done = formatSize(pack.done);
  const total = formatSize(pack.total);
  return (
    <>
      <Status tone="idle" detail={t("settings.video.loading.detail", { host: new URL(pack.page).host })}>
        {t("settings.video.loading")}
      </Status>
      <Progress value={pack.done} max={pack.total} label={t("settings.video.loading.progress", { done, total })} />
    </>
  );
}

/** The ffmpeg the videos are read with: the downloaded one, this computer's, or none; nothing while it is looked for. */
function InUse({ pack }: PackPartProps): JSX.Element | null {
  const now = support.value;
  if (now === null || now.source === "looking") return null;
  if (now.source === "none") {
    return (
      <Status tone="idle" detail={t("settings.video.none.detail")}>
        {t("settings.video.none")}
      </Status>
    );
  }
  const ours = now.source === "pack";
  const size = formatSize(pack?.diskBytes ?? 0);
  return (
    <Status tone="ok" detail={ours ? t("settings.video.pack.detail", { version: now.version, size }) : now.version}>
      {t(ours ? "settings.video.pack" : "settings.video.path")}
    </Status>
  );
}

export interface PackQuestionProps {
  pack: VideoDownload;
}

/** The question open: before the download, or before removing it. */
function PackQuestion({ pack }: PackQuestionProps): JSX.Element | null {
  if (own.asking.value === "download") return <DownloadQuestion pack={pack} />;
  return own.asking.value === "remove" ? <RemoveQuestion pack={pack} /> : null;
}

const close = (): void => void (own.asking.value = "");

/** What is downloaded, from where and under which licence. */
function DownloadQuestion({ pack }: PackQuestionProps): JSX.Element {
  return (
    <Dialog
      title={t("settings.video.ask.title")}
      confirm={t("settings.video.ask.confirm")}
      cancel={t("settings.video.cancel")}
      onConfirm={() => void own.confirm()}
      onCancel={close}
    >
      {t("settings.video.ask.body", {
        size: formatSize(pack.sizeBytes),
        disk: formatSize(pack.diskBytes),
        page: pack.page.replace("https://", ""),
      })}
    </Dialog>
  );
}

/** What removing it means, and where its files go: to the recycle bin while deleting is allowed, else nowhere, as a model's. */
function RemoveQuestion({ pack }: PackQuestionProps): JSX.Element {
  const bin = allowDelete();
  return (
    <Dialog
      title={t("settings.video.drop.title")}
      confirm={t(bin ? "settings.video.drop.confirm" : "models.removeAsk.fromList")}
      cancel={t("settings.video.cancel")}
      onConfirm={() => void own.confirm()}
      onCancel={close}
    >
      <span class="models__dialog">
        <span>{t("settings.video.drop.body")}</span>
        <span>
          {bin ? t("models.removeAsk.bin", { size: formatSize(pack.diskBytes) }) : t("models.removeAsk.byHand")}
        </span>
        {bin ? null : <span class="ap-mono">{pack.dir}</span>}
      </span>
    </Dialog>
  );
}
