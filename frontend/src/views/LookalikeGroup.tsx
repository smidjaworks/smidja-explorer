// The group chosen on the look-alikes tab (design boards 11, 64 and 112):
// how many files and the file it is named by, Open in a new tab and Not
// alike; why its files are together (the model, how alike, the bar it joined
// at); Tag all with every tag taken into its field as chips; the tags
// already on some of its files; its files in a grid, most or least alike
// first, each captioned with its likeness and reason; the menu of a file,
// with "Why it is here" (or I), Tags, favourites and a collection, and
// "Take out of this group"; the files picked get the browse grid's bar with
// "Take these N out of the group" before Clear (board 112). Copies of one
// picture show as one tile, the copy Duplicates suggests keeping, badged
// "N copies", its menu with "Show the copies" (round C). Each answer is
// one step of undo, which the toast offers. Nothing here deletes.

import type { JSX } from "preact";
import type { LookalikeGroup, LookalikeMember } from "../api";
import { handle, isCommand, run, type CommandId } from "../commands";
import { hintOf } from "../commandtext";
import { formatNumber, t } from "../i18n";
import * as dupes from "../duplicates";
import { findSimilarOf } from "../findsimilar";
import * as lk from "../lookalikes";
import { lookInLookalikes } from "../looks";
import * as sel from "../selection";
import { openDuplicates, openGroupView } from "../tabs";
import { tagById } from "../tagging";
import {
  Button,
  Chip,
  Facts,
  COLUMN_LG,
  Heading,
  Popover,
  PropertyList,
  SegmentedControl,
  Status,
  type FactItem,
  type MenuEntry,
  type Point,
  type SegmentOption,
} from "../ui";
import { commandItem } from "./commandLines";
import { FoundTiles } from "./FoundTiles";
import { copiesBadge, copiesNote, facts, tileCaption, whyItems } from "./lookalikeText";
import { isPictureCommand, pictureItems, runPicture, type PictureCommand } from "./pictureLines";
import { MenuAt } from "./MenuAt";
import { TagField } from "./TagField";
import { FoundBar } from "./FoundBar";
import { fileLines, isFileLine, runFileLine, type FileLine } from "./fileLines";

export interface GroupPanelProps {
  group: LookalikeGroup;
}

/** The group chosen: what it is, why its files are together, what can be done with it, its tags and its files. */
export function GroupPanel({ group }: GroupPanelProps): JSX.Element {
  const title = t("lookalikes.group.title", { count: group.size });
  return (
    <section class="panel tool__main lookalikes__group" aria-label={title}>
      <div class="lookalikes__head">
        <span class="lookalikes__heading">
          <Heading title={title} meta={t("lookalikes.group.meta", { name: group.show.name })}>
            {t("lookalikes.group.body")}
          </Heading>
        </span>
        <Button size="sm" onClick={() => openGroupView(lk.everyFile.value ?? [])}>
          {t("lookalikes.openAsView")}
        </Button>
        <Button size="sm" variant="plain" onClick={() => void lk.notAlike()}>
          {t("lookalikes.notAlike")}
        </Button>
      </div>
      <GroupFacts group={group} />
      <TagAll group={group} />
      <TagsOnSome />
      <FilesHead group={group} />
      <Files group={group} />
      <PickedBar />
      <FileMenu />
      <WhyHere group={group} />
    </section>
  );
}

/** Made with, How alike and Joined at, side by side under the heading, as many as fit. */
function GroupFacts({ group }: GroupPanelProps): JSX.Element {
  const items = facts(group, lk.members.value, lk.tau.value).map((f): FactItem => ({
    label: f.label,
    value: f.value,
    ...(f.note === "" ? {} : { note: f.note }),
  }));
  return (
    <div role="group" aria-label={t("lookalikes.facts")}>
      <Facts items={items} />
    </div>
  );
}

