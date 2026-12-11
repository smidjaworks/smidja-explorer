// Review all on Updates (board 210): every update offered downloaded and
// checked by Go one after the other, as Review… does for one, then one
// review holding each, what is new in each; Update installs them all, the
// permissions already given kept and a new one left unticked (board 192),
// Cancel drops every download. Nothing updates without it.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { ApiError, ExtensionReview, MarketUpdate } from "./api";
import { marketChange } from "./market";
import { offered, updates } from "./marketupdates";

/** One update in the review: its row on Updates, and its review once downloaded, or why it was refused. */
export interface ReviewAllItem {
  update: MarketUpdate;
  review: ExtensionReview | null;
  error: ApiError | null;
}

/** The review of every update: the items, how many are downloaded, and whether Update runs. */
export interface ReviewAll {
  items: ReviewAllItem[];
  done: number;
  busy: boolean;
}
export const reviewAll = signal<ReviewAll | null>(null);

/** Downloads one update and reviews it; a refusal stays on its item. */
async function reviewOne(item: ReviewAllItem): Promise<ReviewAllItem> {
  const u = item.update;
  try {
    return { ...item, review: await api.reviewMarketItem(u.source, u.name, u.version) };
  } catch (err) {
    return { ...item, error: api.toApiError(err) };
  }
}

/** Review all: each update offered downloaded in turn; the dialog shows how far. */
export async function startReviewAll(): Promise<void> {
  if (reviewAll.value !== null) return;
  const list = (updates.value?.updates ?? []).filter(offered);
  if (list.length === 0) return;
  reviewAll.value = { items: list.map((update) => ({ update, review: null, error: null })), done: 0, busy: true };
  for (const [i, update] of list.entries()) {
    const item: ReviewAllItem = await reviewOne({ update, review: null, error: null });
    const now: ReviewAll | null = reviewAll.value;
    if (now === null) {
      await api.cancelMarketItem(update.source, update.name); // cancelled meanwhile: its download dropped too
      return;
    }
    reviewAll.value = { ...now, items: now.items.map((x, n) => (n === i ? item : x)), done: i + 1 };
  }
  const end = reviewAll.value;
  if (end !== null) reviewAll.value = { ...end, busy: false };
}

/** The items downloaded and ready to install. */
export const ready = (r: ReviewAll): ReviewAllItem[] => r.items.filter((x) => x.review !== null);

/** Update: each one reviewed installed, a new permission left unticked. */
export async function confirmReviewAll(): Promise<void> {
  const r = reviewAll.value;
  if (r === null || r.busy) return;
  reviewAll.value = { ...r, busy: true };
  await marketChange(async () => {
    for (const x of ready(r)) await api.installMarketItem(x.update.source, x.update.name, []);
  });
  reviewAll.value = null;
}

/** Cancel: every download dropped, the updates they held forgotten. */
export async function cancelReviewAll(): Promise<void> {
  const r = reviewAll.value;
  reviewAll.value = null;
  if (r === null) return;
  await marketChange(async () => {
    for (const x of r.items) await api.cancelMarketItem(x.update.source, x.update.name);
  });
}
