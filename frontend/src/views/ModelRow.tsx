// One model in a role on the Models tab (board 9): its name and sizes, its
// state in words, a bar while it downloads or is checked, pause and resume,
// its one button, and under it what failed or what it waits for, its
// licence, and Remove or "Compare taggers" where they apply.

import type { JSX } from "preact";
import type { Model } from "../api";
import { formatList, t } from "../i18n";
import * as ask from "../licenceask";
import { run } from "../modelactions";
import { actionOf, lookOf, percentOf, removable, stateOf, TAGGER, type Look } from "../modelrows";
import * as models from "../models";
import { openCompare } from "../tabs";
import { Button, DownloadRow } from "../ui";
import { actionText, bodyText, progressText, sizeText, spdxText, statusText } from "./modelText";

export interface ModelRowProps {
  model: Model;
  /** The role it is listed under; null for the GPU pack. */
  role: string | null;
}

/** A model's row with its state, progress and button. */
export function ModelRow({ model, role }: ModelRowProps): JSX.Element {
  const look = lookOf(model, role, models.isWaiting(model.id));
  const action = actionOf(look, model);
  return (
    <DownloadRow
      name={model.name}
      detail={sizeText(model)}
      state={stateOf(look)}
      status={statusText(look)}
      value={percentOf(model)}
      progress={progressText(look, model, models.samples.value.get(model.id) ?? []) ?? ""}
      pauseLabel={t("models.action.pause")}
      onPause={() => void models.pause(model.id)}
      resumeLabel={t("models.action.resume")}
      onResume={() => void models.resume(model.id)}
      action={action ? actionText(action) : ""}
      primary={action === "download" && model.default}
      onAction={() => action && run(action, model, role ?? "", t("models.folder.pick"))}
    >
      <RowBody model={model} role={role} look={look} />
    </DownloadRow>
  );
}

export interface RowBodyProps extends ModelRowProps {
  look: Look;
}

/** Under the row: a sentence when there is one, then the licence and the row's plain buttons. */
function RowBody({ model, role, look }: RowBodyProps): JSX.Element {
  const sentence = bodyText(look, model, models.running()?.name ?? "");
  return (
    <span class="models__row-body">
      {model.default && look === "notInstalled" ? <span>{t("models.recommended")}</span> : null}
      {sentence ? <span>{sentence}</span> : null}
      <span class="models__row-links">
        <span class="ap-mono">{formatList(model.licences.map((l) => spdxText(l.spdx)))}</span>
        <Button size="xs" variant="plain" onClick={() => ask.read(model.id)}>
          {t("models.licence.read")}
        </Button>
        {removable(model) ? (
          <Button size="xs" variant="plain" onClick={() => models.askRemove(model.id)}>
            {t("models.remove")}
          </Button>
        ) : null}
        {role === TAGGER && look === "active" ? (
          <Button size="xs" variant="plain" onClick={openCompare}>
            {t("models.compare")}
          </Button>
        ) : null}
      </span>
    </span>
  );
}
