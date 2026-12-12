// Several tags picked in the tag manager (board 74): in place of one tag's
// fields, the tags with their files and other names, the name to keep,
// what the merge will do, and the one button. The panel's words are the
// confirmation: no dialog follows the press, the toast has Undo. A right
// click on a picked row opens the same choices. The only markup written
// here is layout.

import type { JSX } from "preact";
import type { Tag } from "../api";
import { handle, run, type CommandId } from "../commands";
import { formatList, formatNumber, t, textFor } from "../i18n";
import * as tm from "../tagmanager";
import * as picks from "../tagpicks";
import {
  Banner,
  Button,
  Field,
  Heading,
  MenuButton,
  type Point,
  PropertyList,
  Table,
  type MenuEntry,
  type PropertyItem,
  type TableColumn,
} from "../ui";
import { commandItem } from "./commandLines";
import { kindName } from "./kindText";
import { MenuAt } from "./MenuAt";
import { takeFocus } from "../ui/focus";

/** The panel's button, which "Merge the N picked…" of the menu moves the focus to. */
const BUTTON = "tagman__merge-picked";

/** The panel of the tags picked; with fewer than two, nothing. */
export function PickedPanel(): JSX.Element | null {
  const list = picks.pickedTags();
  const into = picks.kept(list);
  if (!into) return null;
  const kinds = picks.kindsOf(list);
  const summary = t("tagman.picked", { count: list.length, total: tm.tags.value.length });
  return (
    <section class="panel tagman__panel" aria-label={summary}>
      <div class="tagman__tag">
        <Heading title={summary}>{t("tagman.pickedBody")}</Heading>
        <PickedTable list={list} />
        {kinds.length > 1 ? (
          <Banner tone="warn">
            {t("tagman.mergePicked.kinds", { count: kinds.length, kinds: formatList(kinds.map(kindName)) })}
          </Banner>
        ) : (
          <>
            <KeepName list={list} into={into} />
            <After list={list} into={into} />
          </>
        )}
        <MergeButton list={list} oneKind={kinds.length === 1} />
      </div>
    </section>
  );
}

export interface PickedListProps {
  list: readonly Tag[];
}

/** The columns of the tags picked: the tag, its other names, its files. */
const pickedColumns = (): TableColumn<"name" | "aliases" | "files">[] => [
  { key: "name", label: t("tagman.head.tag"), width: "minmax(0, 1fr)" },
  { key: "aliases", label: t("tagman.head.aliases"), width: "minmax(0, 1fr)" },
  { key: "files", label: t("tagman.head.files"), width: "var(--column-count)", align: "end", mono: true },
];

/** The tags picked, most files first. */
function PickedTable({ list }: PickedListProps): JSX.Element {
  return (
    <Table
      aria-label={t("tagman.picked.table")}
      columns={pickedColumns()}
      rows={list}
      draw={(tag) => ({
        key: tag.id,
        cells: [tag.name, formatList((tag.otherNames ?? []).map((a) => a.text)), formatNumber(tag.count)],
      })}
    />
  );
}

export interface KeptProps {
  list: readonly Tag[];
  into: Tag;
}

/** The value of "Another name…" in the picker. */
const OTHER = -1;

/** "Keep the name": each name picked, with its files, and "Another name…", which opens a field. */
function KeepName({ list, into }: KeptProps): JSX.Element {
  const typing = picks.otherName.value !== null;
  const items: MenuEntry<number>[] = [
    ...list.map((tag) => ({
      value: tag.id,
      label: tag.name,
      hint: t("tagman.keepName.files", { count: tag.count }),
      checked: !typing && tag.id === into.id,
    })),
    "-",
    { value: OTHER, label: t("tagman.keepName.other"), checked: typing },
  ];
  const choose = (id: number): void => {
    if (id !== OTHER) return picks.keep(id);
    picks.typeName("");
    queueMicrotask(() => takeFocus(document.querySelector<HTMLInputElement>(".tagman__other-name input")));
  };
  return (
    <div class="tagman__choice">
      <span class="tagman__note">{t("tagman.keepName")}</span>
      <MenuButton
        value={typing ? t("tagman.keepName.other") : into.name}
        menuLabel={t("tagman.keepName")}
        items={items}
        onSelect={choose}
      />
      {typing ? <OtherName list={list} into={into} /> : null}
    </div>
  );
}

/** The name typed for the tag kept; one another tag of the kind has is offered to be picked too. */
function OtherName({ list, into }: KeptProps): JSX.Element {
  const taken = picks.takenBy(list) ?? picks.refusedBy.value ?? undefined;
  const name = picks.finalName(list);
  const problem = taken ? takenText(taken) : undefined;
  return (
    <div class="tagman__other-name tagman__choice">
      <Field
        aria-label={t("tagman.keepName")}
        spellcheck={false}
        value={picks.otherName.value ?? ""}
        hint={t("tagman.keepName.hint", { count: list.length, name: name === "" ? into.name : name })}
        {...(problem ? { error: problem } : {})}
        onChange={picks.typeName}
      />
      {taken ? (
        <div class="tagman__row-actions">
          <Button size="sm" onClick={() => picks.pickToo(taken)}>
            {t("tagman.pickToo", { name: taken.name })}
          </Button>
        </div>
      ) : null}
    </div>
  );
}

