// The active language (ADR 0030). English is the only one until a later
// phase; the setting that chooses it comes with the second language.

import { signal, type ReadonlySignal } from "@preact/signals";

/** The code of a language the build has. It is also its `Intl` locale. */
export type Language = "en";

/** Every language the build has. */
export const languages: readonly Language[] = ["en"];

const active = signal<Language>("en");

/** The language on screen. A component that reads it is drawn again when it changes. */
export const language: ReadonlySignal<Language> = active;

export function setLanguage(next: Language): void {
  active.value = next;
}
