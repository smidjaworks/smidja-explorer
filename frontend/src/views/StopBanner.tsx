// What stops the background work until the owner deals with it (design
// board 28): a full data drive, a failed write, a worker that gave up. It
// sits at the foot of the open folder and has no close button.

import type { JSX } from "preact";
import * as exchange from "../exchange";
import * as jobs from "../jobs";
import { t } from "../i18n";
import * as boot from "../boot";
import { Banner } from "../ui";

/** The most serious stop, as a banner with its one way out; nothing when the work runs, or when the library is damaged, which has a banner over every tab. */
export function StopBanner(): JSX.Element | null {
  const stop = jobs.stop(boot.worker.value?.state);
  if (!stop || stop === "library_damaged") return null;
  return <div class="stop-banner">{bannerFor(stop)}</div>;
}

/** library.db is damaged (board 44): a banner over every tab, with no close button, while the app runs. */
export function DamagedBanner(): JSX.Element | null {
  if (jobs.stop(boot.worker.value?.state) !== "library_damaged") return null;
  return (
    <div class="damaged-banner">
      <Banner
        tone="danger"
        title={t("stop.library_damaged.title")}
        action={t("stop.library_damaged.export")}
        primary
        onAction={() => void exchange.beginExport()}
      >
        {t("stop.library_damaged.exportText")}
      </Banner>
    </div>
  );
}

/** The banner of what stopped the work: the worker, or another cause. */
function bannerFor(stop: jobs.Stop): JSX.Element {
  if (stop === "worker") {
    return (
      <Banner tone="danger" action={t("stop.restart")} primary onAction={() => void jobs.restartWorker()}>
        {stopAdvice(stop)}
      </Banner>
    );
  }
  return (
    <Banner
      tone="danger"
      title={t(`stop.${stop}.title`)}
      action={t("stop.tryAgain")}
      onAction={() => void jobs.tryAgain()}
    >
      {stopAdvice(stop)}
    </Banner>
  );
}

/** What a stop means and what to do, as the banner and the queue say it. */
export function stopAdvice(stop: jobs.Stop): string {
  if (stop === "worker") return t("stop.worker.text");
  if (stop === "library_damaged") return t("stop.library_damaged.text");
  return stop === "disk_full" ? fullText() : t("stop.write_failed.text");
}

/** Names the drive to free, when the app knows it. */
function fullText(): string {
  const drive = boot.info.value?.dataDrive;
  return drive ? t("stop.disk_full.text", { drive }) : t("stop.disk_full.textNoDrive");
}
