// The window while the app starts (board 251): the app's name and a moving
// bar, which index.html holds so they are drawn before any code has run.
// They lie over the window until it has something to show.

import { computed, effect } from "@preact/signals";
import * as boot from "./boot";
import { t } from "./i18n";
import { failure, problem } from "./problem";
import { loading, location } from "./state";
import { toolShown } from "./tabs";

/**
 * The window has something to show: the first folder, its tiles still to come when it is slow to read, a tool's tab,
 * or why there is none (a failure, no folder to start in).
 */
export const ready = computed<boolean>(
  () =>
    location.value !== null ||
    loading.value ||
    failure.value !== null ||
    problem.value !== null ||
    (boot.info.value !== null && toolShown()) ||
    (boot.places.value !== null && boot.startDir() === undefined),
);

/** Names the bar in the language of the app, then takes the name and the bar away once the window is ready. */
export function follow(root: ParentNode = document): void {
  const shown = root.querySelector("#starting");
  if (!shown) return;
  shown.querySelector('[role="progressbar"]')?.setAttribute("aria-label", t("starting.label"));
  effect(() => {
    if (ready.value) shown.remove();
  });
}