/** "Tags for all 214": the tags taken, as chips in the field, and Tag all. Enter in the empty field tags too. */
function TagAll({ group }: GroupPanelProps): JSX.Element {
  const onSubmit = (e: Event): void => {
    e.preventDefault();
    void lk.tagAll();
  };
  const list = lk.taken.value;
  const on = new Set(list.flatMap((x) => (typeof x === "string" ? [] : [x.id])));
  return (
    <form class="lookalikes__tagall" onSubmit={onSubmit}>
      <span class="lookalikes__tagfield">
        <TagField
          on={on}
          onAdd={lk.take}
          onEmptyBackspace={() => lk.untake()}
          label={t("lookalikes.tagAll.label", { count: group.size })}
          labelShown
          icon="tag"
          placeholder={t("lookalikes.tagAll.placeholder")}
        >
          {list.map((x, i) => {
            const name = lk.takenName(x);
            return (
              <Chip
                key={name}
                variant="filter"
                {...(typeof x === "string"
                  ? { kind: t("lookalikes.tagAll.new"), title: t("lookalikes.tagAll.newTip") }
                  : {})}
                onRemove={() => lk.untake(i)}
                removeLabel={t("lookalikes.tagAll.untake", { name })}
              >
                {name}
              </Chip>
            );
          })}
        </TagField>
      </span>
      <Button
        variant="primary"
        disabled={list.length === 0 || lk.files.value === null}
        onClick={() => void lk.tagAll()}
      >
        {t("lookalikes.tagAll")}
      </Button>
    </form>
  );
}

/** The tags already on some files of the group, with how many; a press takes the tag into "Tag all". */
function TagsOnSome(): JSX.Element | null {
  const on = lk.tagsOnSome(lk.everyFile.value ?? []);
  if (on.length === 0) return null;
  return (
    <div class="lookalikes__tags">
      <span class="hint">{t("lookalikes.tagsOnSome")}</span>
      {on.map(({ tag, count }) => {
        const known = tagById(tag);
        return known === undefined ? null : (
          <Chip key={tag} count={formatNumber(count)} onClick={() => lk.take(known)}>
            {known.name}
          </Chip>
        );
      })}
    </div>
  );
}

/** Most alike first, or least alike first. */
function fileOrders(): SegmentOption<lk.FileOrder>[] {
  return [
    { value: "most", label: t("lookalikes.files.most") },
    { value: "least", label: t("lookalikes.files.least") },
  ];
}

/** "The files" with how many, and their order. */
function FilesHead({ group }: GroupPanelProps): JSX.Element {
  return (
    <div class="lookalikes__fileshead">
      <span class="lookalikes__heading">
        <Heading
          level={4}
          title={t("lookalikes.files.title")}
          count={formatNumber(group.size)}
          note={copiesNote(lk.members.value ?? [])}
        />
      </span>
      <SegmentedControl
        aria-label={t("lookalikes.files.order")}
        options={fileOrders()}
        value={lk.fileOrder.value}
        onChange={lk.setFileOrder}
      />
    </div>
  );
}

/** The files of the group, each with its likeness and reason, or a line while they are read. */
function Files({ group }: GroupPanelProps): JSX.Element {
  const rows = lk.files.value;
  const members = lk.members.value;
  if (rows === null || members === null) return <Status>{t("lookalikes.reading")}</Status>;
  return (
    <FoundTiles
      rows={rows}
      badges={members.map(copiesBadge)}
      captions={members.map((m) => tileCaption(m, group.tau))}
      selection={lk.selection.value}
      listKey={`${group.id}/${lk.fileOrder.value}`}
      aria-label={t("lookalikes.grid")}
      onClick={lk.click}
      onMove={lk.moveTo}
      onOpen={(r) => lookInLookalikes(r.id)}
      onMenu={lk.openMenu}
    />
  );
}

/** What the menu's own lines run: the commands of the files picked in a group (commands.ts). */
type FileCommand = CommandId<"lookalikeFile">;

/** Whether a file stands for copies of one picture: "Show the copies" opens their duplicates group. */
const hasCopies = (file: number): boolean => (lk.memberOf(file)?.copies.length ?? 0) > 0;

/** Why the files picked cannot be taken out: one of them names the group; "" when they can. */
function takeOutWhy(picked: readonly LookalikeMember["file"][]): string {
  return picked.every((f) => lk.canTakeOut(f.id)) ? "" : t("lookalikes.takeOut.named");
}

/** "Take out of this group" for one file, "Take these N out of the group" for several. */
const takeOutLabel = (count: number): string =>
  count > 1 ? t("lookalikes.takeOutPicked", { count }) : t("lookalikes.takeOut");

/** What each of the menu's own lines does to the files picked: Why only for one file, Take out unless one of them names the group. */
handle("lookalikeFile", {
  why: {
    run: ({ files, at }) => {
      const first = files[0];
      if (first) lk.openWhy(first.id, at);
    },
    enabled: ({ files }) => files.length === 1,
  },
  copies: ({ files }) => {
    const first = files[0];
    if (first) showCopies(first);
  },
  takeOut: {
    run: ({ files }) => void lk.takeOut(files),
    enabled: ({ files }) => takeOutWhy(files) === "",
    label: ({ files }) => takeOutLabel(files.length),
  },
});

