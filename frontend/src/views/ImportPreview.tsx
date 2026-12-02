// The preview of an import from a folder (design board 54, panels 4 and 5):
// what will be copied and skipped, where to, the tags; every subfolder name
// with what it becomes and its menu; the folders it copies into. Nothing is
// written before Import. The only markup written here is layout.

import type { JSX } from "preact";
import { useRef, useState } from "preact/hooks";
import type { FolderImport, FolderImportPlan, FolderName, FolderNameAnswer } from "../api";
import * as fi from "../folderimport";
import { formatSize, t } from "../i18n";
import { kindOf } from "../kinds";
import type { Point } from "../ui";
import {
  Floating,
  Chip,
  Dialog,
  EmptyState,
  Field,
  Heading,
  Menu,
  PropertyList,
  SidebarRow,
  Table,
  type TableColumn,
  type TableRow,
  type MenuEntry,
} from "../ui";
import { kindLabel } from "./FolderImport";

export interface ImportPreviewProps {
  now: FolderImport;
  plan: FolderImportPlan;
}

/** What will happen, before anything is copied; Import waits for every name's answer. */
export function ImportPreview({ now, plan }: ImportPreviewProps): JSX.Element {
  const importSame = fi.sameAnswer.value === true;
  const count = fi.copies(plan, importSame);
  const waiting = fi.unanswered(plan, fi.answers.value);
  if (count === 0) return <NothingToImport now={now} plan={plan} />;
  return (
    <Dialog
      title={t("folderImport.preview.title", { count, into: now.intoName })}
      confirm={t("folderImport.preview.go", { count })}
      confirmDisabled={waiting > 0}
      cancel={t("folderImport.back")}
      onConfirm={() => void fi.start(t("folderImport.batchLabel", { name: plan.fromName }))}
      onCancel={fi.back}
    >
      <div class="folder-import">
        <PropertyList items={planItems(plan, importSame, count)} />
        <Names plan={plan} waiting={waiting} />
        <Tree plan={plan} into={now.intoName} />
      </div>
    </Dialog>
  );
}

/** Nothing to import: every file is there already. */
function NothingToImport({ now, plan }: ImportPreviewProps): JSX.Element {
  return (
    <Dialog
      title={t("folderImport.title")}
      confirm={t("folderImport.close")}
      cancel={t("folderImport.back")}
      onConfirm={() => (fi.planOpen.value = false)}
      onCancel={fi.back}
    >
      <EmptyState plain icon="folder" title={t("folderImport.nothing.title")}>
        {t("folderImport.nothing.text", { name: now.fromName, path: plan.library })}
      </EmptyState>
    </Dialog>
  );
}

/** The bytes the copy writes. */
function bytesCopied(plan: FolderImportPlan, importSame: boolean): number {
  return plan.bytes - plan.twinsBytes - (importSame ? 0 : plan.sameBytes);
}

/** The plan line by line. */
function planItems(
  plan: FolderImportPlan,
  importSame: boolean,
  count: number,
): { label: string; value: string; mono?: boolean }[] {
  const size = formatSize(bytesCopied(plan, importSame));
  const copied =
    plan.free >= 0
      ? t("folderImport.plan.copiedFree", { count, size, free: formatSize(plan.free) })
      : t("folderImport.plan.copied", { count, size });
  const items = [
    {
      label: t("folderImport.plan.found"),
      value: t("folderImport.plan.foundValue", {
        count: plan.files,
        folders: plan.folders,
        size: formatSize(plan.bytes),
      }),
    },
    ...skippedItems(plan, importSame),
    { label: t("folderImport.plan.copiedLabel"), value: copied },
    {
      label: t("folderImport.into"),
      value: t("folderImport.plan.into", { path: plan.dest, count: importSame ? plan.newFoldersAll : plan.newFolders }),
      mono: true,
    },
  ];
  if (plan.tags.length > 0)
    items.push({ label: t("folderImport.plan.forAll"), value: plan.tags.map(typedName).join(", ") });
  if (plan.names.length > 0) items.push({ label: t("folderImport.plan.fromNames"), value: fromNames(plan) });
  return items;
}

