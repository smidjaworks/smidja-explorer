// The duplicates (design board 12, ADR 0043): a tab of its own, like the
// tag manager. The bar with the count and "Look again"; the groups at the
// left, the same file first, 20 at a time; the group chosen at the right
// (DuplicatesGroup.tsx). Escape closes it. The only markup written here is
// layout.

import type { JSX } from "preact";
import type { DuplicateGroup } from "../api";
import * as dupes from "../duplicates";
import { formatNumber, formatSize, t } from "../i18n";
import { closeDuplicates, duplicatesShown } from "../tabs";
import { Button, EmptyState, GroupHeader, ListRow, Status } from "../ui";
import { GroupPanel, RemoveDialog } from "./DuplicatesGroup";
import { Problem } from "./Problem";
import { escapeCloses, useTakesKeys } from "./takesKeys";

/** The kept copy's name, the copies, the kept copy's size. Every row shares them. */
const COLUMNS = "minmax(0, 1fr) 56px 64px";

/** Escape goes back. */
const onKey = escapeCloses(closeDuplicates);

/** The duplicates over the browser while their tab is shown, or nothing. */
export function Duplicates(): JSX.Element | null {
  return duplicatesShown() ? <OpenDuplicates /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenDuplicates(): JSX.Element {
  const root = useTakesKeys(onKey);
  return (
    <div class="tagman dupes" ref={root} tabIndex={-1}>
      <Bar />
      <Problem />
      <Body />
      <RemoveDialog />
    </div>
  );
}

/** The title, how many groups there are, and "Look again". */
function Bar(): JSX.Element {
  const list = dupes.groups.value;
  return (
    <div class="panel tagman__bar dupes__bar">
      <span class="tagman__title">{t("dupes.title")}</span>
      {list && list.length > 0 ? <span class="hint">{t("dupes.summary", { count: dupes.total.value })}</span> : null}
      <span class="dupes__push">
        <Button size="sm" disabled={list === null} onClick={() => void dupes.lookAgain()}>
          {t("dupes.lookAgain")}
        </Button>
      </span>
    </div>
  );
}

/** While the groups are looked for, when there is none, or the list and the group chosen. */
function Body(): JSX.Element {
  const list = dupes.groups.value;
  if (list === null) {
    return (
      <div class="panel dupes__state">
        <Status>{t("dupes.looking")}</Status>
      </div>
    );
  }
  const group = dupes.current();
  if (!group) {
    return (
      <div class="panel dupes__state">
        <EmptyState plain icon="images" title={t("dupes.none")}>
          {t("dupes.noneBody")}
        </EmptyState>
      </div>
    );
  }
  return (
    <div class="tagman__body dupes__body">
      <GroupList groups={list} chosen={dupes.keyOf(group)} />
      <GroupPanel key={dupes.keyOf(group)} group={group} />
    </div>
  );
}

export interface GroupListProps {
  groups: readonly DuplicateGroup[];
  /** The key of the group shown at the right. */
  chosen: number;
}

/** The groups read so far, the same file first, and "Show 20 more" while there are more. */
function GroupList({ groups, chosen }: GroupListProps): JSX.Element {
  const exact = groups.filter((g) => g.exact);
  const near = groups.filter((g) => !g.exact);
  const left = dupes.total.value - groups.length;
  return (
    <section class="panel dupes__list" aria-label={t("dupes.groups")}>
      {exact.length > 0 ? (
        <GroupRows name={t("dupes.exact")} note={t("dupes.exact.note")} groups={exact} chosen={chosen} />
      ) : null}
      {near.length > 0 ? (
        <GroupRows name={t("dupes.near")} note={t("dupes.near.note")} groups={near} chosen={chosen} />
      ) : null}
      {left > 0 ? (
        <span class="dupes__more">
          <Button variant="plain" size="sm" onClick={() => void dupes.more()}>
            {t("dupes.more", { count: Math.min(left, dupes.PAGE) })}
          </Button>
        </span>
      ) : null}
    </section>
  );
}

export interface GroupRowsProps {
  name: string;
  note: string;
  groups: readonly DuplicateGroup[];
  chosen: number;
}

/** One kind of group under its header. */
function GroupRows({ name, note, groups, chosen }: GroupRowsProps): JSX.Element {
  return (
    <div class="dupes__kind" role="table" aria-label={name}>
      <GroupHeader name={name} note={note} sticky />
      {groups.map((g) => (
        <GroupRow key={dupes.keyOf(g)} group={g} selected={dupes.keyOf(g) === chosen} />
      ))}
    </div>
  );
}

export interface GroupRowProps {
  group: DuplicateGroup;
  selected: boolean;
}

/** One group: the copy suggested to keep, how many copies, and its size. A click or Enter shows it. */
function GroupRow({ group, selected }: GroupRowProps): JSX.Element {
  const kept = group.copies.find((c) => c.id === group.keep) ?? group.copies[0];
  const name = kept?.row.name ?? "";
  const show = (): void => dupes.choose(dupes.keyOf(group));
  const onKeyDown = (e: KeyboardEvent): void => {
    if (e.key !== "Enter" && e.key !== " ") return;
    e.preventDefault();
    show();
  };
  const cells = [
    name,
    { text: formatNumber(group.copies.length), mono: true },
    { text: formatSize(kept?.row.size ?? 0), mono: true },
  ];
  return (
    <div class="tagman__row" tabIndex={0} aria-label={t("dupes.choose", { name })} onClick={show} onKeyDown={onKeyDown}>
      <ListRow columns={COLUMNS} cells={cells} selected={selected} />
    </div>
  );
}
