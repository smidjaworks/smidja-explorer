// "Tags in this view" at the foot of the sidebar (boards 32, 37 and 53):
// every tag on the files the open folder shows, confirmed or suggested,
// with two counts under a small header, grouped by kind in the kind order.
// Each kind shows its first 8, then "and N more" unfolds the rest. A click
// shows only the files with the tag confirmed or suggested, a second click
// all again; a right click opens the tag's menu. "Manage tags" ends it.
// The two counts are as wide as their numbers, under an icon each, so the
// name has the rest of the row; a name still cut short shows in full as a
// tooltip.
// The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { TagInView } from "../api";
import { titleWhenCut } from "../cut";
import * as folds from "../folds";
import { formatNumber, t } from "../i18n";
import * as s from "../state";
import { openTags } from "../tabs";
import * as tagging from "../tagging";
import { Button, Heading, Icon, ListRow, SidebarRow, type IconName, type ListCell } from "../ui";
import { kindName } from "./kindText";
import { SidebarHeading } from "./SidebarHeading";
import { onTagContextMenu } from "./TagMenu";

/** Tag, files and suggested: every row takes the table's columns, whose counts are as wide as their content. */
const COLUMNS = "subgrid";

/** A count, blank at 0; the suggested one in the lighter style. */
const countCell = (n: number, light: boolean): ListCell => ({
  text: n === 0 ? "" : <span class={light ? "sidebar__sugg" : "sidebar__conf"}>{formatNumber(n)}</span>,
  mono: true,
});

export interface InViewRowProps {
  use: TagInView;
}

/** One tag: a click filters on it confirmed or suggested, or takes it off; a right click opens its menu. */
function InViewRow({ use }: InViewRowProps): JSX.Element | null {
  const known = tagging.tagById(use.tag);
  if (!known) return null;
  const chosen = s.filter.value.tags.includes(use.tag);
  const name = (
    <button
      type="button"
      class="sidebar__tagpress"
      aria-pressed={chosen}
      onPointerEnter={(e) => titleWhenCut(e.currentTarget, known.name)}
    >
      {known.name}
    </button>
  );
  return (
    <div
      role="none"
      class="sidebar__tagrow"
      onClick={() => s.toggleTagFilter(use.tag, true)}
      onContextMenu={onTagContextMenu(use.tag)}
    >
      <ListRow
        columns={COLUMNS}
        cells={[{ text: name }, countCell(use.count, false), countCell(use.suggested, true)]}
        selected={chosen}
      />
    </div>
  );
}

export interface InViewKindProps {
  kind: string;
  tags: readonly TagInView[];
}

/** The tags of one kind under its name: the first 8, then "and N more", which unfolds the rest. */
function InViewKind({ kind, tags }: InViewKindProps): JSX.Element {
  const [all, setAll] = useState(false);
  const shown = all ? tags : tags.slice(0, tagging.IN_VIEW_FIRST);
  const more = tags.length - shown.length;
  return (
    <>
      <Heading level={4} title={kindName(kind)} />
      {shown.map((use) => (
        <InViewRow key={use.tag} use={use} />
      ))}
      {more > 0 ? (
        <span class="sidebar__more">
          <Button size="xs" variant="plain" onClick={() => setAll(true)}>
            {t("sidebar.tags.more", { count: formatNumber(more) })}
          </Button>
        </span>
      ) : null}
    </>
  );
}

/** A count's column header: its icon, named by the label and with the label as its tooltip. */
const headCell = (icon: IconName, label: string): ListCell => ({
  text: (
    <span class="sidebar__counthead" title={label}>
      <Icon name={icon} label={label} />
    </span>
  ),
});

export interface InViewTableProps {
  list: readonly TagInView[];
  title: string;
}

/** The header and the kinds; a folder opened afresh folds every kind back to its first 8. */
function InViewTable({ list, title }: InViewTableProps): JSX.Element | null {
  if (list.length === 0) return null;
  const head: ListCell[] = [
    { text: t("sidebar.tags.head.tag") },
    headCell("images", t("sidebar.tags.head.files")),
    headCell("sparkle", t("sidebar.tags.head.suggested")),
  ];
  return (
    <div class="sidebar__tags" role="table" aria-label={title} key={s.location.value?.dir.id}>
      <ListRow header columns={COLUMNS} cells={head} />
      {tagging.inViewGroups(list).map((g) => (
        <InViewKind key={g.kind} kind={g.kind} tags={g.tags} />
      ))}
    </div>
  );
}

/** The tags of the files the open folder shows, and "Manage tags" at the foot; nothing while the library has no tag. While a search is shown, the tags of its results (board 37). */
export function TagsInView(): JSX.Element | null {
  const list = tagging.inView.value;
  if (list.length === 0 && tagging.vocabulary.value.length === 0) return null;
  const title = t(s.searched.value.search.active ? "search.tagsInResults" : "sidebar.tagsInView");
  return (
    <section class="sidebar__group" aria-label={title}>
      <SidebarHeading heading="tags" title={title} />
      {folds.isFolded("tags") ? null : (
        <>
          <InViewTable list={list} title={title} />
          <SidebarRow icon="tag" label={t("tags.manage")} onClick={() => openTags()} />
        </>
      )}
    </section>
  );
}
