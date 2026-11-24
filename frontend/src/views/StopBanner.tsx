// What stops the background work until the owner deals with it (design
// board 28): a full data drive, a failed write, a worker that gave up. It
// sits at the foot of the open folder and has no close button.

import type { JSX } from "preact";
import * as jobs from "../jobs";
import { t } from "../i18n";
import * as s from "../state";
import { Banner } from "../ui";

/** The most serious stop, as a banner with its one way out; nothing when the work runs. */
export function StopBanner(): JSX.Element | null {
  const stop = jobs.stop(s.worker.value?.state);
  if (!stop) return null;
  return <div class="stop-banner">{bannerFor(stop)}</div>;
}

function bannerFor(stop: jobs.Stop): JSX.Element {
  if (stop === "worker") {
    return (
      <Banner tone="danger" action={t("stop.restart")} primary onAction={() => void jobs.restartWorker()}>
        {stopText(stop)}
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
      {stopText(stop)}
    </Banner>
  );
}

/** What a stop means and what to do, as the banner and the queue say it. */
export function stopText(stop: jobs.Stop): string {
  if (stop === "worker") return t("stop.worker.text");
  return stop === "disk_full" ? fullText() : t("stop.write_failed.text");
}

/** Names the drive to free, when the app knows it. */
function fullText(): string {
  const drive = s.info.value?.dataDrive;
  return drive ? t("stop.disk_full.text", { drive }) : t("stop.disk_full.textNoDrive");
}
