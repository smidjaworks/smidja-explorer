// The questions of the model screens (boards 9, 46 and 87): the licences
// before a download, accepted together, or read later; before files got by
// hand are taken, nothing downloaded; making a model active; and removing
// one. Each is drawn only while it is asked.

import type { JSX } from "preact";
import type { LicenceDTO, Model } from "../api";
import { SERVER_ROLE } from "../gpupack";
import { allowDelete } from "../settings";
import { errorText, formatSize, t } from "../i18n";
import * as ask from "../licenceask";
import { folderOf, openPage } from "../modelactions";
import { activeIn, TAGGER } from "../modelrows";
import * as models from "../models";
import { Dialog, InlineError, LicenceBlock } from "../ui";
import { ModelFrom, PartFrom } from "./ModelSource";
import { noteText, partText, spdxText, summaryText } from "./modelText";
import { openGuide } from "../tabs";
import { GUIDE_MODELS } from "../guidelinks";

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

/** Learn more in the download's dialog (board 138): the question is left unanswered, as the guide opens under a dialog. */
function learnMore(): void {
  ask.cancel();
  openGuide({ id: GUIDE_MODELS });
}

/** The licences of the entry asked about, before its download or before its files in place are taken. */
function LicenceDialog(): JSX.Element | null {
  const a = ask.asking.value;
  const m = ask.current();
  if (!a || !m) return null;
  const failed = ask.failed.value;
  return (
    <Dialog
      title={titleOf(m)}
      confirm={t(inPlace(m) ? "models.ask.acceptInPlace" : "models.ask.accept")}
      cancel={t("models.ask.cancel")}
      help={t("guide.learnMore")}
      onConfirm={() => void ask.accept()}
      onCancel={ask.cancel}
      onHelp={learnMore}
    >
      <span class="models__dialog">
        <span>{leadOf(m)}</span>
        <ModelFrom model={m} />
        {m.licences.map((l) => (
          <span key={l.part} class="models__part">
            {m.kind === "runtime" ? <PartFrom from={l.from} /> : null}
            <Licence model={m} licence={l} />
          </span>
        ))}
        {m.files.length > 0 ? <span class="hint">{t("models.ask.checked", { count: m.files.length })}</span> : null}
        <span class="hint">{t("models.ask.stored")}</span>
        <InlineError>{failed ? errorText(failed) : null}</InlineError>
      </span>
    </Dialog>
  );
}

/** Whether every file of the entry was got by hand: accepting takes them, downloading nothing (board 87). */
const inPlace = (m: Model): boolean => m.state === "" && m.inPlace === "all" && m.inTheWay === "";

function titleOf(m: Model): string {
  if (inPlace(m)) return t("models.ask.inPlaceTitle", { name: m.name });
  if (m.kind !== "runtime") return t("models.ask.title", { name: m.name });
  return m.roles.includes(SERVER_ROLE) ? t("models.ask.serverTitle") : t("models.ask.packTitle");
}

/** What the download takes and where it goes; for files in place, where they are. */
function leadOf(m: Model): string {
  if (inPlace(m)) return t("models.ask.inPlaceLead", { count: m.files.length, path: m.folder });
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
      summary={summaryText(licence.summary)}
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
