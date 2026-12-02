// The chosen entry of the File log tab (board 62): every field in words,
// the error's code in brackets, the time to the millisecond, and its
// links: its step in History, the file in Explorer, and only its action's
// entries (by the step; hidden for an entry without one).

import type { JSX } from "preact";
import type { FileLogEntry } from "../api";
import * as fv from "../filelogview";
import { formatClock, formatDuration, formatMoment, formatSize, t, textFor } from "../i18n";
import { showStep } from "../tabs";
import { Button, EmptyState, Heading, PropertyList, type PropertyItem } from "../ui";
import { byText, resultWords, whatText } from "./fileLogText";
import { stepName } from "./FileLogTop";

/** The panel at the right: the chosen entry, or what to do to see one. */
export function FileLogChosen(): JSX.Element {
  const e = fv.chosenEntry.value;
  return (
    <aside class="panel filelog__chosen" aria-label={t("filelog.entry.label")}>
      {e ? <Chosen entry={e} /> : <EmptyState plain title={t("filelog.entry.none")} />}
    </aside>
  );
}

export interface ChosenProps {
  entry: FileLogEntry;
}

/** What the log says of one entry, and where it leads. */
function Chosen({ entry: e }: ChosenProps): JSX.Element {
  const hasFile = e.path !== "" || e.from !== "" || (e.paths ?? []).length > 0;
  return (
    <>
      <Heading title={whatText(e)} meta={formatClock(e.startMs)}>
        {sentenceOf(e)}
      </Heading>
      <PropertyList items={fieldsOf(e)} />
      <div class="filelog__links">
        {e.step !== 0 ? (
          <Button size="sm" icon="arrow-right" onClick={() => showStep(e.step)}>
            {t("filelog.entry.showStep")}
          </Button>
        ) : null}
        {hasFile ? (
          <Button size="sm" icon="folder" onClick={() => fv.reveal(e)}>
            {t("filelog.entry.reveal")}
          </Button>
        ) : null}
        {e.step !== 0 && fv.step.value !== e.step ? (
          <Button size="sm" variant="plain" onClick={() => void fv.onlyStep(e.step)}>
            {t("filelog.entry.only")}
          </Button>
        ) : null}
      </div>
    </>
  );
}

/** How it ended, in a sentence. */
function sentenceOf(e: FileLogEntry): string {
  const why = textFor(`filelog.err.${e.err}`) ?? t("filelog.err.error");
  switch (e.result) {
    case "ok":
      return t("filelog.entry.done");
    case "failed":
      return t("filelog.entry.failed", { why });
    case "refused":
      return t("filelog.entry.refused", { why });
    case "stopped":
      return t("filelog.entry.stopped");
    case "unfinished":
      return t(e.running ? "filelog.entry.running" : "filelog.entry.stoppedDuring");
  }
  return e.op === "reads" ? t("filelog.entry.counted") : "";
}

/** The paths of an entry: from and to, or the file, or the files. */
function pathFields(e: FileLogEntry): PropertyItem[] {
  if (e.from !== "" || e.to !== "") {
    return [
      { label: t("filelog.entry.from"), value: e.from, mono: true },
      { label: t("filelog.entry.to"), value: e.to, mono: true },
    ];
  }
  const paths = e.paths ?? [];
  if (paths.length > 1) return [{ label: t("filelog.entry.files"), value: paths.join("\n"), mono: true, clamp: 6 }];
  const path = e.path !== "" ? e.path : (paths[0] ?? "");
  return path === "" ? [] : [{ label: t("filelog.entry.path"), value: path, mono: true }];
}

/** The result in words, with the error's code in brackets. */
function resultField(e: FileLogEntry): string {
  const words = resultWords(e).text;
  return e.err !== "" ? t("filelog.entry.resultCode", { result: words, code: e.err }) : words;
}

/** Every field of an entry that it has, in words. */
function fieldsOf(e: FileLogEntry): PropertyItem[] {
  const items: (PropertyItem | false)[] = [
    { label: t("filelog.entry.what"), value: whatText(e) },
    ...pathFields(e),
    (e.size > 0 || e.bytes > 0) && { label: t("filelog.entry.size"), value: formatSize(e.size || e.bytes) },
    { label: t("filelog.entry.by"), value: byText(e.by) },
    e.job !== "" && { label: t("filelog.entry.job"), value: textFor(`lines.name.${e.job}`) ?? e.job },
    e.step !== 0 && { label: t("filelog.entry.step"), value: stepName(e.step) },
    e.result !== "" && { label: t("filelog.entry.result"), value: resultField(e) },
    { label: t("filelog.entry.began"), value: formatMoment(e.startMs) },
    e.tookMs >= 0 && e.result !== "unfinished" && { label: t("filelog.entry.took"), value: formatDuration(e.tookMs) },
    { label: t("filelog.entry.line"), value: t("filelog.entry.seq", { seq: e.seq }), mono: true },
  ];
  return items.filter((x): x is PropertyItem => x !== false);
}
