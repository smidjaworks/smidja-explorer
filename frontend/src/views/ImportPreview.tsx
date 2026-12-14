// The preview of an import from a folder (design board 54, panels 4 and 5;
// board 116, panel 4): the four counts as Facts, then where to and the tags;
// every subfolder name with what it becomes and its menu, beside the folders
// it copies into, and "Also tag the files already there" (board 219).
// Nothing is written before Import. The only markup written
// here is layout.

import { driveOf } from "../folderpath";
import type { JSX } from "preact";
import { useRef, useState } from "preact/hooks";
import type { FolderImport, FolderImportPlan, FolderName, FolderNameAnswer } from "../api";
import * as fi from "../folderimport";
import { formatList, formatNumber, formatSize, t } from "../i18n";
import { kindOf } from "../kinds";
import type { FactItem, Point } from "../ui";
import {
  Checkbox,
  Chip,
  Dialog,
  Facts,
  Field,
  FORM_WIDTH,
  Heading,
  PropertyList,
  SidebarRow,
  Table,
  type TableColumn,
  type TableRow,
  type MenuEntry,
  under,
} from "../ui";
import { kindLabel } from "./ImportSame";
import { MenuAt } from "./MenuAt";

export interface ImportPreviewProps {
  now: FolderImport;
  plan: FolderImportPlan;
}

/** What will happen, before anything is copied; Import waits for every name's answer. */
export function ImportPreview({ now, plan }: ImportPreviewProps): JSX.Element {
  const importSame = fi.sameAnswer.value === true;
  const count = fi.copies(plan, importSame);
  const waiting = fi.unanswered(plan, fi.answers.value);
  return (
    <Dialog
      title={t("folderImport.preview.title", { count, into: now.intoName })}
      confirm={t("folderImport.preview.go", { count })}
      confirmDisabled={waiting > 0}
      cancel={t("folderImport.back")}
      onConfirm={() => void fi.start(t("folderImport.batchLabel", { name: plan.fromName }))}
      onCancel={fi.back}
      width={FORM_WIDTH}
    >
      <div class="folder-import">
        <Facts columns={4} items={planFacts(plan, importSame, count)} />
        <AlsoTag plan={plan} importSame={importSame} />
        <PropertyList items={planItems(plan, importSame)} />
        <div class="folder-import__side">
          <Names plan={plan} waiting={waiting} />
          <Tree plan={plan} into={now.intoName} />
        </div>
      </div>
    </Dialog>
  );
}

export interface AlsoTagProps {
  plan: FolderImportPlan;
  importSame: boolean;
}

/** "Also tag the N files already in {path}", ticked at first, while some are skipped and would get a tag (board 219, 6). */
function AlsoTag({ plan, importSame }: AlsoTagProps): JSX.Element | null {
  const count = fi.toTag(plan);
  if (importSame || count === 0) return null;
  return (
    <Checkbox
      checked={fi.tagSame.value}
      label={t("folderImport.there.also", { count, path: plan.library })}
      onChange={(on) => (fi.tagSame.value = on)}
    />
  );
}

/** The bytes the copy writes. */
function bytesCopied(plan: FolderImportPlan, importSame: boolean): number {
  return plan.bytes - plan.twinsBytes - (importSame ? 0 : plan.sameBytes);
}

/** The four counts that are checked first (board 116, D5): found, skipped, copied, and the free space while it is known. */
export function planFacts(plan: FolderImportPlan, importSame: boolean, count: number): FactItem[] {
  const bytes = bytesCopied(plan, importSame);
  const skipped = importSame ? 0 : plan.same.length;
  const facts: FactItem[] = [
    {
      label: t("folderImport.plan.found"),
      value: formatNumber(plan.files),
      note: t("folderImport.fact.foundNote", { count: plan.folders, size: formatSize(plan.bytes) }),
      mono: true,
    },
    {
      label: t("folderImport.plan.skipped"),
      value: formatNumber(skipped),
      note: t("folderImport.fact.skippedNote", { path: plan.library }),
      mono: true,
    },
    { label: t("folderImport.plan.copiedLabel"), value: formatNumber(count), note: formatSize(bytes), mono: true },
  ];
  return plan.free >= 0 ? [...facts, freeFact(plan, bytes)] : facts;
}

/** The free space on Into's drive, and what is left after the copy; warned when the copy would not fit. */
function freeFact(plan: FolderImportPlan, bytes: number): FactItem {
  const drive = driveOf(plan.dest);
  const after = plan.free - bytes;
  return {
    label: drive ? t("folderImport.fact.freeOn", { drive }) : t("folderImport.fact.free"),
    value: formatSize(plan.free),
    note: t("folderImport.fact.freeNote", { size: formatSize(Math.max(after, 0)) }),
    mono: true,
    ...(after < 0 ? { tone: "warn" as const } : {}),
  };
}

/** The rest of the plan line by line: where to, twins in From, the tags. */
function planItems(plan: FolderImportPlan, importSame: boolean): { label: string; value: string; mono?: boolean }[] {
  const items = [
    {
      label: t("folderImport.into"),
      value: t("folderImport.plan.into", { path: plan.dest, count: importSame ? plan.newFoldersAll : plan.newFolders }),
      mono: true,
    },
    ...twinItems(plan),
  ];
  if (plan.tags.length > 0)
    items.push({ label: t("folderImport.plan.forAll"), value: formatList(plan.tags.map(typedName)) });
  if (plan.names.length > 0) items.push({ label: t("folderImport.plan.fromNames"), value: fromNames(plan) });
  return items;
}

/** The files twice in From: the first is copied, the others skipped. */
function twinItems(plan: FolderImportPlan): { label: string; value: string }[] {
  if (plan.twins <= 0) return [];
  return [
    {
      label: t("folderImport.plan.twinsLabel"),
      value: t("folderImport.plan.twins", { count: plan.twins, name: plan.fromName }),
    },
  ];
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
  { key: "level", label: t("folderImport.names.level"), width: "var(--column-short)" },
  { key: "becomes", label: t("folderImport.names.becomes"), width: "minmax(0, 1.6fr)" },
  { key: "files", label: t("folderImport.names.files"), width: "var(--column-count)", align: "end", mono: true },
];

/** Every subfolder name, with its level's kind, what it becomes and the files it tags. */
export function Names({ plan, waiting }: NamesProps): JSX.Element | null {
  if (plan.names.length === 0) return null;
  return (
    <div class="folder-import__table">
      <Heading
        level={4}
        title={t("folderImport.names.title")}
        count={t("folderImport.names.count", { count: plan.names.length })}
      >
        {waiting > 0 ? t("folderImport.names.waiting", { count: waiting }) : t("folderImport.names.hint")}
      </Heading>
      <div class="folder-import__scroll">
        <Table
          aria-label={t("folderImport.names.title")}
          columns={nameColumns()}
          rows={plan.names}
          draw={(n) => nameRow(n, fi.answers.value.get(fi.nameKey(n)))}
        />
      </div>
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
    setAt(box.current ? under(box.current) : null);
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
        <MenuAt
          at={at}
          label={name.name}
          items={nameItems(name)}
          onSelect={(command) => chooseFor(name, command)}
          onClose={close}
        />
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
      <Heading level={4} title={t("folderImport.tree.in", { name: into })} />
      {plan.tree.map((f, i) => (
        <SidebarRow
          key={i}
          icon="folder"
          label={f.label}
          level={f.level}
          count={formatNumber(f.files)}
          {...(f.new ? { note: t("folderImport.tree.new") } : {})}
        />
      ))}
    </div>
  );
}
