// What a review of a package from a source adds to a file's (boards 208 to
// 210): where it was downloaded from, the source's name and address with
// the key that signed it, and what was checked before the version was
// listed, the same list as the item's page. The only markup written here
// is layout.

import type { JSX } from "preact";
import type { MarketCheck } from "../api";
import { groupedKey } from "../extensionstate";
import { t } from "../i18n";
import * as m from "../market";
import { Heading, PropertyList } from "../ui";
import { checkFacts } from "./marketText";

export interface MarketCameFromProps {
  /** The source's ID. */
  source: string;
  /** The fingerprint of the key that signed the package, "" for none. */
  signer: string;
}

/** The facts of where a package came from: who lists it, its address, and the key that signed it. */
function cameFromFacts(source: string, signer: string): { label: string; value: string; mono?: boolean }[] {
  const src = m.state.value?.sources.find((s) => s.id === source);
  const listed = src?.kind === "marketplace" ? "market.item.listedBy.marketplace" : "market.item.listedBy.static";
  return [
    { label: t("market.item.listedBy"), value: t(listed, { source: src?.name ?? source }) },
    ...(src !== undefined && src.base !== ""
      ? [{ label: t("market.review.address"), value: src.base, mono: true }]
      : []),
    ...(signer !== "" ? [{ label: t("market.review.signedBy"), value: groupedKey(signer), mono: true }] : []),
  ];
}

/** Where it was downloaded from (board 209): the source's name and address, and who signed it. */
export function MarketCameFrom({ source, signer }: MarketCameFromProps): JSX.Element {
  return (
    <>
      <Heading level={3} flush title={t("market.review.cameFrom")} />
      <PropertyList items={cameFromFacts(source, signer)} />
    </>
  );
}

export interface MarketChecksProps {
  checks: readonly MarketCheck[];
  /** The source's name, said for the checks it ran. */
  sourceName: string;
  /** 2 on the item's page, with its lead; 3 inside a review. */
  level: 2 | 3;
}

/** What was checked before this version was listed, and who ran each check; the ids this app does not know are passed over. */
export function MarketChecks({ checks, sourceName, level }: MarketChecksProps): JSX.Element {
  const items = checkFacts(checks, sourceName);
  return (
    <>
      {level === 2 ? (
        <Heading level={2} title={t("market.item.checks")}>
          {t("market.item.checks.lead")}
        </Heading>
      ) : (
        <Heading level={3} flush title={t("market.item.checks")} />
      )}
      {items.length > 0 ? <PropertyList items={items} /> : <p class="hint">{t("market.item.checks.none")}</p>}
    </>
  );
}

/** A source's name by its ID, the ID when it is not in the list. */
export const sourceNameOf = (source: string): string =>
  m.state.value?.sources.find((s) => s.id === source)?.name ?? source;
