// The files the grid draws, told to Go so the job queue hands out their
// jobs first (ADR 0026): their IDs in the order drawn, sent once the
// drawing has stayed the same for a moment, and only when they changed.

import * as api from "./api";

/** How long the drawn files stay the same before they are sent, in ms. */
export const SETTLE_MS = 250;

/** Tells Go which files are on screen. */
export interface OnScreen {
  /** The files drawn now, in order; sent once they stay so for the wait. */
  show(ids: readonly number[]): void;
}

/** Sends the files on screen through `send`, `wait` ms after the last change, when they differ from those sent last. */
export function onScreen(send: (ids: readonly number[]) => void, wait: number = SETTLE_MS): OnScreen {
  let sent: readonly number[] = [];
  let timer: ReturnType<typeof setTimeout> | undefined;
  return {
    show(ids) {
      clearTimeout(timer);
      timer = setTimeout(() => {
        if (same(ids, sent)) return;
        sent = [...ids];
        send(sent);
      }, wait);
    },
  };
}

const same = (a: readonly number[], b: readonly number[]): boolean =>
  a.length === b.length && a.every((id, i) => id === b[i]);

/** The app's one: what the browsing grid draws. A refusal only loses the order, so it is not shown. */
export const visible: OnScreen = onScreen((ids) => void api.setVisible(ids).catch(() => undefined));
