// A new file below the least level to install (board 211, from a file):
// board 190's review read from the package, with the Banner that says why
// and opens the setting, and Install off. Nothing was added; Cancel
// closes. The only markup written here is layout.

import type { JSX } from "preact";
import type { ExtensionReview } from "../api";
import * as x from "../extensions";
import { groupedKey } from "../extensionstate";
import { formatList, t } from "../i18n";
import { openLevelSetting } from "../market";
import { trustLevel } from "../marketstate";
import { Banner, Dialog, ExtensionIcon, Heading, PermissionList, TrustMark } from "../ui";
import { askedGroups, permissionWords, underAsks } from "./extensionText";
import { levelWord } from "./marketText";

export interface BelowReviewProps {
  r: ExtensionReview;
}

/** The mark, the name with its version, its level and key. */
function BelowHead({ r }: BelowReviewProps): JSX.Element {
  const level = trustLevel(r.level);
  return (
    <div class="extensions__head">
      <ExtensionIcon size={32} />
      <Heading level={2} title={x.ownText(r.name, r.id)} meta={r.version} />
      <TrustMark
        level={level}
        label={t(`ext.trust.${level}`)}
        {...(r.signer !== "" ? { detail: groupedKey(r.signer), mono: true } : {})}
      />
    </div>
  );
}

export interface BelowBannerProps {
  r: ExtensionReview;
  /** The setting opens in place of the dialog: closes it. */
  onSetting: () => void;
}

/** Below the least level to install (board 211): why it is not offered, and the setting a press away. */
export function BelowBanner({ r, onSetting }: BelowBannerProps): JSX.Element {
  return (
    <Banner
      tone="warn"
      action={t("market.level.openSetting")}
      onAction={() => {
        onSetting();
        openLevelSetting();
      }}
    >
      {t("market.level.belowFile", {
        name: x.ownText(r.name, r.id),
        version: r.version,
        level: levelWord(r.level),
        least: levelWord(r.minLevel),
      })}
    </Banner>
  );
}

/** The services it names, the sites of the files' sources among them. */
const contactsOf = (r: ExtensionReview): string[] =>
  r.newSourceHosts ? [...r.newHosts, t("ext.contacts.sourceSites")] : r.newHosts;

/** The review of a file below the least level: what it is and asks, why it is not offered; Install off. */
export function BelowReview({ r }: BelowReviewProps): JSX.Element {
  const name = x.ownText(r.name, r.id);
  const contacts = contactsOf(r);
  return (
    <Dialog
      title={t("ext.review.title", { name })}
      confirm={t("ext.review.install")}
      confirmDisabled
      cancel={t("ext.cancel")}
      width={820}
      onConfirm={() => undefined}
      onCancel={x.closeDialog}
    >
      <BelowHead r={r} />
      <p>{x.ownText(r.about)}</p>
      <BelowBanner r={r} onSetting={x.closeDialog} />
      <Heading level={3} flush title={t("ext.review.asks")} />
      <PermissionList
        groups={underAsks(askedGroups(r.newPermissions))}
        words={permissionWords()}
        readOnly
        aria-label={t("ext.review.asksLabel", { name })}
      />
      <Heading level={3} flush title={t("ext.review.contacts")} />
      <p>{contacts.length > 0 ? formatList(contacts) : t("ext.review.contactsNone")}</p>
    </Dialog>
  );
}
