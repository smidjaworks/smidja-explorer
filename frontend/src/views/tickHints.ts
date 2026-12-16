// The hints of the keys that tick files, the same on every strip that has
// them: Review's (ReviewGroup.tsx) and the Faces tab's (FacesKeys.tsx).

import { t } from "../i18n";
import type { KeyHint } from "../ui";

/** The keys that tick (board 109): one with `tick`, a run with Shift and a click or Shift and the arrows, every one with `all`. */
export const tickHints = (tick: string[], all: string[]): KeyHint[] => [
  { keys: tick, text: t("review.keys.tick") },
  { keys: [t("key.name.shift"), t("key.name.click")], text: t("review.keys.run") },
  { keys: [t("key.name.shift"), t("key.name.arrows")], text: t("review.keys.runKeys") },
  { keys: all, text: t("review.keys.all") },
];
