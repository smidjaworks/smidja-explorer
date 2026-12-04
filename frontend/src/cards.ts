// What a card says under its picture (board 115): one line of facts, the
// picture's pixels, its type and its bytes, then the date of the field the
// files are sorted by. The layout is the views' (CardsView, FoundTiles).

import type { FileRow, SortBy, SortKey } from "./api";
import { formatDate, formatSize, t } from "./i18n";
import { tileType } from "./views/kind";

/** The facts a card shows on one line: "2,400 × 1,800 · JPG · 1.9 MB"; without the pixels while they are not known. */
export function cardFacts(r: FileRow): string {
  const type = tileType(r);
  const size = formatSize(r.size);
  if (r.width <= 0 || r.height <= 0) return t("card.facts.noPixels", { type, size });
  return t("card.facts", { width: r.width, height: r.height, type, size });
}

/** The date fields a card can show, as the sort names them. */
type DateKey = Extract<SortKey, "created" | "modified">;

/** The date field a card shows: the first date key of the order, else when the file was added. */
export function cardDateKey(order: readonly SortBy[]): DateKey {
  const first = order.find((o) => o.key === "created" || o.key === "modified");
  return first?.key === "modified" ? "modified" : "created";
}

/** The date line of a card: "Added 2 Dec 2026" or "Changed 2 Dec 2026"; empty while the date is not known. */
export function cardDate(r: FileRow, order: readonly SortBy[]): string {
  const key = cardDateKey(order);
  const ms = key === "modified" ? r.modifiedMs : r.createdMs;
  if (ms <= 0) return "";
  return t(key === "modified" ? "card.changed" : "card.added", { date: formatDate(ms) });
}
