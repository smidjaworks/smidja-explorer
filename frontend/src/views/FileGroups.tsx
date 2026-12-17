// The file groups (board 257): the files of a group in a popover at its
// tile, and the question which file is shown when some are grouped by hand.
// The only markup written here is layout.

import type { JSX } from "preact";
import * as api from "../api";
import * as groups from "../filegroups";
import { formatSize, formatLanguageName, t } from "../i18n";
import { row } from "../rows";
import { Button, Dialog, MenuButton, Popover, Status, Table, type TableColumn, type TableRow } from "../ui";

/** The width the popover takes. */
const WIDTH = 520;

/** What a file of a group is, in words: "Shown", "Subtitles, English". */
export function partText(f: api.GroupFile): string {
  if (f.role !== "subtitle" || f.label === "") return t(`group.role.${f.role}`);
  return t("group.role.subtitleOf", { label: labelText(f.label) });
}

/** A part's label: a language by its name, with what follows it as the file's name spells it. */
export function labelText(label: string): string {
  const [first = "", ...rest] = label.split(".");
  return [/^[a-z]{2,3}(-[a-z0-9]+)*$/i.test(first) ? formatLanguageName(first) : first, ...rest].join(" ");
}

type PartColumn = "name" | "what" | "size";

const columns = (): readonly TableColumn<PartColumn>[] => [
  { key: "name", label: t("group.col.name") },
  { key: "what", label: t("group.col.what"), width: "max-content" },
  { key: "size", label: t("group.col.size"), width: "max-content", align: "end", mono: true },
];

const drawPart = (f: api.GroupFile): TableRow => ({
  key: f.id,
  cells: [f.name, partText(f), formatSize(f.size)],
});

/** Show in Explorer and Ungroup, of a whole group. */
export function GroupActions({ lead }: { lead: number }): JSX.Element {
  return (
    <>
      <Button size="sm" onClick={() => void groups.reveal(lead)}>
        {t("action.reveal")}
      </Button>
      <Button size="sm" onClick={() => void groups.ungroup([lead])}>
        {t("group.ungroup")}
      </Button>
    </>
  );
}

/** The files of the group whose number was pressed, or nothing. */
export function GroupFiles(): JSX.Element | null {
  const open = groups.opened.value;
  if (!open) return null;
  const { group } = open;
  return (
    <Popover
      autoFocus
      title={t("group.title")}
      closeLabel={t("group.close")}
      width={WIDTH}
      at={open.at}
      onClose={groups.close}
      footer={group ? <GroupActions lead={group.lead} /> : undefined}
    >
      {group ? (
        <Table
          aria-label={t("group.title")}
          columns={columns()}
          rows={group.files}
          draw={drawPart}
          onOpen={(f) => void groups.openFile(f.id)}
        />
      ) : (
        <Status>{t("group.reading")}</Status>
      )}
    </Popover>
  );
}

/** The name of a file picked, as far as its row is read. */
const nameOf = (id: number): string => row(id)?.name ?? "";

/** Group {count} files as one?, with the file shown to pick; or nothing. */
export function GroupDialog(): JSX.Element | null {
  const asked = groups.asking.value;
  if (!asked) return null;
  return (
    <Dialog
      title={t("group.ask.title", { count: asked.files.length })}
      confirm={t("group.ask.confirm")}
      cancel={t("group.ask.cancel")}
      onCancel={groups.cancel}
      onConfirm={() => void groups.confirm()}
    >
      <p>{t("group.ask.body")}</p>
      <MenuButton
        label={t("group.ask.shown")}
        value={nameOf(asked.lead)}
        items={asked.files.map((f) => ({ value: f, label: nameOf(f), checked: f === asked.lead }))}
        onSelect={groups.show}
        fill
      />
    </Dialog>
  );
}
