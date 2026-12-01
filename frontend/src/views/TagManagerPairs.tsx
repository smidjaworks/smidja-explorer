// The tag manager's possible duplicates (design board 38): the pairs in the
// middle, grouped by why, and the pair chosen at the right with Merge,
// Merge the other way and Not the same. Each merge is asked first
// (TagManagerDialogs.tsx). The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { Tag, TagPair } from "../api";
import { formatNumber, t } from "../i18n";
import * as tm from "../tagmanager";
import * as pairing from "../tagpairs";
import { focusChosen, headCells, onListKey, useKeepChosen, type Heading as Column } from "../listview";
import { Button, EmptyState, Heading, ListRow, type ListCell } from "../ui";
import { kindName } from "./kindText";
import { ListFind, NoMatch, type FindFilter } from "./ListFind";

/** The first tag, the second, and their files. */
const COLUMNS = "minmax(0, 1fr) minmax(0, 1fr) 84px";

/** What a group of pairs is called. */
const reasonName = (pair: TagPair["reason"]): string => {
  if (pair === "kind") return t("tagman.pairs.kind");
  if (pair === "alias") return t("tagman.pairs.alias");
  return t("tagman.pairs.alike");
};

/** A tag's name, with its kind when the two tags' kinds differ: the kind tells them apart. */
const named = (tag: Tag, other: Tag): string =>
  tag.type === other.type ? tag.name : t("tagman.pairs.withKind", { name: tag.name, kind: kindName(tag.type) });

/** A pair as a row: the two tags, and the files of each. */
function cells(p: TagPair, shown: pairing.Shown): ListCell[] {
  const { first, second } = shown;
  const other =
    p.reason === "alias" ? t("tagman.pairs.also", { name: second.name, alias: first.name }) : named(second, first);
  const firstName =
    p.reason === "alias"
      ? t("tagman.pairs.withKind", { name: first.name, kind: kindName(first.type) })
      : named(first, second);
  const files = t("tagman.pairs.files", { first: formatNumber(first.count), second: formatNumber(second.count) });
  return [{ text: firstName }, { text: other }, { text: files, mono: true }];
}

/** The pairs' headings: the tag, the one it is like, their files. */
const headings = (): Column<pairing.PairSort>[] => [
  { label: t("tagman.pairs.head.tag"), key: "tag" },
  { label: t("tagman.pairs.head.like"), key: "like" },
  { label: t("tagman.pairs.head.files"), key: "files", first: "descending", mono: true },
];

/** The pairs' Kind filter: either tag of that kind. */
function pairFilters(): FindFilter[] {
  const kinds = [
    { value: "", label: t("tagman.pairs.anyKind") },
    ...tm.KINDS.map((k) => ({ value: k, label: kindName(k) })),
  ];
  return [
    {
      label: t("tagman.filter.kind"),
      value: pairing.list.filters.value.kind,
      options: kinds,
      onChange: (v) => pairing.list.filter("kind", v),
    },
  ];
}

/** The pairs, grouped by why, with the find over them; a click or the arrow keys choose one. */
export function PairList(): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => pairing.list.restore(), []);
  const groups = pairing.grouped(pairing.pairs.value);
  const chosen = pairing.current();
  const rows = groups.flatMap((g) => [...g.pairs]);
  const at = rows.findIndex((p) => chosen !== undefined && pairing.pairKey(p) === pairing.pairKey(chosen));
  useKeepChosen(rows, (p) => chosen !== undefined && pairing.pairKey(p) === pairing.pairKey(chosen), pairing.choose, [
    pairing.list.find.value,
    pairing.list.filters.value,
    pairing.list.sort.value,
  ]);
  const onKey = (e: KeyboardEvent): void => {
    if (onListKey(e, rows, at, pairing.choose)) focusChosen(box.current);
  };
  const find = pairing.list.find.value;
  return (
    <section class="panel tagman__list" aria-label={t("tagman.dupes")}>
      <ListFind
        label={t("tagman.pairs.find")}
        text={find}
        onText={(v) => (pairing.list.find.value = v)}
        filters={pairFilters()}
      />
      <div class="tagman__table" role="table" ref={box} onKeyDown={onKey}>
        <ListRow header columns={COLUMNS} cells={headCells(headings(), pairing.list)} />
        {groups.map((g) => (
          <PairGroup key={g.reason} group={g} chosen={chosen} />
        ))}
      </div>
      {groups.length > 0 ? null : <NoPairs />}
    </section>
  );
}

