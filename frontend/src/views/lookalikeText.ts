// The words of why a file is in a look-alike group (board 64): the three
// facts under a group's heading, each file's caption and tooltip, and the
// rows of "Why it is in this group". Go sends the likeness and a reason code
// with the mutual flag (ADR 0030); the words are here.

import type { LookalikeGroup, LookalikeMember } from "../api";
import { formatList, t } from "../i18n";
import * as lk from "../lookalikes";
import type { PropertyItem } from "../ui";
import type { TileCaption } from "./FoundTiles";
import { alikeText } from "./similarText";

/** One fact under a group's heading: what it is, its value, and a note under it. */
export interface Fact {
  label: string;
  value: string;
  note: string;
}

/** Made with, How alike (the mean, then the lowest and highest), Joined at (or that the group was split from a larger one). */
export function facts(group: LookalikeGroup, members: readonly LookalikeMember[] | null, pageTau: number): Fact[] {
  const range = members ? lk.spread(members) : null;
  const split = lk.isSplit(group, pageTau);
  return [
    { label: t("lookalikes.fact.model"), value: group.modelName, note: t("lookalikes.fact.modelNote") },
    {
      label: t("lookalikes.fact.alike"),
      value: t("lookalikes.fact.alikeValue", { alike: alikeText(group.alike) }),
      note: range ? t("lookalikes.fact.spread", { low: alikeText(range.low), high: alikeText(range.high) }) : "",
    },
    {
      label: t("lookalikes.fact.joined"),
      value: t("lookalikes.fact.joinedValue", { alike: alikeText(group.tau) }),
      note: t(split ? "lookalikes.fact.split" : "lookalikes.fact.joinedNote"),
    },
  ];
}

/** A file's reason in two or three words: Names the group, Close to it, Through others, From a split group. */
export function whyShort(why: lk.Why): string {
  if (why === "named") return t("lookalikes.why.named");
  if (why === "close") return t("lookalikes.why.close");
  if (why === "through") return t("lookalikes.why.through");
  return t("lookalikes.why.split");
}

/** A file's reason in a sentence, for its tooltip; close names the bar. */
function whyLong(why: lk.Why, tau: string): string {
  if (why === "named") return t("lookalikes.tip.named");
  if (why === "close") return t("lookalikes.tip.close", { tau });
  if (why === "through") return t("lookalikes.tip.through");
  return t("lookalikes.tip.split");
}

/** A file's caption: its likeness and reason, the named file only its reason; the tooltip says the whole sentence. */
export function captionOf(m: LookalikeMember, tau: number): TileCaption {
  const why = lk.whyOf(m);
  const alike = alikeText(m.similarity);
  const long = whyLong(why, alikeText(tau));
  if (why === "named") return { label: whyShort(why), title: long };
  return {
    label: t("lookalikes.caption", { alike, why: whyShort(why) }),
    title: t("lookalikes.tip", { alike, why: long }),
  };
}

/** A tile's badge: "3 copies" for a copy that stands for others of one picture, itself counted; "" for none. */
export const copiesBadge = (m: LookalikeMember): string =>
  m.copies.length > 0 ? t("lookalikes.copies", { count: m.copies.length + 1 }) : "";

/** A tile's caption, its tooltip naming the copies of one picture it stands for. */
export function tileCaption(m: LookalikeMember, tau: number): TileCaption {
  const caption = captionOf(m, tau);
  if (m.copies.length === 0) return caption;
  const names = formatList(lk.copiesOf(m).map((f) => f.name));
  return { ...caption, title: t("lookalikes.tip.copies", { tip: caption.title, count: m.copies.length + 1, names }) };
}

/** How many copies are under the tiles of others, and under how many tiles: "2 copies under one tile"; "" for none. */
export function copiesNote(members: readonly LookalikeMember[]): string {
  const tiles = members.filter((m) => m.copies.length > 0);
  const count = tiles.reduce((n, m) => n + m.copies.length, 0);
  if (count === 0) return "";
  return tiles.length === 1
    ? t("lookalikes.files.copiesOne", { count })
    : t("lookalikes.files.copiesMany", { count, tiles: tiles.length });
}

/** Why a file is here in a sentence, naming the file the group is named by. */
export function whySentence(m: LookalikeMember, group: LookalikeGroup): string {
  const why = lk.whyOf(m);
  const name = group.show.name;
  const tau = alikeText(group.tau);
  if (why === "named") return t("lookalikes.whySentence.named");
  if (why === "close") return t("lookalikes.whySentence.close", { name, tau });
  if (why === "through") return t("lookalikes.whySentence.through", { name });
  return t("lookalikes.whySentence.split", { tau });
}

/** From this layout likeness on, two files have the same layout (board 221), as Go's layout.Same. */
export const SAME_LAYOUT = 0.8;

/** The layout line (board 221): a clue beside the model's, when the file's and the named file's layouts are both read; "Same layout" from SAME_LAYOUT on. */
function layoutItems(m: LookalikeMember): PropertyItem[] {
  if (m.layout < 0) return [];
  const percent = alikeText(m.layout);
  const value =
    m.layout >= SAME_LAYOUT ? t("lookalikes.whyLayoutSame", { percent }) : t("lookalikes.whyLayoutValue", { percent });
  return [{ label: t("lookalikes.whyLayout"), value }];
}

/** The rows of "Why it is in this group": the file, its likeness (under the group's bar when it is), why, its layout when known (board 221), and the model and bar. */
export function whyItems(m: LookalikeMember, group: LookalikeGroup): PropertyItem[] {
  const alike = alikeText(m.similarity);
  const tau = alikeText(group.tau);
  const under = m.reason !== "named" && m.similarity < group.tau;
  return [
    { label: t("lookalikes.whyFile"), value: m.file.name, mono: true },
    { label: t("lookalikes.whyAlike"), value: under ? t("lookalikes.whyAlikeUnder", { alike, tau }) : alike },
    { label: t("lookalikes.whyWhy"), value: whySentence(m, group) },
    ...layoutItems(m),
    { label: t("lookalikes.whyMadeWith"), value: t("lookalikes.whyMadeWithValue", { model: group.modelName, tau }) },
  ];
}
