// Settings › Tags › Tags with a description (boards 93, 162): the
// whole-library switch, off at first. Its line says what it does and the
// time for the library at today's pace; greyed with why and one button
// without a description model, image similarity or a described tag; on,
// how far, with the way to the Queue. Under it, what the tags from
// descriptions are scored by (board 134). The only markup written here is
// layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import * as api from "../api";
import * as captionfit from "../captionfit";
import { t } from "../i18n";
import * as suggesting from "../suggesting";
import { openModels, openQueue, openTags } from "../tabs";
import { Button, Heading, PropertyList, Switch } from "../ui";
import { aboutText } from "./workText";

/** The heading, the switch and its line. */
export function LibraryChecks(): JSX.Element {
  useEffect(() => void Promise.all([suggesting.readLibrary(), captionfit.read()]), []);
  const lib = suggesting.library.value;
  const refusal = lib ? refusalOf(lib.reason) : null;
  return (
    <>
      <Heading level={3} title={t("settings.tagMatch.heading")} />
      <div class="tagcheck tagcheck--column">
        <Switch
          label={t("settings.tagMatch.switch")}
          checked={lib?.on === true}
          disabled={!lib || refusal !== null}
          onChange={(on) => void suggesting.setLibrary(on)}
        />
        {lib ? (
          <LibraryLine library={lib} refusal={refusal} />
        ) : (
          <span class="hint">{t("settings.tagMatch.reading")}</span>
        )}
        <Calibration />
      </div>
    </>
  );
}

/** What the tags from descriptions are scored by, one row of a PropertyList; nothing without a text model. */
function Calibration(): JSX.Element | null {
  const c = captionfit.calibration.value;
  const line = c ? captionfit.lineOf(c) : null;
  return line === null ? null : <PropertyList items={[{ label: t("captionfit.label"), value: line }]} />;
}

/** Why the switch cannot be turned on, with its button. */
interface Refusal {
  text: string;
  action: string;
  onAction: () => void;
}

/** The refusal a reason code stands for; null when the switch can be used. */
function refusalOf(reason: string): Refusal | null {
  if (reason === api.REASON_NO_DESCRIPTION_MODEL)
    return { text: t("settings.tagMatch.needsModel"), action: t("settings.tagMatch.openModels"), onAction: openModels };
  if (reason === api.REASON_NO_EMBEDDER)
    return {
      text: t("settings.tagMatch.needsEmbedder"),
      action: t("settings.tagMatch.openModels"),
      onAction: openModels,
    };
  if (reason === api.REASON_NO_DESCRIBED_TAG)
    return {
      text: t("settings.tagMatch.noTag"),
      action: t("settings.tagMatch.manageTags"),
      onAction: () => openTags(),
    };
  return null;
}

export interface LibraryLineProps {
  library: api.SuggestLibrary;
  refusal: Refusal | null;
}

/** The switch's line: why not; how far while on; else what it would take. */
function LibraryLine({ library: lib, refusal }: LibraryLineProps): JSX.Element {
  if (refusal) return <Line text={refusal.text} action={refusal.action} onAction={refusal.onAction} />;
  if (lib.on) {
    const p = suggesting.progress.value;
    const text =
      p && suggesting.checking(p)
        ? t("settings.tagMatch.on", { done: p.done, total: p.total })
        : t("settings.tagMatch.onIdle");
    return <Line text={text} action={t("settings.tagMatch.openQueue")} onAction={openQueue} />;
  }
  return <span class="hint">{t("settings.tagMatch.off", { count: lib.checks, time: aboutText(lib.seconds) })}</span>;
}

export interface LineProps {
  text: string;
  action: string;
  onAction: () => void;
}

/** A muted line with one plain button; also the line of Descriptions' switch (board 97). */
export function Line({ text, action, onAction }: LineProps): JSX.Element {
  return (
    <div class="tagcheck__line">
      <span class="tagcheck__text hint">{text}</span>
      <Button size="sm" variant="plain" onClick={onAction}>
        {action}
      </Button>
    </div>
  );
}