/** "“shogun” is a character tag already, on 4 files", or on no file. */
function takenText(tag: Tag): string {
  const kind = textFor(`tags.kindWord.${tag.type}`) ?? tag.type;
  if (tag.count === 0) return t("tagman.keepName.takenNone", { name: tag.name, kind });
  return t("tagman.keepName.taken", { name: tag.name, kind, count: tag.count });
}

/** What the merge will do: files, other names, series, description, suggestions. */
function After({ list, into }: KeptProps): JSX.Element {
  const name = picks.finalName(list);
  const after = picks.afterMerge(list, into, name);
  const rows: PropertyItem[] = [
    {
      label: t("tagman.after.files"),
      value: after.files === 0 ? t("tagman.after.filesNone") : t("tagman.after.filesValue", { count: after.files }),
    },
    { label: t("tagman.after.names"), value: t("tagman.after.namesValue", { names: formatList(after.names), name }) },
  ];
  if (after.series !== null && after.series.length > 0)
    rows.push({
      label: t("tagman.after.series"),
      value: t("tagman.after.seriesValue", { series: formatList(after.series), count: list.length }),
    });
  rows.push({
    label: t("tagman.after.description"),
    value: after.description
      ? t("tagman.after.descriptionValue", { name: after.description.name })
      : t("tagman.after.descriptionNone"),
  });
  if (after.suggested > 0)
    rows.push({
      label: t("tagman.after.suggested"),
      value: t("tagman.after.suggestedValue", { count: after.suggested }),
    });
  return (
    <div class="tagman__choice">
      <span class="tagman__note">{t("tagman.after")}</span>
      <PropertyList items={rows} />
    </div>
  );
}

export interface MergeButtonProps {
  list: readonly Tag[];
  oneKind: boolean;
}

/** "Merge 3 tags into “raiden shogun”", and that it is one step; tags of two kinds disable it. */
function MergeButton({ list, oneKind }: MergeButtonProps): JSX.Element {
  const count = list.length;
  const blocked = !oneKind || picks.takenBy(list) !== undefined;
  const builtin = list.some((tag) => tag.builtin !== ""); // the app's own tag merges into none (board 232)
  const label = oneKind
    ? t("tagman.mergePicked", { count, name: picks.finalName(list) })
    : t("tagman.mergePicked.plain", { count });
  return (
    <div class="tagman__merge">
      <span class={BUTTON}>
        <Button
          size="sm"
          variant="primary"
          disabled={blocked || builtin}
          {...(builtin ? { reason: t("nsfw.appTag") } : {})}
          onClick={() => void picks.mergePicked()}
        >
          {label}
        </Button>
      </span>
      <Button size="sm" onClick={picks.clear}>
        {t("selection.clear")}
      </Button>
      {oneKind ? <span class="tagman__note">{t("tagman.mergePicked.note", { count })}</span> : null}
    </div>
  );
}

/** Moves the focus to the panel's button. */
const focusButton = (): void => {
  queueMicrotask(() => takeFocus(document.querySelector<HTMLButtonElement>(`.${BUTTON} button`)));
};

/** Opens the menu of a picked row at the pointer, or at the row for the menu key; another row's does nothing. */
export function openPickedMenu(tag: Tag, at: Point, event: Event): void {
  if (!picks.picked.value.has(tag.id) || picks.pickedTags().length < 2) return;
  event.preventDefault();
  picks.openMenu({}, at);
}

/** What the menu of a picked row runs: the commands of the tags picked (commands.ts). */
type PickedCommand = CommandId<"tagPicks">;

/** What the menu does: the merge is the panel's button, which takes the focus, greyed while the tags picked are of two kinds; Clear picks none. */
handle("tagPicks", {
  merge: { run: focusButton, enabled: () => picks.kindsOf(picks.pickedTags()).length <= 1 },
  clear: picks.clear,
});

/** The menu of a picked row: what the panel does, for the pointer as for the keyboard. */
export function PickedMenu(): JSX.Element | null {
  const open = picks.menu.value;
  if (!open) return null;
  const items: MenuEntry<PickedCommand>[] = [
    commandItem("tagPicks", "merge", {
      label: t("tagman.picked.merge", { count: picks.pickedTags().length }),
      active: true,
    }),
    "-",
    commandItem("tagPicks", "clear"),
  ];
  return (
    <MenuAt
      at={open.at}
      label={t("tagman.picked.menu")}
      items={items}
      onSelect={(command) => run("tagPicks", command)}
      onClose={picks.closeMenu}
    />
  );
}

/** Whether the tag manager's panel shows the tags picked rather than one tag. */
export const showsPicked = (): boolean => tm.isTagLine(tm.shown.value) && picks.pickedTags().length >= 2;
