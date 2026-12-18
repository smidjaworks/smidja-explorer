// The system the app runs on, as far as its texts are concerned (ADR 0030):
// Linux has texts of its own where Windows's name a thing of Windows's
// (linux/en.ts, linux/cs.ts). Every other system, and the time before Boot
// has answered, reads the Windows texts.

import { signal, type ReadonlySignal } from "@preact/signals";

/** A system with texts of its own. */
export type System = "windows" | "linux";

const active = signal<System>("windows");

/** The system whose texts are shown. A component that reads it is drawn again when it changes. */
export const system: ReadonlySignal<System> = active;

/** Takes the system's code from Boot (api.BootInfo.system): "linux" has texts of its own, any other code reads Windows's. */
export function setSystem(code: string): void {
  active.value = code === "linux" ? "linux" : "windows";
}