/** The picture's first lines (board 71), then Why it is here and Show the copies, Tags, favourites and a collection (board 112), and Take out. Why only for one file, with the tab's key for it (I); Show the copies only for one with copies. */
function fileItems(on: lk.FileMenuTarget): MenuEntry<FileCommand | FileLine | PictureCommand>[] {
  const picked = on.files;
  const one = picked.length === 1 ? picked[0] : undefined;
  const copies: MenuEntry<FileCommand>[] =
    one !== undefined && hasCopies(one.id) ? [commandItem("lookalikeFile", "copies", {}, on)] : [];
  const lines = fileLines(
    "lookalikes",
    picked.map((f) => f.id),
  );
  return pictureItems<FileCommand | FileLine>("lookalikes", picked, [
    commandItem("lookalikeFile", "why", { hint: hintOf("lookalikes", "why") ?? false, active: true }, on),
    ...copies,
    ...(lines.length > 0 ? ["-" as const, ...lines] : []),
    "-",
    commandItem("lookalikeFile", "takeOut", {}, on),
  ]);
}

/** Find similar for the files given; the scope's folder is the one the first is in. */
function similarTo(picked: readonly LookalikeMember["file"][]): void {
  void findSimilarOf(picked);
}

/** Runs a command of the menu on the files selected. */
function runFile(command: FileCommand | FileLine | PictureCommand, at: Point): void {
  const picked = lk.selectedFiles();
  const first = picked[0];
  if (!first) return;
  if (isPictureCommand(command)) runPicture(command, { rows: picked, open: () => lookInLookalikes(first.id) });
  else if (isFileLine(command))
    runFileLine(
      "lookalikes",
      command,
      picked.map((f) => f.id),
    );
  else if (isCommand("lookalikeFile", command)) run("lookalikeFile", command, { files: picked, at });
}

/** The bar of the files picked (board 112): the browse grid's, with Take these N out of the group before Clear, greyed with its reason when one of them names the group. */
function PickedBar(): JSX.Element | null {
  const picked = lk.selectedFiles();
  const why = takeOutWhy(picked);
  return (
    <FoundBar rows={picked} total={lk.files.value?.length ?? 0} onClear={() => void lk.clearSelection()}>
      <Button size="sm" disabled={why !== ""} {...(why ? { reason: why } : {})} onClick={() => void lk.takeOut(picked)}>
        {takeOutLabel(picked.length)}
      </Button>
    </FoundBar>
  );
}

/** "Show the copies": the duplicates group of the copy shown, in the Duplicates tab. Nothing is deleted from here. */
function showCopies(file: LookalikeMember["file"]): void {
  void dupes.showGroupOf(file.id, file.name);
  openDuplicates();
}

/** The menu of the files selected, while it is open. */
function FileMenu(): JSX.Element | null {
  const open = lk.menu.value;
  if (!open || sel.size(lk.selection.value) === 0) return null;
  return (
    <MenuAt
      at={open.at}
      label={t("lookalikes.menu.label")}
      items={fileItems({ files: lk.selectedFiles(), at: open.at })}
      onSelect={(command) => runFile(command, open.at)}
      onClose={lk.closeMenu}
    />
  );
}

/** "Why it is in this group" for one file, while it is open: the facts, then Find similar and Take out. */
function WhyHere({ group }: GroupPanelProps): JSX.Element | null {
  const open = lk.why.value;
  const m = open ? lk.memberOf(open.file) : undefined;
  if (!open || !m) return null;
  const takeOut = (): void => {
    lk.closeWhy();
    void lk.takeOut([m.file]);
  };
  const similar = (): void => {
    lk.closeWhy();
    similarTo([m.file]);
  };
  const footer = (
    <>
      <Button size="sm" variant="plain" onClick={similar}>
        {t("action.findSimilar")}
      </Button>
      <Button size="sm" disabled={!lk.canTakeOut(m.file.id)} onClick={takeOut}>
        {t("lookalikes.takeOut")}
      </Button>
    </>
  );
  return (
    <Popover
      title={t("lookalikes.whyTitle")}
      width={COLUMN_LG}
      at={open.at}
      autoFocus
      closeLabel={t("lookalikes.whyClose")}
      onClose={lk.closeWhy}
      footer={footer}
    >
      <PropertyList items={whyItems(m, group)} />
    </Popover>
  );
}
