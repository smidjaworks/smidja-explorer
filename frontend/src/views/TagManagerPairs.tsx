// The tag manager's possible duplicates (design board 38): the pairs in the
// middle, grouped by why, and the pair chosen at the right with Merge,
// Merge the other way and Not the same. Each merge is asked first
// (TagManagerDialogs.tsx). The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { Tag, TagPair } from "../api";
import { formatNumber, t } from "../i18n";
import * as tm from "../tagmanager";
import * as pairing from "../tagpairs";
import { useKeepChosen } from "../listview";
import { Button, Heading, Table, type TableColumn, type TableEmpty, type TableRow } from "../ui";
import { kindName } from "./kindText";
import { ListFind, type FindFilter } from "./ListFind";
import { shownTagName } from "../shipped";

/** What a group of pairs is called. */
const reasonName = (pair: TagPair["reason"]): string => {
  if (pair === "kind") return t("tagman.pairs.kind");
  if (pair === "alias") return t("tagman.pairs.alias");
  return t("tagman.pairs.alike");
};

/** A tag's name, with its kind when the two tags' kinds differ: the kind tells them apart. */
const named = (tag: Tag, other: Tag): string =>
  tag.type === other.type ? tag.name : t("tagman.pairs.withKind", { name: tag.name, kind: kindName(tag.type) });

/** A pair as the table lists it: the pair, its tags, and the group of its reason. */
interface PairLine {
  pair: TagPair;
  shown: pairing.Shown;
  group: pairing.PairGroup;
}

/** A pair as a row under its reason: the two tags, and the files of each. */
function pairRow({ pair: p, shown, group }: PairLine): TableRow {
  const { first, second } = shown;
  const other =
    p.reason === "alias" ? t("tagman.pairs.also", { name: second.name, alias: first.name }) : named(second, first);
  const firstName =
    p.reason === "alias"
      ? t("tagman.pairs.withKind", { name: first.name, kind: kindName(first.type) })
      : named(first, second);
  const files = t("tagman.pairs.files", { first: formatNumber(first.count), second: formatNumber(second.count) });
  return {
    key: pairing.pairKey(p),
    cells: [firstName, other, files],
    group: { key: group.reason, title: reasonName(group.reason), count: formatNumber(group.pairs.length) },
  };
}

/** The pairs' columns: the tag, the one it is like, their files at the right. */
const pairColumns = (): TableColumn<pairing.PairSort>[] => [
  { key: "tag", label: t("tagman.pairs.head.tag"), width: "minmax(0, 1fr)", sortable: true },
  { key: "like", label: t("tagman.pairs.head.like"), width: "minmax(0, 1fr)", sortable: true },
  {
    key: "files",
    label: t("tagman.pairs.head.files"),
    width: "var(--column-short)",
    align: "end",
    mono: true,
    sortable: true,
    first: "descending",
  },
];

/** The pairs' Kind filter: either tag of that kind. */
function pairFilters(): FindFilter[] {
  const kinds = [
    { value: "", label: t("tagman.pairs.anyKind") },
    ...tm.kindOrder().map((k) => ({ value: k, label: kindName(k) })),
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

/** The pairs the table lists, group after group, each with the tags it joins. */
function pairLines(): PairLine[] {
  return pairing.grouped(pairing.pairs.value).flatMap((group) =>
    group.pairs.flatMap((pair) => {
      const shown = pairing.shown(pair, tm.tagById);
      return shown ? [{ pair, shown, group }] : [];
    }),
  );
}

/** The pairs, grouped by why under one header, with the find over them; a click or the arrow keys choose one. */
export function PairList(): JSX.Element {
  useEffect(() => pairing.list.restore(), []);
  const lines = pairLines();
  const chosen = pairing.current();
  const key = chosen === undefined ? "" : pairing.pairKey(chosen);
  useKeepChosen(
    lines,
    (l) => pairing.pairKey(l.pair) === key,
    (l) => pairing.choose(l.pair),
    [pairing.list.find.value, pairing.list.filters.value, pairing.list.sort.value],
  );
  return (
    <section class="panel tagman__list" aria-label={t("tagman.alike")}>
      <ListFind
        scope="tagManager"
        label={t("tagman.pairs.find")}
        text={pairing.list.find.value}
        onText={(v) => (pairing.list.find.value = v)}
        filters={pairFilters()}
      />
      <Table
        aria-label={t("tagman.alike")}
        columns={pairColumns()}
        rows={lines}
        draw={pairRow}
        sort={pairing.list.sort.value}
        onSort={(k, dir) => pairing.list.press(k, dir)}
        chosen={key}
        onChoose={(l) => pairing.choose(l.pair)}
        empty={noPairs()}
        onEmptyAction={() => void (pairing.list.find.value = "")}
      />
    </section>
  );
}

/** No pair at all, or none the find and the filter keep. */
function noPairs(): TableEmpty {
  if (pairing.pairs.value.length === 0) return { title: t("tagman.pairs.none"), body: t("tagman.pairs.noneBody") };
  const find = pairing.list.find.value.trim();
  if (find === "") return { title: t("tagman.pairs.noneKept"), body: t("tagman.pairs.noMatchBody") };
  return {
    title: t("tagman.pairs.noMatch", { text: find }),
    body: t("tagman.pairs.noMatchBody"),
    action: t("list.clearFind"),
  };
}

export interface PairTagProps {
  tag: Tag;
}

/** One tag of the pair: its name, kind and files. */
function PairTag({ tag }: PairTagProps): JSX.Element {
  return (
    <div class="tagman__choice">
      <Heading title={shownTagName(tag)} />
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

/** Two kinds (ADR 0049 §8): "Not the same" first; the merge only with a change of kind, into the medium if one is, else the one on more files. No plain merge. */
function AcrossKinds({ pair }: PairActionsProps): JSX.Element {
  const { keep, other } = pairing.keeper(pair);
  return (
    <div class="tagman__row-actions">
      <Button size="sm" onClick={() => void pairing.notTheSame()}>
        {t("tagman.pairs.notSame")}
      </Button>
      <Button size="sm" variant="quiet" onClick={() => void tm.changeKindAndMerge(other.id, keep.id)}>
        {t("tagman.pairs.kindMerge", { name: keep.name, kind: kindName(keep.type) })}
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
      <section class="panel tagman__panel" aria-label={t("tagman.alike")}>
        <span class="tagman__note">{t("tagman.pairs.about")}</span>
      </section>
    );
  }
  return (
    <section class="panel tagman__panel" aria-label={t("tagman.alike")}>
      <div class="tagman__tag">
        <PairTag tag={shown.first} />
        <PairTag tag={shown.second} />
        {shown.first.type === shown.second.type ? <SameKind pair={shown} /> : <AcrossKinds pair={shown} />}
        <span class="tagman__note">{t("tagman.pairs.about")}</span>
      </div>
    </section>
  );
}
