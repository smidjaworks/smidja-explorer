// The sites and the batches in the sidebar (design board 36), shown only
// while the open folder is in the library. A click filters the view by one
// across the library, a click on the one shown takes it off; a right click
// on a batch opens its menu.

import type { JSX } from "preact";
import { SITE_UNKNOWN, type Batch, type SiteCount } from "../api";
import * as folds from "../folds";
import { formatNumber, t } from "../i18n";
import * as s from "../state";
import * as src from "../sources";
import { Button, SidebarRow } from "../ui";
import { SidebarHeading } from "./SidebarHeading";

export interface SiteRowProps {
  site: SiteCount;
}

export interface BatchRowProps {
  batch: Batch;
}

/** One site with its count; "Not known" is muted. */
function SiteRow({ site }: SiteRowProps): JSX.Element {
  return (
    <SidebarRow
      icon="cloud"
      label={src.siteName(site)}
      count={formatNumber(site.files)}
      muted={site.site === SITE_UNKNOWN}
      current={s.filter.value.site === site.site}
      onClick={() => src.toggleSite(site.site)}
    />
  );
}

/** The sites files of the library came from; nothing while none is known. */
function SitesGroup(): JSX.Element | null {
  const list = src.sites.value;
  if (list.length === 0) return null;
  return (
    <section class="sidebar__group" aria-label={t("sources.sites")}>
      <SidebarHeading heading="sites" title={t("sources.sites")} />
      {folds.isFolded("sites") ? null : list.map((site) => <SiteRow key={site.site} site={site} />)}
    </section>
  );
}

/** One batch: its label, or its start and site; its span, site and folder in the tooltip. */
function BatchRow({ batch }: BatchRowProps): JSX.Element {
  const onContextMenu = (e: MouseEvent): void => {
    e.preventDefault();
    src.openMenu(batch, { x: e.clientX, y: e.clientY });
  };
  return (
    <SidebarRow
      icon="download"
      label={src.batchName(batch)}
      count={formatNumber(batch.files)}
      title={src.batchTitle(batch)}
      current={s.filter.value.batch === batch.id}
      onClick={() => src.toggleBatch(batch)}
      onContextMenu={onContextMenu}
    />
  );
}

/** Below the newest batches: the button that lists more, or fewer again, and how many older ones are not listed. */
function MoreBatches(): JSX.Element | null {
  const more = src.moreToShow();
  if (more === 0) return null;
  const all = src.all.value;
  const left = src.notListed();
  return (
    <div class="sidebar__more">
      <Button variant="plain" size="sm" onClick={() => (all ? src.showFewer() : void src.showMore())}>
        {all ? t("sources.batch.showFewer") : t("sources.batch.showMore", { count: more })}
      </Button>
      {left > 0 ? <p class="sidebar__note">{t("sources.batch.notListed", { count: left })}</p> : null}
    </div>
  );
}

/** The batches, newest first; nothing while there is none. */
function BatchesGroup(): JSX.Element | null {
  const list = src.batches.value;
  if (list.length === 0) return null;
  return (
    <section class="sidebar__group" aria-label={t("sources.batches")}>
      <SidebarHeading heading="batches" title={t("sources.batches")} />
      {folds.isFolded("batches") ? null : (
        <>
          {list.map((b) => (
            <BatchRow key={b.id} batch={b} />
          ))}
          <MoreBatches />
        </>
      )}
    </section>
  );
}

/** Sites, then batches, while the open folder is in the library (ADR 0043); nothing outside it. */
export function SourcesGroups(): JSX.Element | null {
  if (!src.applies()) return null;
  return (
    <>
      <SitesGroup />
      <BatchesGroup />
    </>
  );
}
