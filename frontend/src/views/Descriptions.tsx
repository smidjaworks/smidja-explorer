// The Descriptions tab (boards 96 and 239): every described picture, read
// and searched. The list is drawn as Lines or as Cards, the owner's choice;
// Enter or a double click on either opens Reading, the picture large with
// its whole text. This file is the tab: its keys, what it needs first, and
// which of the three is shown. DescriptionsTop has the search and the
// filters, DescriptionsLines, DescriptionsCards and DescriptionsReading one
// view each. DescriptionGroups is the side of groups at the left (board
// 241).

import type { JSX } from "preact";
import { handle, run, type CommandId, type Scope } from "../commands";
import { hintPartsOf } from "../commandtext";
import * as describing from "../describing";
import * as look from "../descriptionslook";
import * as rd from "../descriptionsreading";
import * as dv from "../descriptionsview";
import { t } from "../i18n";
import { commandFor } from "../keymap";
import { lookInDescriptions } from "../looks";
import { closeDescriptions, descriptionsShown } from "../tabs";
import { KeyHints, Status } from "../ui";
import { DescriptionGroupSide } from "./DescriptionGroups";
import { DescriptionsCards } from "./DescriptionsCards";
import { DescriptionsLines } from "./DescriptionsLines";
import { AgainOverYours, PickedBar } from "./DescriptionsPicked";
import { DescriptionsReading } from "./DescriptionsReading";
import { DescriptionsEmpty, DescriptionsTop } from "./DescriptionsTop";
import { LikeTags } from "./DescriptionTags";
import { Problem } from "./Problem";
import { toolKeys, unpickOrClose } from "./takesKeys";
import { NeedsModel, ToolFailed, ToolTab } from "./ToolTab";

handle("descriptions", {
  previous: () => dv.choose(dv.cursor.value - 1),
  next: () => dv.choose(dv.cursor.value + 1),
  read: () => void rd.openAt(dv.cursor.value),
  rename: () => void rd.openAt(dv.cursor.value, true),
  find: () => dv.findFocus.value++,
  lines: () => look.setView("lines"),
  cards: () => look.setView("cards"),
});

handle("descriptionsReading", {
  previous: () => rd.step(-1),
  next: () => rd.step(1),
  rename: rd.startEdit,
  saveNext: () => void rd.saveNext(),
  open: () => {
    const file = dv.fileAt(dv.cursor.value);
    if (file !== undefined) lookInDescriptions(file);
  },
  find: rd.find,
  back: rd.escape,
});

/** Enter on a button or another control is the control's own. */
const onControl = (event: KeyboardEvent): boolean =>
  event.key === "Enter" && event.target instanceof Element && event.target.closest("button, a, summary") !== null;

/** A press that asks for a command of the scope runs it. */
function act<S extends Scope>(scope: S, runIt: (id: CommandId<S>) => void): (event: KeyboardEvent) => void {
  return (event) => {
    const command = commandFor(scope, event);
    if (command === undefined || onControl(event)) return;
    event.preventDefault();
    runIt(command);
  };
}

/** Whether a press asks for one of these commands: those the tab takes even from a field. */
const asksFor =
  <S extends Scope>(scope: S, ids: readonly CommandId<S>[]): ((event: KeyboardEvent) => boolean) =>
  (event) =>
    ids.some((id) => id === commandFor(scope, event));

/** The keys of the list, Ctrl + and Ctrl − stepping the one size of the grids in Cards. */
const listKeys = (tiles: boolean): ((event: KeyboardEvent) => void) =>
  toolKeys({
    close: unpickOrClose(dv.unpick, closeDescriptions),
    tiles,
    inField: asksFor("descriptions", ["find", "lines", "cards"]),
    act: act("descriptions", (id) => run("descriptions", id)),
  });

const linesKeys = listKeys(false);
const cardsKeys = listKeys(true);
const readingKeys = toolKeys({
  close: rd.escape,
  inField: asksFor("descriptionsReading", ["find", "saveNext", "back"]),
  act: act("descriptionsReading", (id) => run("descriptionsReading", id)),
});

/** A key of the tab, for what it shows now. */
function onKey(event: KeyboardEvent): void {
  if (rd.reading.value) readingKeys(event);
  else if (look.view.value === "cards") cardsKeys(event);
  else linesKeys(event);
}

/** The Descriptions tab over the browser while it is shown, or nothing. */
export function Descriptions(): JSX.Element | null {
  return descriptionsShown() ? <OpenDescriptions /> : null;
}

/** The open tab: the groups at the left (board 241) once there is something to group, and Reading or the list under its search and filters. */
function OpenDescriptions(): JSX.Element {
  const main = rd.reading.value ? <DescriptionsReading /> : <DescriptionsList />;
  return (
    <ToolTab name="descriptions" onKey={onKey}>
      <Problem />
      {hasDescriptions() ? (
        <div class="tool__body">
          <DescriptionGroupSide />
          <div class="descriptions__main">{main}</div>
        </div>
      ) : (
        main
      )}
      <AgainOverYours />
    </ToolTab>
  );
}

/** A description model is in use, or something is described: the tab has a list to show. */
const hasDescriptions = (): boolean => describing.inUse() || (dv.counts.value?.described ?? 0) > 0;

/** The search and the filters, then the list in the view chosen, or what the tab needs first without a description model. */
function DescriptionsList(): JSX.Element {
  return (
    <>
      <LoadFailed />
      <DescriptionsTop />
      {hasDescriptions() ? <DescriptionsMain /> : <NeedsDescriber />}
    </>
  );
}

/** No description model in use and nothing described (board 96): download one in Models. */
function NeedsDescriber(): JSX.Element {
  return (
    <NeedsModel title={t("descriptions.needs.title")} cardTitle={t("descriptions.needs.card")}>
      {t("descriptions.needs.body")}
    </NeedsModel>
  );
}

/** A read of the list that failed, with Try again (board 75). */
function LoadFailed(): JSX.Element | null {
  const failed = dv.loadFailed.error.value;
  if (!failed) return null;
  return <ToolFailed title={t("descriptions.failed")} error={failed} onRetry={() => void dv.openList()} />;
}

/** The list, the bar of those picked and the keys. */
function DescriptionsMain(): JSX.Element {
  return (
    <section class="panel descriptions__panel" aria-label={t("descriptions.list")}>
      <LikeTags />
      <DescriptionsBody />
      <PickedBar />
      <ListKeys />
    </section>
  );
}

/** The list in the view chosen, or reading, nothing described yet, nothing matching. */
function DescriptionsBody(): JSX.Element | null {
  const total = dv.total.value;
  if (total === null) return dv.loadFailed.error.value ? null : <Status>{t("descriptions.reading")}</Status>;
  if (total === 0) return <DescriptionsEmpty none={(dv.counts.value?.described ?? 0) === 0} />;
  const list = look.listNo.value;
  if (look.view.value === "cards") return <DescriptionsCards key={list} total={total} />;
  return <DescriptionsLines key={list} total={total} />;
}

/** What the keys do, under the list, from the bindings of the tab's commands. */
function ListKeys(): JSX.Element {
  const items = [
    { keys: hintPartsOf("descriptions", "read"), text: t("descriptions.keys.read") },
    { keys: hintPartsOf("descriptions", "rename"), text: t("descriptions.keys.edit") },
    { keys: hintPartsOf("descriptions", "find"), text: t("descriptions.keys.find") },
  ];
  return <KeyHints items={items} aria-label={t("descriptions.keys.label")} />;
}
