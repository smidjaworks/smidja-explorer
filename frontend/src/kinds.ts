// The kinds of tags (ADR 0049 §1) and their order, the owner's (Settings ›
// Tags, board 123) or the default, which is the order everywhere kinds are
// listed: the viewer's tags and suggestions, Review's groups, the tag
// manager's kinds, the kind menus, the tiles' chips. No kind has a colour: a
// list across kinds is grouped under each kind's label (byKind), says the
// kind in words on each chip, or shows each kind's icon (KIND_ICONS, the
// sidebar's "Tags in this view").

import type { TagKind } from "./api";
import { arranged } from "./arranged";
import * as boot from "./boot";
import type { IconName } from "./ui";
import { compareText } from "./i18n";

/** The kinds, in the default order. */
export const KINDS: readonly TagKind[] = [
  "character",
  "series",
  "person",
  "artist",
  "medium",
  "subject",
  "general",
  "meta",
];

/** The kinds in the order in force: the owner's (board 123), a kind not in it at its default place. */
export const kindOrder = (): TagKind[] => arranged(boot.info.value?.settings?.itemOrders?.["kinds"]?.keys ?? [], KINDS);

/** Where a kind comes in the order in force; a type that is no kind after them all. */
export function kindRank(type: string): number {
  const at = kindOrder().findIndex((k) => k === type);
  return at < 0 ? KINDS.length : at;
}

/** Each kind's icon (board 89): where a flat list mixes kinds, the icon says a tag's kind; a medium its own section's image. */
export const KIND_ICONS: Readonly<Record<TagKind, IconName>> = {
  character: "mask",
  series: "book",
  person: "user",
  artist: "pencil",
  medium: "image",
  subject: "target",
  general: "tag",
  meta: "info",
};

/** Whether a tag's type is one of the kinds. */
export const isKind = (type: string): type is TagKind => KINDS.some((k) => k === type);

/** A tag's type as a kind; an unknown one is general. */
export const kindOf = (type: string): TagKind => (isKind(type) ? type : "general");

/** The descriptive kinds: what the image shows or is; one family, unlike the identity kinds. */
const DESCRIPTIVE: readonly TagKind[] = ["medium", "subject", "general", "meta"];

/** Whether a name a source stated as one kind may be another name of a tag of the other: the same kind, or both descriptive (ADR 0049 §3). */
export const sameFamily = (stated: string, kind: string): boolean =>
  stated === kind || (DESCRIPTIVE.some((k) => k === stated) && DESCRIPTIVE.some((k) => k === kind));

/** The items of one kind, under its label. */
export interface KindGroup<T> {
  kind: TagKind;
  items: readonly T[];
}

/** Items grouped by kind, in the kind order, by name within a kind; a kind with nothing is left out. */
export function byKind<T>(
  items: readonly T[],
  typeOf: (item: T) => string,
  nameOf: (item: T) => string,
): KindGroup<T>[] {
  return kindOrder()
    .map((kind) => ({
      kind,
      items: items.filter((item) => kindOf(typeOf(item)) === kind).sort((a, b) => compareText(nameOf(a), nameOf(b))),
    }))
    .filter((g) => g.items.length > 0);
}