/** No pair at all, or none the find and the filter keep. */
function NoPairs(): JSX.Element {
  const find = pairing.list.find.value.trim();
  if (pairing.pairs.value.length === 0) {
    return (
      <EmptyState plain icon="tag" title={t("tagman.pairs.none")}>
        {t("tagman.pairs.noneBody")}
      </EmptyState>
    );
  }
  const clear = (): void => void (pairing.list.find.value = "");
  return (
    <NoMatch
      icon="tag"
      title={find ? t("tagman.pairs.noMatch", { text: find }) : t("tagman.pairs.noneKept")}
      {...(find ? { onClear: clear } : {})}
    >
      {t("tagman.pairs.noMatchBody")}
    </NoMatch>
  );
}

export interface PairGroupProps {
  group: pairing.PairGroup;
  chosen: TagPair | undefined;
}

/** One reason's heading and its pairs. */
function PairGroup({ group, chosen }: PairGroupProps): JSX.Element {
  return (
    <div role="rowgroup">
      <Heading level={4} title={reasonName(group.reason)} count={formatNumber(group.pairs.length)} />
      {group.pairs.map((p) => {
        const shown = pairing.shown(p, tm.tagById);
        if (!shown) return null;
        const key = pairing.pairKey(p);
        return (
          <div
            key={key}
            role="none"
            class="tagman__row"
            tabIndex={selectedPair(chosen, key) ? 0 : -1}
            data-chosen={selectedPair(chosen, key)}
            onClick={() => pairing.choose(p)}
          >
            <ListRow columns={COLUMNS} cells={cells(p, shown)} selected={selectedPair(chosen, key)} />
          </div>
        );
      })}
    </div>
  );
}

export interface PairTagProps {
  tag: Tag;
}

/** One tag of the pair: its name, kind and files. */
function PairTag({ tag }: PairTagProps): JSX.Element {
  return (
    <div class="tagman__choice">
      <span class="tagman__title">{tag.name}</span>
      <span class="tagman__note">
        {t("tagman.pairs.tag", { kind: kindName(tag.type), count: tag.count, suggested: formatNumber(tag.suggested) })}
      </span>
    </div>
  );
}

export interface PairActionsProps {
  pair: pairing.Shown;
}

/** Two tags of one kind: the merges either way, then "Not the same". */
function SameKind({ pair }: PairActionsProps): JSX.Element {
  const { keep, other } = pairing.keeper(pair);
  return (
    <div class="tagman__row-actions">
      <Button size="sm" onClick={() => void tm.merge(keep, other.id)}>
        {t("tagman.pairs.mergeInto", { name: keep.name })}
      </Button>
      <Button size="sm" variant="quiet" onClick={() => void tm.merge(other, keep.id)}>
        {t("tagman.pairs.mergeInto", { name: other.name })}
      </Button>
      <Button size="sm" variant="plain" onClick={() => void pairing.notTheSame()}>
        {t("tagman.pairs.notSame")}
      </Button>
    </div>
  );
}

/** Two kinds (ADR 0049 §8): "Not the same" first; the merge only with a change of kind, into the one on more files. No plain merge. */
function AcrossKinds({ pair }: PairActionsProps): JSX.Element {
  const { keep, other } = pairing.keeper(pair);
  return (
    <div class="tagman__row-actions">
      <Button size="sm" onClick={() => void pairing.notTheSame()}>
        {t("tagman.pairs.notSame")}
      </Button>
      <Button size="sm" variant="quiet" onClick={() => void tm.changeKindAndMerge(other.id, keep.id)}>
        {t("tagman.pairs.kindMerge")}
      </Button>
    </div>
  );
}

/** The pair chosen, with the merges either way and "Not the same"; or what the list is. */
export function PairPanel(): JSX.Element {
  const p = pairing.current();
  const shown = p ? pairing.shown(p, tm.tagById) : undefined;
  if (!shown) {
    return (
      <section class="panel tagman__panel" aria-label={t("tagman.dupes")}>
        <span class="tagman__note">{t("tagman.pairs.about")}</span>
      </section>
    );
  }
  return (
    <section class="panel tagman__panel" aria-label={t("tagman.dupes")}>
      <div class="tagman__tag">
        <PairTag tag={shown.first} />
        <PairTag tag={shown.second} />
        {shown.first.type === shown.second.type ? <SameKind pair={shown} /> : <AcrossKinds pair={shown} />}
        <span class="tagman__note">{t("tagman.pairs.about")}</span>
      </div>
    </section>
  );
}

/** Whether the pair of this key is the one chosen. */
const selectedPair = (chosen: TagPair | undefined, key: string): boolean =>
  chosen !== undefined && pairing.pairKey(chosen) === key;
