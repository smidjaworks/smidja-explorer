// The questions of the model screens (boards 9 and 46): the licences before
// a download, accepted together, or read later; making a model active; and
// removing one. Each is drawn only while it is asked.

import type { JSX } from "preact";
import type { LicenceDTO, Model } from "../api";
import { allowDelete } from "../settings";
import { errorText, formatSize, t } from "../i18n";
import * as ask from "../licenceask";
import { folderOf, openPage } from "../modelactions";
import { activeIn, TAGGER } from "../modelrows";
import * as models from "../models";
import { Dialog, LicenceBlock } from "../ui";
import { partText, spdxText } from "./modelText";

/** Every question of the model screens that is asked now. */
export function ModelDialogs(): JSX.Element {
  return (
    <>
      <LicenceDialog />
      <SwitchDialog />
      <RemoveDialog />
    </>
  );
}

/** The licences of the entry asked about: before its download, or to read. */
function LicenceDialog(): JSX.Element | null {
  const a = ask.asking.value;
  const m = ask.current();
  if (!a || !m) return null;
  const failed = ask.failed.value;
  return (
    <Dialog
      title={titleOf(m, a.read)}
      {...(a.read ? {} : { confirm: t("models.ask.accept") })}
      cancel={a.read ? t("models.ask.close") : t("models.ask.cancel")}
      onConfirm={() => void ask.accept()}
      onCancel={ask.cancel}
    >
      <span class="models__dialog">
        {a.read ? null : <span>{leadOf(m)}</span>}
        {m.licences.map((l) => (
          <Licence key={l.part} model={m} licence={l} />
        ))}
        {failed ? <span class="models__danger">{errorText(failed)}</span> : null}
        {a.read ? null : <span class="hint">{t("models.ask.stored")}</span>}
      </span>
    </Dialog>
  );
}

function titleOf(m: Model, read: boolean): string {
  if (read) return t("models.ask.readTitle", { count: m.licences.length, name: m.name });
  return m.kind === "runtime" ? t("models.ask.packTitle") : t("models.ask.title", { name: m.name });
}

/** What the download takes and where it goes. */
function leadOf(m: Model): string {
  const folder = models.state.value?.folder;
  const size = formatSize(m.sizeBytes);
  const path = folder?.path ?? "";
  if (m.kind === "runtime") return t("models.ask.packLead", { size, path, count: m.licences.length });
  if (!folder || folder.freeBytes < 0) return t("models.ask.lead", { size, path });
  return t("models.ask.leadFree", { size, path, free: formatSize(folder.freeBytes) });
}

export interface LicenceProps {
  model: Model;
  licence: LicenceDTO;
}

/** One licence part: its plain line, its source, a warning, and its text on request. */
function Licence({ model, licence }: LicenceProps): JSX.Element {
  const key = ask.partKey(model.id, licence.part);
  const open = ask.open.value.has(key);
  const text = ask.texts.value.get(key);
  return (
    <LicenceBlock
      name={partText(model, licence.part)}
      licence={spdxText(licence.spdx)}
      summary={t(summaryKey(licence.summary))}
      source={licence.source}
      note={noteText(licence.note)}
      readLabel={open ? t("models.licence.hide") : t("models.licence.read")}
      onRead={() => void ask.toggle(model.id, licence.part)}
      cardLabel={licence.cardUrl ? t(model.kind === "runtime" ? "models.licence.page" : "models.licence.card") : ""}
      onCard={() => void openPage(licence.cardUrl)}
      open={open}
    >
      {text?.text || (text ? t("models.licence.atUrl", { url: text.url }) : null)}
    </LicenceBlock>
  );
}

/** The warning of a licence the catalogue would not offer in one click; empty for none. */
function noteText(note: string): string {
  if (note === "") return "";
  return t(note === "non_commercial" ? "models.note.nonCommercial" : "models.note.unclear");
}

const SUMMARIES = [
  "models.licence.apache2",
  "models.licence.mit",
  "models.licence.nvidiaCuda",
  "models.licence.nvidiaCudnn",
] as const;
type SummaryKey = (typeof SUMMARIES)[number] | "models.licence.other";

/** The catalogue's key of a licence's plain line, or the line for one the app does not know. */
function summaryKey(key: string): SummaryKey {
  return SUMMARIES.find((k) => k === key) ?? "models.licence.other";
}

/** "Make it active": what the switch does, by role (Q3). */
function SwitchDialog(): JSX.Element | null {
  const s = models.switching.value;
  const m = s ? models.byId(s.id) : undefined;
  if (!s || !m) return null;
  const before = activeIn(models.list(), s.role)?.name ?? "";
  return (
    <Dialog
      title={switchTitle(s.role, m.name)}
      confirm={t("models.switch.confirm")}
      cancel={t("models.ask.cancel")}
      onConfirm={() => void models.confirmSwitch()}
      onCancel={models.closeQuestion}
    >
      {switchBody(s.role, m.name, before)}
    </Dialog>
  );
}

function switchTitle(role: string, name: string): string {
  if (role === TAGGER) return t("models.switch.taggerTitle", { name });
  if (role.startsWith("tagger:")) return t("models.switch.photoTitle", { name });
  return t("models.switch.title", { name });
}

function switchBody(role: string, name: string, before: string): string {
  if (role.startsWith("tagger:")) {
    return before ? t("models.switch.taggerBody", { name, before }) : t("models.switch.taggerFirst", { name });
  }
  return before ? t("models.switch.body", { before }) : t("models.switch.first");
}

/** "Remove": to the recycle bin while deleting is allowed, else off the list with the folder to remove by hand. */
function RemoveDialog(): JSX.Element | null {
  const m = models.byId(models.removing.value);
  if (!m) return null;
  const bin = allowDelete();
  return (
    <Dialog
      title={t("models.removeAsk.title", { name: m.name })}
      confirm={bin ? t("models.remove") : t("models.removeAsk.fromList")}
      cancel={t("models.ask.cancel")}
      onConfirm={() => void models.confirmRemove()}
      onCancel={models.closeQuestion}
    >
      {bin ? (
        t(m.roles.some((r) => r.startsWith("tagger:")) ? "models.removeAsk.binTagger" : "models.removeAsk.bin", {
          size: formatSize(m.sizeBytes),
        })
      ) : (
        <span class="models__dialog">
          <span>{t("models.removeAsk.byHand")}</span>
          <span class="ap-mono">{folderOf(m)}</span>
        </span>
      )}
    </Dialog>
  );
}
