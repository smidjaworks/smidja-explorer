// The dialogs of an update (board 120, 2, 7, 8): a newer version found,
// with its notes, Install and Later, Skip this version and Open the
// release page; the download ready, Restart and install or Not now, greyed
// while an export, an import, a copy or move, metadata files or a copy of the library runs; the notes of the
// version just installed. Text from updates.ts and the catalogue; only
// layout here.

import type { JSX } from "preact";
import type { UpdateRelease, UpdateStatus } from "../api";
import { formatDate, formatSize, t, textFor } from "../i18n";
import { parseNotes, type NoteRun } from "../releasenotes";
import { Banner, Button, Dialog, Facts, Heading } from "../ui";
import * as up from "../updates";

/** The width of the found dialog (board 120, 2). */
const FOUND_WIDTH = 560;

/** The dialog open now, if any. */
export function UpdateDialogs(): JSX.Element | null {
  const which = up.dialog.value;
  const st = up.status.value;
  if (which === "notes") return <NotesDialog />;
  if (!st?.found) return null;
  if (which === "found") return <FoundDialog st={st} found={st.found} />;
  if (which === "ready") return <ReadyDialog st={st} found={st.found} />;
  return null;
}

export interface FoundDialogProps {
  st: UpdateStatus;
  found: UpdateRelease;
}

/** A newer version: its facts, its notes, and the two agreements to come. */
function FoundDialog({ st, found }: FoundDialogProps): JSX.Element {
  const portable = st.portable;
  return (
    <Dialog
      title={t("updates.found.title", { version: found.version })}
      confirm={portable ? t("updates.openPage") : t("updates.install")}
      cancel={t("updates.later")}
      onConfirm={() => void (portable ? up.openPage().then(up.close) : up.install())}
      onCancel={up.close}
      width={FOUND_WIDTH}
    >
      <div class="updates__dialog">
        <Facts
          columns={3}
          items={[
            {
              label: t("updates.fact.version"),
              value: found.version,
              mono: true,
              note: t("updates.fact.have", { version: st.version }),
            },
            { label: t("updates.fact.released"), value: found.publishedMs ? formatDate(found.publishedMs) : "" },
            {
              label: t("updates.fact.download"),
              value: formatSize(found.size),
              mono: true,
              note: t("updates.fact.installer"),
            },
          ]}
        />
        <Heading level={3} flush title={t("updates.whatsNew")} />
        <Notes notes={found.notes} />
        <span class="hint">{portable ? t("updates.portable.hint") : t("updates.found.hint")}</span>
        <span class="updates__choices">
          {portable ? null : (
            <Button size="sm" variant="plain" onClick={() => void up.skip()}>
              {t("updates.skip")}
            </Button>
          )}
          {portable ? null : (
            <Button size="sm" variant="plain" onClick={() => void up.openPage()}>
              {t("updates.openPage")}
            </Button>
          )}
        </span>
      </div>
    </Dialog>
  );
}

/** Ready: the second agreement, greyed while work runs that the update waits for. */
function ReadyDialog({ st, found }: FoundDialogProps): JSX.Element {
  const hold = up.holding.value;
  return (
    <Dialog
      title={t("updates.ready.title", { version: found.version })}
      confirm={t("updates.restart")}
      confirmDisabled={hold !== null}
      cancel={t("updates.notNow")}
      onConfirm={() => void up.restart()}
      onCancel={up.close}
    >
      <div class="updates__dialog">
        <span>{t("updates.ready.body")}</span>
        {hold ? (
          <Banner tone="info" title={textFor(`updates.hold.${hold}`) ?? t("updates.hold.other")}>
            {t("updates.hold.body")}
          </Banner>
        ) : null}
        <span class="updates__choices">
          <Button size="sm" variant="plain" pressed={st.atQuit} onClick={() => void up.atQuit(!st.atQuit)}>
            {t("updates.atQuit")}
          </Button>
        </span>
      </div>
    </Dialog>
  );
}

/** What's new in the version just installed, without the buttons. */
function NotesDialog(): JSX.Element | null {
  const notes = up.installedNotes.value;
  if (!notes) return null;
  return (
    <Dialog
      title={t("updates.notes.title", { version: notes.version })}
      cancel={t("updates.close")}
      onCancel={up.close}
      width={FOUND_WIDTH}
    >
      <Notes notes={notes.notes} />
    </Dialog>
  );
}

export interface NotesProps {
  notes: string;
}

/** The release's notes in their small subset: headings, list items and paragraphs; links as text. */
export function Notes({ notes }: NotesProps): JSX.Element {
  const blocks = parseNotes(notes);
  return (
    <div class="updates__notes">
      {blocks.length === 0 ? <span class="hint">{t("updates.notes.none")}</span> : null}
      {blocks.map((b, i) => (
        <span key={i} class={`updates__note updates__note--${b.kind}`}>
          {b.kind === "item" ? "· " : null}
          {b.runs.map((r, j) => (
            <Run key={j} run={r} />
          ))}
        </span>
      ))}
    </div>
  );
}

export interface RunProps {
  run: NoteRun;
}

/** A run of text, bold, italic or plain. */
function Run({ run }: RunProps): JSX.Element {
  if (run.strong) return <strong>{run.text}</strong>;
  if (run.em) return <em>{run.text}</em>;
  return <>{run.text}</>;
}
