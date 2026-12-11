// One model in a role on Settings › Models (boards 9, 87 and 99): its
// name, the Recommended mark and its sizes, its state in words, a bar while
// it downloads or is checked, pause and resume, its one button; under it
// what failed or what it waits for, Remove or "Compare taggers" where they
// apply, the From line with the pages its files come from (board 217), and
// what the model is, its licence with its source, its page and the model
// card and "Where the files come from": shown while it is not installed, since
// they are what one reads before accepting, and folded into "About and
// licence" once it is (board 99, D4).

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import * as api from "../api";
import type { LicenceDTO, Model } from "../api";
import { heldText } from "../holds";
import { formatTime, t } from "../i18n";
import * as jobs from "../jobs";
import { openPage, run, webPage } from "../modelactions";
import { actionOf, installed, lookOf, percentOf, primaryOf, removable, stateOf, TAGGER, type Look } from "../modelrows";
import * as rest from "../modelrest";
import * as models from "../models";
import { modelsPaused } from "../queuelines";
import { openCompare } from "../tabs";
import { Button, DownloadRow, Heading, LicenceBlock, type DownloadState } from "../ui";
import { ModelFiles } from "./ModelFiles";
import { ModelFrom, PartFrom } from "./ModelSource";
import {
  aboutText,
  actionText,
  bodyText,
  noteText,
  partText,
  progressText,
  sizeText,
  spdxText,
  statusText,
  summaryText,
} from "./modelText";

export interface ModelRowProps {
  model: Model;
  /** The role it is listed under; null for the GPU pack. */
  role: string | null;
  /** On a purpose's raised Card: the row on the panel's ground (board 99). Default raised. */
  ground?: "raised" | "panel";
}

/** The looks of a model at work in a role, which waits while model work rests. */
const AT_WORK: readonly Look[] = ["active", "becomingActive"];

/** Why the models' work does not go on now, in the Queue's words for its model cards: held by the machine, or paused by you; null while it may run. */
function modelsHeld(): string | null {
  const bg = jobs.background.value;
  const held = jobs.heavyHold(bg?.heavyReason);
  if (held) return heldText(held.hold, held.program);
  const paused = modelsPaused() || bg?.reason === api.REASON_USER_PAUSE || bg?.override === api.OVERRIDE_PAUSE;
  return paused ? t("hold.paused") : null;
}

/** The row's state and its words, for a model at work in the Queue's words: Waiting, until when, for a model of the image engine while model work rests (board 184), Held and why, or Paused until you resume; else its look's. */
function rowState(look: Look, model: Model): { state: DownloadState; status: string } {
  if (model.kind !== "model" || !AT_WORK.includes(look))
    return { state: stateOf(look), status: statusText(look, model) };
  const until = rest.restUntil();
  if (until > 0 && !model.served)
    return { state: "waiting", status: t("models.status.resting", { time: formatTime(until) }) };
  const held = modelsHeld();
  return held ? { state: "waiting", status: held } : { state: stateOf(look), status: statusText(look, model) };
}

/** A model's row with its state, progress and button. */
export function ModelRow({ model, role, ground = "raised" }: ModelRowProps): JSX.Element {
  const look = lookOf(model, role);
  const action = actionOf(look, model);
  const { state, status } = rowState(look, model);
  return (
    <DownloadRow
      name={model.name}
      mark={model.default && model.kind === "model" ? t("models.recommended") : ""}
      detail={sizeText(model)}
      state={state}
      status={status}
      value={percentOf(model)}
      progress={progressText(look, model, models.samples.value.get(model.id) ?? []) ?? ""}
      pauseLabel={t("models.action.pause")}
      onPause={() => void models.pause(model.id)}
      resumeLabel={t("models.action.resume")}
      onResume={() => void models.resume(model.id)}
      action={action ? actionText(action) : ""}
      primary={primaryOf(action, model, role, models.list())}
      onAction={() => action && run(action, model, role ?? "", t("models.folder.pick"))}
      ground={ground}
    >
      <RowBody model={model} role={role} look={look} />
    </DownloadRow>
  );
}

export interface RowBodyProps extends ModelRowProps {
  look: Look;
}

/** Under the row: a sentence when there is one, its plain buttons, then what it is and its licence, folded once it is installed. */
function RowBody({ model, role, look }: RowBodyProps): JSX.Element {
  const sentence = bodyText(look, model, models.running()?.name ?? "");
  return (
    <span class="models__row-body">
      {sentence ? <span class={look === "filesInPlace" ? "models__lead" : undefined}>{sentence}</span> : null}
      <span class="models__row-more">
        <ModelFrom model={model} checked={model.state === "ready"} />
        <Buttons model={model} role={role} look={look} />
        {installed(model) ? <AboutFold model={model} /> : <About model={model} />}
      </span>
    </span>
  );
}

export interface AboutProps {
  model: Model;
}

/** What the model is, its licences and the files by hand. */
function About({ model }: AboutProps): JSX.Element {
  return (
    <>
      <span>{aboutText(model)}</span>
      {model.licences.map((l) => (
        <span key={l.part} class="models__part">
          {model.kind === "runtime" ? <PartFrom from={l.from} /> : null}
          <Licence model={model} licence={l} />
        </span>
      ))}
      <ModelFiles model={model} />
    </>
  );
}

/** "About and licence", folded at first, for a model installed: they were read before it was accepted. */
function AboutFold({ model }: AboutProps): JSX.Element {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Heading
        level={3}
        flush
        title={t("models.about.fold")}
        open={open}
        onToggle={setOpen}
        toggleLabel={t(open ? "models.about.fold.hide" : "models.about.fold.show")}
      />
      {open ? <About model={model} /> : null}
    </>
  );
}

/** Remove and "Compare taggers", where they apply. */
function Buttons({ model, role, look }: RowBodyProps): JSX.Element | null {
  const remove = removable(model);
  const compare = role === TAGGER && look === "active";
  if (!remove && !compare) return null;
  return (
    <span class="models__row-links">
      {remove ? (
        <Button size="xs" variant="plain" onClick={() => models.askRemove(model.id)}>
          {t("models.remove")}
        </Button>
      ) : null}
      {compare ? (
        <Button size="xs" variant="plain" onClick={openCompare}>
          {t("models.compare")}
        </Button>
      ) : null}
    </span>
  );
}

export interface LicenceProps {
  model: Model;
  licence: LicenceDTO;
}

/** One licence, plain inside the row: Licence opens its page, the model card the model's (a part of the pack, where it comes from). */
function Licence({ model, licence }: LicenceProps): JSX.Element {
  const pack = model.kind === "runtime";
  const card = pack ? licence.cardUrl : model.homepage;
  return (
    <LicenceBlock
      plain
      {...(pack ? { name: partText(model, licence.part) } : {})}
      licence={spdxText(licence.spdx)}
      summary={summaryText(licence.summary)}
      source={licence.source}
      note={noteText(licence.note)}
      readLabel={webPage(licence.licenceUrl) ? t("models.licence.short") : ""}
      onRead={() => void openPage(licence.licenceUrl)}
      cardLabel={webPage(card) ? t(pack ? "models.licence.page" : "models.licence.card") : ""}
      onCard={() => void openPage(card)}
    />
  );
}
