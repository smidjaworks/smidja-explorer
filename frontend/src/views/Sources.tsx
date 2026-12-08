// The sites and the batches in the sidebar (design board 36), shown only
// while the open folder is in the library. A click filters the view by one
// across the library, a click on the one shown takes it off; a right click
// on a batch opens its menu. The sites come by count, by name or in the
// owner's order, Not known last (board 123): a drag of a site or
// Ctrl+Shift+Up and Down moves it. The latest 8 batches are listed, then "All
// batches", which opens the Batches tab (board 52).

import type { JSX } from "preact";
import { SITE_UNKNOWN, type Batch, type SiteCount } from "../api";
import { formatNumber, t } from "../i18n";
import * as rows from "../itemorder";
import * as filtering from "../filtering";
import * as src from "../sources";
import { batchesShown, openBatches } from "../tabs";
import { pointOf, ReorderList, SidebarRow, type ReorderItem } from "../ui";
import { SidebarSection } from "./SidebarHeading";

export interface BatchRowProps {
  batch: Batch;
}

/** The sites known, in the order in force; Not known is not among them. */
export function sitesInOrder(list: readonly SiteCount[]): SiteCount[] {
  const known = list.filter((k) => k.site !== SITE_UNKNOWN);
  return rows.rowsOf("sites", known, { key: (k) => k.site, name: src.siteName, count: (k) => k.files });
}

/** A site as a row: its count, current while the view is filtered by it. */
const siteItem = (site: SiteCount): ReorderItem<string> => ({
  key: site.site,
  label: src.siteName(site),
  icon: "cloud",
  count: formatNumber(site.files),
  current: filtering.filter.value.site === site.site,
});

/** "Not known", always last and muted: files no site was found for. */
function UnknownSite(): JSX.Element | null {
  const site = src.sites.value.find((k) => k.site === SITE_UNKNOWN);
  if (!site) return null;
  return (
    <SidebarRow
      icon="cloud"
      label={src.siteName(site)}
      count={formatNumber(site.files)}
      muted
      current={filtering.filter.value.site === site.site}
      onClick={() => src.toggleSite(site.site)}
    />
  );
}

/** The section's muted line while the open folder is outside the library (UX H12): the rows filter its folders only. */
function OutsideLibrary({ text }: OutsideLibraryProps): JSX.Element {
  return <span class="hint sidebar__tagsnone">{text}</span>;
}

export interface OutsideLibraryProps {
  text: string;
}

/** The sites files of the library came from, while the open folder is in the library (ADR 0043); a muted line outside it; nothing while none is known. */
export function SitesGroup(): JSX.Element | null {
  const list = src.sites.value;
  if (list.length === 0) return null;
  if (!src.applies()) {
    return (
      <SidebarSection heading="sites" title={t("sources.sites")}>
        <OutsideLibrary text={t("sources.sites.outside")} />
      </SidebarSection>
    );
  }
  const known = sitesInOrder(list);
  const keys = known.map((k) => k.site);
  return (
    <SidebarSection heading="sites" title={t("sources.sites")}>
      <ReorderList
        aria-label={t("sources.sites")}
        items={known.map(siteItem)}
        onMove={(key, to) => void rows.moveTo("sites", keys, keys, key, to)}
        onPress={(key) => src.toggleSite(key)}
      />
      <UnknownSite />
    </SidebarSection>
  );
}

/** One batch: its label, or its start and site; its span, site and folder in the tooltip. */
function BatchRow({ batch }: BatchRowProps): JSX.Element {
  const onContextMenu = (e: MouseEvent): void => {
    e.preventDefault();
    src.openMenu({ batch }, pointOf(e));
  };
  return (
    <SidebarRow
      icon="download"
      label={src.batchName(batch)}
      count={formatNumber(batch.files)}
      title={src.batchTitle(batch)}
      current={filtering.filter.value.batch === batch.id}
      onClick={() => src.toggleBatch(batch)}
      onContextMenu={onContextMenu}
    />
  );
}

/** Under the latest batches: "All batches" with the total, which opens the Batches tab and is current while it is shown (board 52). */
function AllBatches(): JSX.Element {
  return (
    <SidebarRow
      icon="layers"
      label={t("sources.batch.all")}
      count={formatNumber(src.total.value)}
      current={batchesShown()}
      onClick={openBatches}
    />
  );
}

/** The latest batches, newest first, then "All batches", while the open folder is in the library; a muted line outside it; nothing while there is none. */
export function BatchesGroup(): JSX.Element | null {
  const list = src.batches.value;
  if (list.length === 0) return null;
  if (!src.applies()) {
    return (
      <SidebarSection heading="batches" title={t("sources.batches")}>
        <OutsideLibrary text={t("sources.batches.outside")} />
      </SidebarSection>
    );
  }
  return (
    <SidebarSection heading="batches" title={t("sources.batches")}>
      {list.map((b) => (
        <BatchRow key={b.id} batch={b} />
      ))}
      <AllBatches />
    </SidebarSection>
  );
}
