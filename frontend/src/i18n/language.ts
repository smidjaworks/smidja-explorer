// The active language (ADR 0030, board 119): English or Czech, chosen in
// Settings › Language or, by default, Windows's display language.

import { signal, type ReadonlySignal } from "@preact/signals";

/** The code of a language the build has. It is also its `Intl` locale. */
export type Language = "en" | "cs";

/** Every language the build has. */
export const languages: readonly Language[] = ["en", "cs"];

/** What Settings › Language offers: Windows's language, or one of the build's. */
export type LanguageChoice = "system" | Language;

/** The choices, in the order the settings draw them. */
export const languageChoices: readonly LanguageChoice[] = ["system", ...languages];

/** A stored value as a choice; anything else follows Windows. */
export function asChoice(value: string | undefined): LanguageChoice {
  return languageChoices.find((choice) => choice === value) ?? "system";
}

/** The language a choice shows: for "system", Windows's display language (a BCP 47 tag) when the build has it, else English. */
export function languageOf(choice: LanguageChoice, windows: string): Language {
  if (choice !== "system") return choice;
  const base = windows.toLowerCase().split(/[-_]/)[0];
  return languages.find((code) => code === base) ?? "en";
}

const active = signal<Language>("en");

/** The language on screen. A component that reads it is drawn again when it changes. */
export const language: ReadonlySignal<Language> = active;

export function setLanguage(next: Language): void {
  active.value = next;
}
