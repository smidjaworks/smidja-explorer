// The group chosen on the look-alikes tab (design boards 11 and 64): how
// many files and the file it is named by, Open as a view, Select all and Not
// alike; why its files are together (the model, how alike, the bar it joined
// at); Tag all with every tag taken into its field as chips; the tags
// already on some of its files; its files in a grid, most or least alike
// first, each captioned with its likeness and reason; the menu of a file,
// with "Why it is here" (or I) and "Take out of this group". Copies of one
// picture show as one tile, the copy Duplicates suggests keeping, badged
// "N copies", its menu with "Show the copies" (round C). Each answer is
// one step of undo, which the toast offers. Nothing here deletes.

import type { JSX } from "preact";
import type { LookalikeGroup, LookalikeMember } from "../api";
import { t } from "../i18n";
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
  Floating,
  Heading,
  Menu,
  Popover,
  PropertyList,
  SegmentedControl,
  Status,
  type MenuEntry,
  type SegmentOption,
} from "../ui";
import { FoundTiles } from "./FoundTiles";
import { copiesBadge, copiesNote, facts, tileCaption, whyItems } from "./lookalikeText";
import { isPictureCommand, pictureItems, runPicture, type PictureCommand } from "./pictureLines";
import { TagField } from "./TagField";

export interface GroupPanelProps {
  group: LookalikeGroup;
}

/** The group chosen: what it is, why its files are together, what can be done with it, its tags and its files. */
export function GroupPanel({ group }: GroupPanelProps): JSX.Element {
  const title = t("lookalikes.group.title", { count: group.size });
  return (
    <section class="panel lookalikes__group" aria-label={title}>
      <div class="lookalikes__head">
        <span class="lookalikes__heading">
          <Heading title={title} meta={t("lookalikes.group.meta", { name: group.show.name })}>
            {t("lookalikes.group.body")}
          </Heading>
        </span>
        <Button size="sm" onClick={() => openGroupView(lk.everyFile.value ?? [])}>
          {t("lookalikes.openAsView")}
        </Button>
        <Button size="sm" onClick={lk.selectAll}>
          {t("lookalikes.selectAll")}
        </Button>
        <Button size="sm" variant="plain" onClick={() => void lk.notAlike()}>
          {t("lookalikes.notAlike")}
        </Button>
      </div>
      <Facts group={group} />
      <TagAll group={group} />
      <TagsOnSome />
      <FilesHead group={group} />
      <Files group={group} />
      <FileMenu />
      <WhyHere group={group} />
    </section>
  );
}

/** Made with, How alike and Joined at, side by side under the heading. */
function Facts({ group }: GroupPanelProps): JSX.Element {
  return (
    <div class="lookalikes__facts" role="group" aria-label={t("lookalikes.facts")}>
      {facts(group, lk.members.value, lk.tau.value).map((f) => (
        <div key={f.label} class="lookalikes__fact">
          <Heading level={3} title={f.label} />
          <span>{f.value}</span>
          {f.note === "" ? null : <span class="hint">{f.note}</span>}
        </div>
      ))}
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
          <Chip key={tag} count={count} onClick={() => lk.take(known)}>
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
          count={group.size}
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

type FileCommand = "why" | "copies" | "takeOut";

/** Whether a file stands for copies of one picture: "Show the copies" opens their duplicates group. */
const hasCopies = (file: number): boolean => (lk.memberOf(file)?.copies.length ?? 0) > 0;

/** The picture's first lines (board 71), then Why it is here, Show the copies and Take out of this group. Why and Take out only for one file; Show the copies only for one with copies. */
function fileItems(): MenuEntry<FileCommand | PictureCommand>[] {
  const picked = lk.selectedFiles();
  const one = picked.length === 1 ? picked[0] : undefined;
  const copies: MenuEntry<FileCommand>[] =
    one !== undefined && hasCopies(one.id) ? [{ value: "copies", label: t("lookalikes.showCopies") }] : [];
  return pictureItems<FileCommand>(picked, [
    { value: "why", label: t("lookalikes.whyHere"), hint: t("key.why"), active: true, disabled: one === undefined },
    ...copies,
    "-",
    { value: "takeOut", label: t("lookalikes.takeOut"), disabled: one === undefined || !lk.canTakeOut(one.id) },
  ]);
}

/** Find similar for the files given; the scope's folder is the one the first is in. */
function similarTo(picked: readonly LookalikeMember["file"][]): void {
  void findSimilarOf(picked);
}

/** Runs a command of the menu on the files selected. */
function runFile(command: FileCommand | PictureCommand): void {
  const at = lk.menu.value;
  lk.menu.value = null;
  const picked = lk.selectedFiles();
  const first = picked[0];
  if (!first) return;
  if (isPictureCommand(command)) runPicture(command, { rows: picked, open: () => lookInLookalikes(first.id) });
  else if (command === "why" && at) lk.openWhy(first.id, at);
  else if (command === "takeOut") void lk.takeOut(first.id);
  else if (command === "copies") showCopies(first);
}

/** "Show the copies": the duplicates group of the copy shown, in the Duplicates tab. Nothing is deleted from here. */
function showCopies(file: LookalikeMember["file"]): void {
  void dupes.showGroupOf(file.id, file.name);
  openDuplicates();
}

/** The menu of the files selected, while it is open. */
function FileMenu(): JSX.Element | null {
  const at = lk.menu.value;
  if (!at || sel.size(lk.selection.value) === 0) return null;
  const close = (): void => {
    lk.menu.value = null;
  };
  return (
    <Floating at={at} onClose={close}>
      <Menu autoFocus aria-label={t("lookalikes.menu.label")} items={fileItems()} onSelect={runFile} onClose={close} />
    </Floating>
  );
}

/** "Why it is in this group" for one file, while it is open: the facts, then Find similar and Take out. */
function WhyHere({ group }: GroupPanelProps): JSX.Element | null {
  const open = lk.why.value;
  const m = open ? lk.memberOf(open.file) : undefined;
  if (!open || !m) return null;
  const takeOut = (): void => {
    lk.closeWhy();
    void lk.takeOut(m.file.id);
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
      width={380}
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
