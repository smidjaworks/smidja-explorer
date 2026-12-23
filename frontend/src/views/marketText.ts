// The marketplace's words (boards 206 to 211): a source's state, a level,
// what a listed extension is called and how it stands, from the codes Go
// sends.

import type { MarketCheck, MarketItem, MarketSource, MarketUpdate } from "../api";
import { groupedKey } from "../extensionstate";
import { ownText } from "../extensions";
import { formatList, formatTime, t } from "../i18n";
import { cardState, listingState, sourceState, trustLevel, type FailedState, type Listing } from "../marketstate";
import type { ExtensionAsk, IconName, TrustLevel } from "../ui";
import { permissionLabel, permissionsText } from "./extensionText";

/** An item's title in the app's language, its name when it has none. */
export const titleOf = (i: MarketItem): string => ownText(i.title, i.name);
/** What it does, in the app's language. */
export const aboutOf = (i: MarketItem): string => ownText(i.about);

/** The words of a listing, which its search looks in and its sort goes by. */
export const listingWords = (l: Listing): { title: string; about: string } => ({
  title: titleOf(l.item),
  about: aboutOf(l.item),
});

/** A source's state in words, and a few after it: when it was read, why it failed. */
export function sourceStateText(s: MarketSource): { label: string; detail: string } {
  const state = sourceState(s);
  const detail =
    state === "ready"
      ? t("market.source.readAt", { time: formatTime(s.checkedMs), count: s.items })
      : state === "refused"
        ? s.failed
        : "";
  return { label: t(`market.state.${state}`), detail };
}

/** A failing source's Banner: its title and what it says (board 207, one per source). */
export const failureTitle = (state: FailedState, source: string): string => t(`market.failure.${state}`, { source });

/** A short fingerprint: its first two groups, as a card shows it. */
export const shortKey = (key: string): string => groupedKey(key).split(" ").slice(0, 2).join(" ");

/** A level's words: the word, what it means, and the few after it (the version reviewed, the publisher verified, the key). */
export interface LevelText {
  level: TrustLevel;
  label: string;
  title: string;
  detail: string;
}

/** The level of an item's version, as TrustMark draws it. */
export function levelText(level: string, i: Pick<MarketItem, "version" | "key" | "publisher">): LevelText {
  const l = trustLevel(level);
  const detail = l === "reviewed" ? i.version : l === "verified" ? i.publisher.name : shortKey(i.key);
  return { level: l, label: t(`ext.trust.${l}`), title: t(`ext.trust.${l}.line`), detail };
}

/** A level in a word: Not signed, Signed, Verified publisher, Reviewed; Any for the least level unset. */
export const levelWord = (level: string): string =>
  level === "any" || level === "" ? t("market.level.any") : t(`ext.trust.${trustLevel(level)}`);

/** Where a card is listed: its source, and the others listing it too. */
export function listedBy(l: Listing): string {
  if (l.also.length === 0) return l.item.sourceName;
  return t("market.card.also", { source: l.item.sourceName, others: formatList(l.also.map((a) => a.sourceName)) });
}

/** How a card stands here in words: Installed, or the version to review. */
export function listingLabel(i: MarketItem): string {
  switch (cardState(i)) {
    case "revoked":
      return t("market.card.revoked", { version: i.installed });
    case "taken":
      return t("market.item.taken");
    case "below":
      return t("market.card.belowLevel");
    case "needs":
      return t("market.item.needsApp", { requires: i.requires });
    case "update":
      return t("market.card.toReview", { version: i.version });
    case "installed":
      return t("market.card.installed");
    default:
      return "";
  }
}

/** A card's one button: Update, Open (installed), Install. */
export function listingAction(i: MarketItem): string {
  const s = listingState(i);
  return t(s === "update" ? "market.card.update" : s === "installed" ? "market.card.open" : "market.card.install");
}

/** What an update changes, as the index says (board 210): the permissions it asks anew, a new key, or nothing new asked. */
export function changesText(u: Pick<MarketUpdate, "asksMore" | "newKey">): string {
  const asks =
    u.asksMore.length > 0
      ? t("market.updates.asksMore", { count: u.asksMore.length, permissions: permissionsText(u.asksMore) })
      : t("market.updates.nothingNew");
  return u.newKey ? t("market.updates.andNewKey", { changes: asks }) : asks;
}

/** What a check checked, in words; null for one this app does not know (a source may list others). */
function checkLabel(id: string): string | null {
  switch (id) {
    case "package":
      return t("market.check.package");
    case "signature":
      return t("market.check.signature");
    case "manifest":
      return t("market.check.manifest");
    case "review":
      return t("market.check.review");
    case "product-check":
      return t("market.check.product-check");
    case "conformance":
      return t("market.check.conformance");
    case "tests":
      return t("market.check.tests");
  }
  return null;
}

/** A version's checks as rows: what was checked, and who ran it (the source by name, or its publisher by its own word); the ones this app does not know are passed over. */
export function checkFacts(checks: readonly MarketCheck[], source: string): { label: string; value: string }[] {
  const out: { label: string; value: string }[] = [];
  for (const c of checks) {
    const label = checkLabel(c.id);
    if (label === null || (c.by !== "source" && c.by !== "publisher")) continue;
    out.push({
      label,
      value: c.by === "source" ? t("market.check.bySource", { source }) : t("market.check.byPublisher"),
    });
  }
  return out;
}

/** A permission's icon at a glance: what it reads, the tags it changes, where it shows; the shield for the rest. */
function askIcon(name: string): IconName {
  if (name.startsWith("file.") || name === "library.read") return "eye";
  if (name.startsWith("tags.") || name === "sources.claim") return "tag";
  if (name.startsWith("ui.")) return "layers";
  return "shield";
}

/** What a listed extension asks for at a glance (board 225): the sites it reaches, then its first permissions; three at most. */
export function asksOf(i: Pick<MarketItem, "hosts" | "permissions">): ExtensionAsk[] {
  const reach: ExtensionAsk[] =
    i.hosts.length === 0
      ? []
      : [
          {
            icon: "cloud",
            label:
              i.hosts.length === 1
                ? t("extab.ask.reaches", { host: i.hosts[0] ?? "" })
                : t("extab.ask.reachesMore", { count: i.hosts.length }),
          },
        ];
  const perms = i.permissions.map((name): ExtensionAsk => ({ icon: askIcon(name), label: permissionLabel(name) }));
  return [...reach, ...perms].slice(0, 3);
}
