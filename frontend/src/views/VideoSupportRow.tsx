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

/** The row's button, by where the download is; Update beside Remove while a newer one is offered. */
function PackButton({ pack }: PackPartProps): JSX.Element | null {
  if (!pack) return null;
  switch (own.stage(pack)) {
    case "unavailable":
      return null;
    case "offered":
      return <OfferButton />;
    case "queued":
    case "loading":
      return <CancelButton />;
    case "ready":
      return pack.update ? <UpdateButtons update={pack.update} /> : <RemoveButton />;
    default:
      return <AgainButton pack={pack} />;
  }
}

export interface UpdatePartProps {
  /** The newer one: offered, on its way or stopped. */
  update: VideoDownload;
}

/** What can be done about a newer one, the old one in use: got, given up, or tried again. */
function UpdateButtons({ update }: UpdatePartProps): JSX.Element {
  const stage = own.stage(update);
  if (stage === "queued" || stage === "loading") return <CancelButton />;
  return (
    <span class="settings__pair">
      {stage === "offered" ? (
        <>
          <Button size="sm" onClick={() => (own.asking.value = "update")}>
            {t("settings.video.update")}
          </Button>
          <RemoveButton />
        </>
      ) : (
        <>
          <AgainButton pack={update} />
          <CancelButton />
        </>
      )}
    </span>
  );
}

function CancelButton(): JSX.Element {
  return (
    <Button size="sm" onClick={() => void own.cancel()}>
      {t("settings.video.cancel")}
    </Button>
  );
}

function RemoveButton(): JSX.Element {
  return (
    <Button size="sm" onClick={() => (own.asking.value = "remove")}>
      {t("settings.video.remove")}
    </Button>
  );
}

function AgainButton({ pack }: PackQuestionProps): JSX.Element {
  return (
    <Button size="sm" onClick={() => void own.again(pack)}>
      {t("settings.video.again")}
    </Button>
  );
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

/** What the row says: how the download goes or why it does not, else the ffmpeg in use, and of a newer one the same under it. */
function PackStatus({ pack }: PackPartProps): JSX.Element | null {
  if (!pack) return <InUse pack={pack} />;
  return (
    <>
      <DownloadStatus pack={pack} otherwise={<InUse pack={pack} />} />
      {pack.update ? <DownloadStatus pack={pack.update} otherwise={<Offered update={pack.update} />} /> : null}
    </>
  );
}

/** That a newer one can be had, with its version and size. */
function Offered({ update }: UpdatePartProps): JSX.Element {
  const detail = t("settings.video.newer.detail", { version: update.version, size: formatSize(update.sizeBytes) });
  return (
    <Status tone="idle" detail={detail}>
      {t("settings.video.newer")}
    </Status>
  );
}

export interface DownloadStatusProps {
  pack: VideoDownload;
  /** What to say while nothing is on its way and nothing went wrong. */
  otherwise: JSX.Element;
}

/** How a download goes, or why it does not. */
function DownloadStatus({ pack, otherwise }: DownloadStatusProps): JSX.Element {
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
      return otherwise;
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

/** The question open: before the download, before the update, or before removing it. */
function PackQuestion({ pack }: PackQuestionProps): JSX.Element | null {
  if (own.asking.value === "update" && pack.update) return <UpdateQuestion pack={pack} update={pack.update} />;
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

export interface UpdateQuestionProps extends PackQuestionProps, UpdatePartProps {}

/** What is downloaded, that the one in use serves until then, and where its files go. */
function UpdateQuestion({ pack, update }: UpdateQuestionProps): JSX.Element {
  const size = formatSize(pack.diskBytes);
  return (
    <Dialog
      title={t("settings.video.renew.title")}
      confirm={t("settings.video.renew.confirm")}
      cancel={t("settings.video.cancel")}
      onConfirm={() => void own.confirm()}
      onCancel={close}
    >
      <span class="models__dialog">
        <span>
          {t("settings.video.renew.body", {
            version: update.version,
            size: formatSize(update.sizeBytes),
            page: update.page.replace("https://", ""),
          })}
        </span>
        <span>{t(allowDelete() ? "settings.video.renew.bin" : "settings.video.renew.byHand", { size })}</span>
        {allowDelete() ? null : <span class="ap-mono">{pack.dir}</span>}
      </span>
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
