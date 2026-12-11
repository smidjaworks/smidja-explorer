// Board 208, an extension installed from a file or another source: the
// banner under the page's head, which offers this source's updates when it
// lists the item signed by the same key, and the confirmation that names
// the source, its address and the key. The only markup written here is
// layout.

import type { JSX } from "preact";
import type { MarketItemDetails } from "../api";
import { t } from "../i18n";
import { groupedKey } from "../extensionstate";
import { closeTakeOver, confirmTakeOver, startTakeOver, takeOverDialog } from "../markettakeover";
import { Banner, Dialog } from "../ui";
import { titleOf } from "./marketText";

export interface MarketElsewhereProps {
  i: MarketItemDetails;
}

/** Installed from elsewhere: Get updates from this source when the key is the same, else that it is updated only from there. */
export function MarketElsewhere({ i }: MarketElsewhereProps): JSX.Element {
  const name = titleOf(i);
  if (!i.takeOver) return <Banner tone="warn">{t("market.item.elsewhere", { name })}</Banner>;
  return (
    <Banner
      tone="info"
      action={t("market.item.takeOver.action", { source: i.sourceName })}
      onAction={() => startTakeOver(i)}
    >
      {t("market.item.takeOver", { name, source: i.sourceName })}
    </Banner>
  );
}

/** The confirmation of taking the updates over; nothing while none is asked. */
export function MarketTakeOverDialog({ i }: MarketElsewhereProps): JSX.Element | null {
  const d = takeOverDialog.value;
  if (d === null || d.source !== i.source || d.name !== i.name) return null;
  const name = titleOf(i);
  return (
    <Dialog
      title={t("market.takeOver.title", { name, source: d.sourceName })}
      confirm={t("market.takeOver.confirm")}
      cancel={t("ext.cancel")}
      onConfirm={() => void confirmTakeOver()}
      onCancel={closeTakeOver}
    >
      <p>{t("market.takeOver.body", { name, source: d.sourceName, address: d.address, key: groupedKey(d.key) })}</p>
    </Dialog>
  );
}
