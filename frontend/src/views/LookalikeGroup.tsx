// The group chosen on the look-alikes tab (design board 11): how many files
// and how alike, Open as a view, Select all and Not alike; Tag all with a
// tag for the whole group; the tags already on some of its files; its files
// in a grid; and the menu of a file, with "Take out of this group". Each
// answer is one step of undo, which the toast offers. Nothing here deletes.

import type { JSX } from "preact";
import type { LookalikeGroup } from "../api";
import { t } from "../i18n";
import * as lk from "../lookalikes";
import * as sel from "../selection";
import { lookInLookalikes } from "../looks";
import { openGroupView, openSimilar } from "../tabs";
import { tagById } from "../tagging";
import { Floating, Button, Chip, Field, Heading, Menu, Status, type MenuEntry } from "../ui";
import { FoundTiles } from "./FoundTiles";
import { alikeText } from "./similarText";
import { reveal } from "../api";
import { complain } from "../state";

export interface GroupPanelProps {
  group: LookalikeGroup;
}

/** The group chosen: what it is, what can be done with it, its tags and its files. */
export function GroupPanel({ group }: GroupPanelProps): JSX.Element {
  const title = t("lookalikes.group.title", { count: group.size });
  return (
    <section class="panel lookalikes__group" aria-label={title}>
      <div class="lookalikes__head">
        <span class="lookalikes__heading">
          <Heading title={title} meta={t("lookalikes.group.meta", { alike: alikeText(group.alike) })}>
            {t("lookalikes.group.body")}
          </Heading>
        </span>
        <Button size="sm" onClick={() => openGroupView(lk.files.value ?? [])}>
          {t("lookalikes.openAsView")}
        </Button>
        <Button size="sm" onClick={lk.selectAll}>
          {t("lookalikes.selectAll")}
        </Button>
        <Button size="sm" variant="plain" onClick={() => void lk.notAlike()}>
          {t("lookalikes.notAlike")}
        </Button>
      </div>
      <TagAll group={group} />
      <TagsOnSome />
      <Files group={group} />
      <FileMenu />
    </section>
  );
}

/** "Tag all 214" and its button: Enter in the field tags too. */
function TagAll({ group }: GroupPanelProps): JSX.Element {
  const onSubmit = (e: Event): void => {
    e.preventDefault();
    void lk.tagAll();
  };
  const empty = lk.tagText.value.trim() === "";
  return (
    <form class="lookalikes__tagall" onSubmit={onSubmit}>
      <span class="lookalikes__tagfield">
        <Field
          label={t("lookalikes.tagAll.label", { count: group.size })}
          icon="tag"
          placeholder={t("lookalikes.tagAll.placeholder")}
          value={lk.tagText.value}
          onChange={(text) => (lk.tagText.value = text)}
        />
      </span>
      <Button variant="primary" disabled={empty || lk.files.value === null} onClick={() => void lk.tagAll()}>
        {t("lookalikes.tagAll")}
      </Button>
    </form>
  );
}

/** The tags already on some files of the group, with how many; a press puts the name in "Tag all". */
function TagsOnSome(): JSX.Element | null {
  const on = lk.tagsOnSome(lk.files.value ?? []);
  if (on.length === 0) return null;
  return (
    <div class="lookalikes__tags">
      <span class="hint">{t("lookalikes.tagsOnSome")}</span>
      {on.map(({ tag, count }) => {
        const name = tagById(tag)?.name;
        return name === undefined ? null : (
          <Chip key={tag} count={count} onClick={() => (lk.tagText.value = name)}>
            {name}
          </Chip>
        );
      })}
    </div>
  );
}

/** The files of the group, or a line while they are read. */
function Files({ group }: GroupPanelProps): JSX.Element {
  const rows = lk.files.value;
  if (rows === null) return <Status>{t("lookalikes.reading")}</Status>;
  return (
    <FoundTiles
      rows={rows}
      selection={lk.selection.value}
      listKey={group.id}
      aria-label={t("lookalikes.grid")}
      onClick={lk.click}
      onMove={lk.moveTo}
      onOpen={(r) => lookInLookalikes(r.id)}
      onMenu={lk.openMenu}
    />
  );
}

type FileCommand = "open" | "similar" | "takeOut" | "reveal";

/** Open, Find similar, Take out of this group, Show in Explorer: as the board's menu. Take out only for one file not the group's own. */
function fileItems(): MenuEntry<FileCommand>[] {
  const picked = lk.selectedFiles();
  const one = picked.length === 1 ? picked[0] : undefined;
  return [
    { value: "open", label: t("action.open"), hint: t("key.open") },
    {
      value: "similar",
      label: t(picked.length > 1 ? "action.findLikeThese" : "action.findSimilar"),
      hint: t("key.similar"),
    },
    "-",
    {
      value: "takeOut",
      label: t("lookalikes.takeOut"),
      active: true,
      disabled: one === undefined || !lk.canTakeOut(one.id),
    },
    "-",
    { value: "reveal", label: t("action.reveal") },
  ];
}

/** Runs a command of the menu on the files selected. */
function runFile(command: FileCommand): void {
  lk.menu.value = null;
  const picked = lk.selectedFiles();
  const first = picked[0];
  if (!first) return;
  if (command === "open") lookInLookalikes(first.id);
  else if (command === "takeOut") void lk.takeOut(first.id);
  else if (command === "reveal") void reveal(first.id).catch(complain);
  else {
    const name = picked.length === 1 ? first.name : "";
    openSimilar({ files: picked.map((r) => r.id), name, dir: 0, dirName: "", rows: picked });
  }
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
