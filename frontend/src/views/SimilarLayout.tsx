// Find similar by layout (board 221): Alike by beside the scope, Content
// greyed with its reason while the image model cannot run; and Why it is
// here (I) for a file found by layout, the two layouts side by side with
// the cells they differ in most outlined. The only markup written here is
// layout.

import type { JSX } from "preact";
import type { SimilarBy } from "../api";
import { blockOf } from "../findsimilar";
import { formatPercent, t } from "../i18n";
import * as similar from "../similar";
import { Banner, Button, COLUMN_LG, LayoutMap, Popover, SegmentedControl, type SegmentOption } from "../ui";
import { offHint } from "./similarText";

/** The side of a layout map in Why it is here, as the board draws it. */
export const WHY_MAP = 140;

export interface AlikeByProps {
  tab: number;
  search: similar.SimilarSearch;
}

/** Content and Layout, Content greyed with its reason while the image model cannot run on the files asked about. */
function byOptions(files: readonly number[]): SegmentOption<SimilarBy>[] {
  const block = blockOf(files);
  return [
    block === undefined
      ? { value: "content", label: t("similar.by.content"), title: t("similar.by.content.title") }
      : { value: "content", label: t("similar.by.content"), title: offHint(block), disabled: true },
    { value: "layout", label: t("similar.by.layout"), title: t("similar.by.layout.title") },
  ];
}

/** Alike by: Content or Layout (board 221), for a plain search of files of the library. */
export function AlikeBy({ tab, search }: AlikeByProps): JSX.Element | null {
  if (!similar.offersBy(search)) return null;
  return (
    <span class="similar__by">
      {t("similar.by.label")}
      <SegmentedControl
        aria-label={t("similar.by.label")}
        options={byOptions(search.files)}
        value={search.by ?? "content"}
        onChange={(by) => void similar.setBy(tab, by)}
      />
    </span>
  );
}

/** "Layout 91 %": a file's layout likeness as its tile's badge. */
export const layoutBadge = (score: number): string => t("similar.layout.badge", { percent: formatPercent(score) });

/** Opens Why it is here for the file under the cursor of a tab that looks by layout, under its tile. */
export function whyCursor(tab: number): void {
  const search = similar.searchOf(tab);
  const at = search?.found?.files[search.selection.cursor];
  if (!search || !at) return;
  const tile = document.querySelector(`.similar__panel [data-file="${at.id}"]`);
  const box = tile?.getBoundingClientRect();
  void similar.openLayoutWhy(
    tab,
    at.id,
    box ? { x: box.left, y: box.bottom } : { x: window.innerWidth / 2, y: window.innerHeight / 3 },
  );
}

/** Whether the tab looks by layout and has a file under the cursor: I says why it is here. */
export function canWhy(tab: number): boolean {
  const search = similar.searchOf(tab);
  return search?.by === "layout" && search.found?.files[search.selection.cursor] !== undefined;
}

export interface LayoutWhyProps {
  tab: number;
}

/** The names the sentence and the maps give: the file found, and the file asked about or "These files". */
function namesOf(search: similar.SimilarSearch, file: number): { name: string; other: string } {
  const name = search.found?.files.find((f) => f.id === file)?.name ?? "";
  const other = search.files.length === 1 ? search.name : t("similar.layout.theseFiles");
  return { name, other };
}

/** Why it is here (I) by layout, while it is open on this tab: the sentence, the two maps, where they differ, and Find similar by content. */
export function LayoutWhy({ tab }: LayoutWhyProps): JSX.Element | null {
  const open = similar.layoutWhy.value;
  const search = similar.searchOf(tab);
  if (!open || open.tab !== tab || !search) return null;
  const { name, other } = namesOf(search, open.file);
  const content = blockOf(search.files) === undefined;
  const byContent = (): void => {
    similar.closeLayoutWhy();
    void similar.setBy(tab, "content");
  };
  const footer = (
    <Button size="sm" variant="plain" disabled={!content} onClick={byContent}>
      {t("similar.layout.byContent")}
    </Button>
  );
  return (
    <Popover
      title={t("similar.layout.whyHere")}
      width={COLUMN_LG}
      at={open.at}
      autoFocus
      closeLabel={t("similar.layout.whyClose")}
      onClose={similar.closeLayoutWhy}
      footer={footer}
    >
      <WhyBody open={open} name={name} other={other} many={search.files.length > 1} />
    </Popover>
  );
}

export interface WhyBodyProps {
  open: similar.LayoutWhyOpen;
  name: string;
  other: string;
  many: boolean;
}

/** The sentence, the two layouts side by side, and why the outline; a line while they are read or when they cannot be. */
function WhyBody({ open, name, other, many }: WhyBodyProps): JSX.Element {
  if (open.failed) return <Banner tone="warn">{t("similar.layout.whyFailed")}</Banner>;
  const got = open.got;
  if (!got) return <span class="similar__marked">{t("similar.layout.reading")}</span>;
  const percent = formatPercent(got.score);
  return (
    <span class="similar__why">
      <span>{t(many ? "similar.layout.whyMany" : "similar.layout.why", { name, percent, other })}</span>
      <span class="similar__maps">
        <LayoutMap
          cells={got.asked}
          caption={other}
          aria-label={t("similar.layout.mapOf", { name: other })}
          size={WHY_MAP}
        />
        <LayoutMap
          cells={got.file}
          marked={got.marked}
          caption={name}
          aria-label={t("similar.layout.mapOf", { name })}
          size={WHY_MAP}
        />
      </span>
      <span class="similar__marked">{t("similar.layout.marked")}</span>
    </span>
  );
}
