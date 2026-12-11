// Review all on Updates (board 210): one review holding every update
// offered, each a Disclosure with what is new in it, downloaded in turn;
// Update installs those that passed, Cancel drops them all. The only
// markup written here is layout.

import type { JSX } from "preact";
import * as x from "../extensions";
import { errorText, formatList, formatNumber, t } from "../i18n";
import * as ra from "../marketreviewall";
import { Banner, Dialog, Disclosure, PropertyList } from "../ui";
import { permissionLabel } from "./extensionText";
import { levelWord } from "./marketText";

export interface ReviewAllEntryProps {
  item: ra.ReviewAllItem;
  first: boolean;
}

/** The facts of an update reviewed: what it asks more, its level, a new key. */
function factsOf(item: ra.ReviewAllItem): { label: string; value: string }[] {
  const r = item.review;
  if (r === null) return [];
  return [
    ...(r.newPermissions.length > 0
      ? [{ label: t("market.all.asks"), value: formatList(r.newPermissions.map(permissionLabel)) }]
      : []),
    { label: t("market.all.level"), value: t("market.all.levelOf", { level: levelWord(r.level), version: r.version }) },
    ...(r.newKeyOf !== ""
      ? [{ label: t("market.all.key"), value: t("market.all.newKey", { publisher: r.newKeyOf }) }]
      : []),
  ];
}

/** The summary beside an update: downloading, refused, how many permissions more, or nothing new asked. */
function summaryOf(item: ra.ReviewAllItem): string {
  if (item.error !== null) return t("market.all.refused");
  const r = item.review;
  if (r === null) return t("market.all.downloading");
  if (r.newPermissions.length > 0) return t("market.all.more", { count: r.newPermissions.length });
  return r.newKeyOf !== "" ? t("market.all.newKey", { publisher: r.newKeyOf }) : t("market.updates.nothingNew");
}

/** One update in the review: its name and versions, and what is new in it. */
function ReviewAllEntry({ item, first }: ReviewAllEntryProps): JSX.Element {
  const u = item.update;
  const e = x.byId(u.id);
  return (
    <Disclosure
      level={3}
      look="panel"
      title={t("market.all.title", {
        name: e ? x.nameOf(e) : x.ownText(u.title, u.id),
        from: u.installed,
        to: u.version,
      })}
      summary={summaryOf(item)}
      defaultOpen={first}
    >
      {item.error !== null ? (
        <Banner tone="warn">{errorText(item.error)}</Banner>
      ) : (
        <PropertyList items={factsOf(item)} />
      )}
    </Disclosure>
  );
}

/** The review of every update, while one is open. */
export function ReviewAllDialog(): JSX.Element | null {
  const r = ra.reviewAll.value;
  if (r === null) return null;
  const ready = ra.ready(r).length;
  return (
    <Dialog
      title={t("market.all.dialog", { count: r.items.length })}
      confirm={t("market.all.confirm", { count: ready })}
      confirmDisabled={ready === 0 || (r.busy && r.done < r.items.length)}
      confirmBusy={r.busy && r.done === r.items.length}
      cancel={t("market.install.cancel")}
      onConfirm={() => void ra.confirmReviewAll()}
      onCancel={() => void ra.cancelReviewAll()}
      onClose={() => void ra.cancelReviewAll()}
      width={640}
    >
      {r.done < r.items.length ? (
        <p class="hint">{t("market.all.progress", { done: formatNumber(r.done), count: r.items.length })}</p>
      ) : null}
      {r.items.map((item, n) => (
        <ReviewAllEntry key={item.update.id} item={item} first={n === 0} />
      ))}
      <p class="hint">{t("market.all.note")}</p>
    </Dialog>
  );
}