/** The files skipped: already there, and twins in From. */
function skippedItems(plan: FolderImportPlan, importSame: boolean): { label: string; value: string }[] {
  const out: { label: string; value: string }[] = [];
  if (plan.same.length > 0 && !importSame) {
    out.push({
      label: t("folderImport.plan.skipped"),
      value: t("folderImport.plan.same", { count: plan.same.length, path: plan.library }),
    });
  }
  if (plan.twins > 0)
    out.push({
      label: t("folderImport.plan.twinsLabel"),
      value: t("folderImport.plan.twins", { count: plan.twins, name: plan.fromName }),
    });
  return out;
}

/** A tag for every file: its name, and its kind in words. */
const typedName = (tag: { name: string; kind: string }): string =>
  t("folderImport.tagWithKind", { name: tag.name, kind: t(`tags.kind.${kindOf(tag.kind)}`) });

/** How many tags the names give: those the library has, and the new ones. */
function fromNames(plan: FolderImportPlan): string {
  const tagged = plan.names.filter((n) => n.becomes !== "none");
  const made = tagged.filter((n) => n.becomes === "new").length;
  return t("folderImport.plan.namesValue", { count: tagged.length, have: tagged.length - made, made });
}

export interface NamesProps {
  plan: FolderImportPlan;
  waiting: number;
}

/** The name, its level's kind, what it becomes, the files at the right; nothing sorts, the plan's order. */
const nameColumns = (): TableColumn<"name" | "level" | "becomes" | "files">[] => [
  { key: "name", label: t("folderImport.names.name"), width: "minmax(0, 1fr)" },
  { key: "level", label: t("folderImport.names.level"), width: "90px" },
  { key: "becomes", label: t("folderImport.names.becomes"), width: "minmax(0, 1.6fr)" },
  { key: "files", label: t("folderImport.names.files"), width: "56px", align: "end", mono: true },
];

/** Every subfolder name, with its level's kind, what it becomes and the files it tags. */
function Names({ plan, waiting }: NamesProps): JSX.Element | null {
  if (plan.names.length === 0) return null;
  return (
    <div class="folder-import__table">
      <Heading
        title={t("folderImport.names.title")}
        count={t("folderImport.names.count", { count: plan.names.length })}
      >
        {waiting > 0 ? t("folderImport.names.waiting", { count: waiting }) : t("folderImport.names.hint")}
      </Heading>
      <Table
        aria-label={t("folderImport.names.title")}
        columns={nameColumns()}
        rows={plan.names}
        draw={(n) => nameRow(n, fi.answers.value.get(fi.nameKey(n)))}
      />
    </div>
  );
}

/** One name: a chip with its menu, the level's kind, what it becomes, the files; muted when it gives no tag. */
function nameRow(name: FolderName, given: FolderNameAnswer | undefined): TableRow {
  const off = given?.answer === "none" || name.becomes === "none";
  return {
    key: fi.nameKey(name),
    muted: off,
    cells: [
      { text: <NameChip name={name} given={given} /> },
      kindLabel(name.kind),
      becomesText(name, given),
      name.files,
    ],
  };
}

/** What a name becomes: the owner's answer, or what the plan says. */
export function becomesText(n: FolderName, given: FolderNameAnswer | undefined): string {
  switch (given?.answer) {
    case "none":
      return t("folderImport.becomes.notChosen");
    case "new":
      return t(`folderImport.becomes.new.${kindOf(n.kind)}`);
    case "use":
      return t(`folderImport.becomes.tag.${kindOf(n.tagKind)}`, { name: n.tagName });
    case "text":
      return t("folderImport.becomes.typed", { text: given.text });
  }
  return planned(n);
}

/** What the plan says a name becomes. */
function planned(n: FolderName): string {
  switch (n.becomes) {
    case "tag":
      return t(`folderImport.becomes.tag.${kindOf(n.kind)}`, { name: n.tagName });
    case "alias":
      return t("folderImport.becomes.alias", { name: n.tagName });
    case "new":
      return t(`folderImport.becomes.new.${kindOf(n.kind)}`);
    case "other_kind":
      return t(`folderImport.becomes.other.${kindOf(n.tagKind)}`);
  }
  return t("folderImport.notATag");
}

