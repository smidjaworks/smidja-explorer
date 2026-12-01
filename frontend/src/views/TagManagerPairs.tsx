// The tag manager's possible duplicates (design board 38): the pairs in the
// middle, grouped by why, and the pair chosen at the right with Merge,
// Merge the other way and Not the same. Each merge is asked first
// (TagManagerDialogs.tsx). The only markup written here is layout.

import type { JSX } from "preact";
import type { Tag, TagPair } from "../api";
import { formatNumber, t } from "../i18n";
import * as tm from "../tagmanager";
import * as pairing from "../tagpairs";
import { Button, EmptyState, GroupHeader, ListRow, type ListCell } from "../ui";
import { kindName } from "./kindText";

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

/** Up and Down choose the pair above or below. */
function onKey(event: KeyboardEvent): void {
  const by = event.key === "ArrowDown" ? 1 : event.key === "ArrowUp" ? -1 : 0;
  if (by === 0) return;
  event.preventDefault();
  pairing.step(by);
}

/** The pairs, grouped by why; a click chooses one. */
export function PairList(): JSX.Element {
  const groups = pairing.grouped(pairing.pairs.value);
  const chosen = pairing.current();
  return (
    <section class="panel tagman__list" aria-label={t("tagman.dupes")}>
      {groups.length === 0 ? (
        <EmptyState plain icon="tag" title={t("tagman.pairs.none")}>
          {t("tagman.pairs.noneBody")}
        </EmptyState>
      ) : (
        <div class="tagman__table" role="table" tabIndex={0} onKeyDown={onKey}>
          {groups.map((g) => (
            <PairGroup key={g.reason} group={g} chosen={chosen} />
          ))}
        </div>
      )}
    </section>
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
      <GroupHeader name={reasonName(group.reason)} count={formatNumber(group.pairs.length)} />
      {group.pairs.map((p) => {
        const shown = pairing.shown(p, tm.tagById);
        if (!shown) return null;
        const key = pairing.pairKey(p);
        return (
          <div key={key} role="none" class="tagman__row" onClick={() => pairing.choose(p)}>
            <ListRow
              columns={COLUMNS}
              cells={cells(p, shown)}
              selected={chosen !== undefined && pairing.pairKey(chosen) === key}
            />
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
