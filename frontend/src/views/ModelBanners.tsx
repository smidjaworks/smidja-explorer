// What Settings › Models says about what is missing or
// moving (boards 45 and 46): why the model features are off, a models
// folder that is not there or can't be written, a folder that cannot take
// the models (board 160), a move under way, refused
// or done with old copies left, and the question before a move.

import type { JSX } from "preact";
import type { Features } from "../api";
import { errorText, formatList, formatSize, t } from "../i18n";
import { featureLook } from "../gpupack";
import { usedBytes } from "../modelrows";
import * as models from "../models";
import * as folder from "../modelsfolder";
import { allowDelete } from "../settings";
import { Banner, Dialog } from "../ui";
import { RefusedBanner } from "./RefusedBanner";

export interface FeatureBannerProps {
  features: Features;
}

/** Why the model features are off, when a card is there (board 46); nothing while they are on. */
export function FeatureBanner({ features }: FeatureBannerProps): JSX.Element | null {
  const again = { action: t("models.off.checkAgain"), onAction: () => void models.load() };
  switch (featureLook(features)) {
    case "driverOld":
      return (
        <Banner tone="warn" title={t("models.off.driver.title")} {...again}>
          {t("models.off.driver.body", { driver: features.driver })}
        </Banner>
      );
    case "cardOld":
      return (
        <Banner tone="warn" title={t("models.off.card.title")}>
          {t("models.off.card.body", { card: features.card })}
        </Banner>
      );
    case "vcRuntime":
      return (
        <Banner tone="warn" title={t("models.off.title")} {...again}>
          {t("models.off.vc.body", { files: formatList(features.vcMissing) })}
        </Banner>
      );
    default:
      return null;
  }
}

/** A models folder that is not there, can't be written, or was never chosen (board 45). */
export function FolderBanner(): JSX.Element | null {
  const f = models.state.value?.folder;
  if (!f || f.state === "") return null;
  const choose = { action: t("models.folder.choose"), onAction: () => void folder.choose(t("models.folder.pick")) };
  if (f.state === "missing") {
    return (
      <Banner tone="warn" title={t("models.folder.missing.title")} {...choose}>
        {t("models.folder.missing.body", { path: f.path })}
      </Banner>
    );
  }
  if (f.state === "read_only") {
    return (
      <Banner tone="warn" title={t("models.folder.readOnly.title")} {...choose}>
        {t("models.folder.readOnly.body", { path: f.path })}
      </Banner>
    );
  }
  return (
    <Banner tone="warn" title={t("models.folder.choose.title")} {...choose}>
      {t("models.folder.choose.body")}
    </Banner>
  );
}

/** The way on from a refused move (board 45): the log when a file could not be copied, else another folder. */
function refusedAction(): { action: string; onAction: () => void } {
  if (folder.failedCopy()) return { action: t("action.openLogFolder"), onAction: () => void folder.showLog() };
  return { action: t("models.move.chooseAnother"), onAction: () => void folder.chooseAnother(t("models.folder.pick")) };
}

/** A folder that cannot take the models, a move under way, a move refused, and the old copies a move left. */
export function FolderNotes(): JSX.Element {
  const moving = folder.move.value?.moving ? folder.move.value : null;
  const refused = folder.refused.value;
  const left = folder.left.value;
  return (
    <>
      <RefusedBanner title={t("models.move.cannot")} error={folder.cannot.value} onDismiss={folder.dismissCannot} />
      {moving ? (
        <Banner title={t("models.move.moving.title", { path: moving.to })}>{t("models.move.moving.body")}</Banner>
      ) : null}
      {refused ? (
        <Banner tone="danger" title={t("models.move.refused")} {...refusedAction()}>
          {errorText(refused)}
        </Banner>
      ) : null}
      {left ? (
        <Banner
          title={t("models.move.left.title", { path: left.from })}
          action={t("models.move.left.hide")}
          onAction={folder.hideLeft}
        >
          {t("models.move.left.body", { count: left.files.length })}
        </Banner>
      ) : null}
    </>
  );
}

/** The question before a move: one rename on the same drive, or a copy checked file by file to another. */
export function MoveDialog(): JSX.Element | null {
  const m = folder.move.value;
  if (!m || m.moving) return null;
  const size = formatSize(usedBytes(models.list()));
  return (
    <Dialog
      title={t("models.move.title", { path: m.to })}
      confirm={m.sameDrive ? t("models.move.rename") : t("models.move.copy")}
      cancel={t("models.ask.cancel")}
      onConfirm={() => void folder.confirm()}
      onCancel={folder.cancel}
    >
      {m.sameDrive ? (
        t("models.move.sameDrive")
      ) : (
        <span class="models__dialog">
          <span>{t("models.move.otherDrive", { size, drive: folder.driveOf(m.to) || m.to })}</span>
          <span>{allowDelete() ? t("models.move.oldToBin") : t("models.move.oldKept")}</span>
        </span>
      )}
    </Dialog>
  );
}