type NameCommand = "new" | "use" | "text" | "none";

/** The menu of a name: make a tag of the level's kind, use the tag that has the name, another tag, or Not a tag. */
function nameItems(n: FolderName): MenuEntry<NameCommand>[] {
  const items: MenuEntry<NameCommand>[] = [];
  if (n.becomes === "new" || n.becomes === "other_kind") {
    items.push({
      value: "new",
      label: t(`folderImport.menu.make.${kindOf(n.kind)}`, { name: n.name }),
      disabled: n.byAlias,
    });
  }
  if (n.tag !== 0)
    items.push({ value: "use", label: t(`folderImport.menu.use.${kindOf(n.tagKind)}`, { name: n.tagName }) });
  items.push({ value: "text", label: t("folderImport.menu.another") }, "-", {
    value: "none",
    label: t("folderImport.notATag"),
  });
  return items;
}

/** Does what the menu of a name says. */
function chooseFor(n: FolderName, command: NameCommand): void {
  if (command === "text") fi.typing.value = n;
  else fi.answer(n, { answer: command, tag: command === "use" ? n.tag : 0, text: "" });
}

export interface NameChipProps {
  name: FolderName;
  given: FolderNameAnswer | undefined;
}

/** A name as a chip, warned while it waits for an answer, with its menu. */
function NameChip({ name, given }: NameChipProps): JSX.Element {
  const box = useRef<HTMLSpanElement>(null);
  const [at, setAt] = useState<Point | null>(null);
  const close = (): void => setAt(null);
  const waits = name.becomes === "other_kind" && !given;
  const open = (): void => {
    const r = box.current?.getBoundingClientRect();
    setAt(r ? { x: r.left, y: r.bottom + 4 } : null);
  };
  return (
    <span ref={box}>
      <Chip
        warning={waits}
        {...(waits ? { warningLabel: planned(name) } : {})}
        {...(name.kind === "" ? {} : { onMenu: open })}
        menuLabel={t("folderImport.names.more", { name: name.name })}
        menuOpen={at !== null}
      >
        {name.name}
      </Chip>
      {at ? (
        <Floating at={at} onClose={close}>
          <Menu
            autoFocus
            aria-label={name.name}
            items={nameItems(name)}
            onSelect={(command) => {
              close();
              chooseFor(name, command);
            }}
            onClose={close}
          />
        </Floating>
      ) : null}
    </span>
  );
}

export interface AnotherTagProps {
  name: FolderName;
}

/** "Another tag…": a tag typed as in the tag field for one name. */
export function AnotherTag({ name }: AnotherTagProps): JSX.Element {
  const [text, setText] = useState("");
  const done = (): void => {
    fi.typing.value = null;
    if (text.trim() !== "") fi.answer(name, { answer: "text", tag: 0, text: text.trim() });
  };
  return (
    <Dialog
      title={t("folderImport.another.title", { name: name.name })}
      confirm={t("folderImport.another.use")}
      confirmDisabled={text.trim() === ""}
      cancel={t("folderImport.cancel")}
      onConfirm={done}
      onCancel={() => (fi.typing.value = null)}
    >
      <Field
        aria-label={t("folderImport.another.title", { name: name.name })}
        placeholder={t("folderImport.addTag")}
        hint={t("folderImport.tags.hint")}
        value={text}
        spellcheck={false}
        onChange={setText}
      />
    </Dialog>
  );
}

export interface TreeProps {
  plan: FolderImportPlan;
  into: string;
}

/** The folders the import copies into, under Into. */
function Tree({ plan, into }: TreeProps): JSX.Element | null {
  if (plan.tree.length === 0) return null;
  return (
    <div class="folder-import__tree">
      <span class="hint">{t("folderImport.tree.in", { name: into })}</span>
      {plan.tree.map((f, i) => (
        <SidebarRow
          key={i}
          icon="folder"
          label={f.label}
          level={f.level}
          count={f.files}
          {...(f.new ? { note: t("folderImport.tree.new") } : {})}
        />
      ))}
    </div>
  );
}
