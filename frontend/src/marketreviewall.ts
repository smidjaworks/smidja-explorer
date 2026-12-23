// Review all on Updates (board 210): every update offered downloaded and
// checked by Go one after the other, as Review… does for one, then one
// review holding each, what is new in each; Update installs them all, the
// permissions already given kept and a new one left unticked (board 192),
// Cancel drops every download. Nothing updates without it.

import * as api from "./api";
import type { ApiError, ExtensionReview, MarketUpdate } from "./api";
import { dialogSignal, turns } from "./dialogsession";
import { marketChange } from "./market";
import { waitingOffered } from "./marketupdates";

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
export const reviewAll = dialogSignal<ReviewAll>();

/** Downloads one update and reviews it; a refusal stays on its item. */
async function reviewOne(item: ReviewAllItem): Promise<ReviewAllItem> {
  const u = item.update;
  try {
    return { ...item, review: await api.reviewMarketItem(u.source, u.name, u.version) };
  } catch (err) {
    return { ...item, error: api.toApiError(err) };
  }
}

/** Which Review all is open: a loop of an earlier one, cancelled meanwhile, writes nothing into a newer one. */
const sessions = turns();

/** Drops a download Go holds; one already gone is no matter. */
async function drop(u: MarketUpdate): Promise<void> {
  try {
    await api.cancelMarketItem(u.source, u.name);
  } catch {
    // nothing held, or Go gone: nothing to drop
  }
}

/** Whether the Review all open now holds this update: then its download is that one's, not to drop. */
const heldNow = (u: MarketUpdate): boolean =>
  reviewAll.value?.items.some((x) => x.update.source === u.source && x.update.name === u.name) ?? false;

/** Review all: each update offered downloaded in turn; the dialog shows how far. */
export async function startReviewAll(): Promise<void> {
  if (reviewAll.value !== null) return;
  const list = waitingOffered.value;
  if (list.length === 0) return;
  sessions.next();
  const mine = sessions.mine();
  reviewAll.value = { items: list.map((update) => ({ update, review: null, error: null })), done: 0, busy: true };
  for (const [i, update] of list.entries()) {
    const item: ReviewAllItem = await reviewOne({ update, review: null, error: null });
    const now: ReviewAll | null = reviewAll.value;
    if (now === null || !mine()) {
      if (!heldNow(update)) await drop(update); // cancelled meanwhile: its download dropped too
      return;
    }
    reviewAll.value = { ...now, items: now.items.map((x, n) => (n === i ? item : x)), done: i + 1 };
  }
  const end = reviewAll.value;
  if (end !== null && mine()) reviewAll.value = { ...end, busy: false };
}

/** The items downloaded and ready to install; not one whose version is installed already: put over itself, Go back would lose the version before it. */
export const ready = (r: ReviewAll): ReviewAllItem[] =>
  r.items.filter((x) => x.review !== null && x.review.case !== "same");

/** Update: each one reviewed installed, a new permission left unticked. One refused stops the rest, whose downloads are dropped; so does Cancel. */
export async function confirmReviewAll(): Promise<void> {
  const r = reviewAll.value;
  if (r === null || r.busy) return;
  const mine = sessions.mine();
  reviewAll.value = { ...r, busy: true };
  const items = ready(r);
  let installed = 0;
  const ok = await marketChange(async () => {
    for (const x of items) {
      if (!mine()) return; // cancelled meanwhile: Cancel dropped the rest
      await api.installMarketItem(x.update.source, x.update.name, []);
      installed++;
    }
  });
  const left = ok ? [] : items.slice(installed);
  for (const x of [...r.items.filter((i) => i.review?.case === "same"), ...left]) await drop(x.update);
  if (mine()) reviewAll.value = null;
}

/** Cancel: every download dropped, the updates they held forgotten. */
export async function cancelReviewAll(): Promise<void> {
  const r = reviewAll.value;
  reviewAll.value = null;
  sessions.next();
  if (r === null) return;
  await marketChange(async () => {
    for (const x of r.items) await api.cancelMarketItem(x.update.source, x.update.name);
  });
}
