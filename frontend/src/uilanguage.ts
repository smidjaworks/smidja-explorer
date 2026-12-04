// The language of the app's own words (ADR 0030, board 119): read from Go
// before the first screen of the window and of the start-up window, and
// chosen in Settings › Language. A change shows at once: every text is
// read by key while drawing, and the tray's menu follows the language
// (closing.ts).

import { signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { asChoice, languageOf, setLanguage, type LanguageChoice } from "./i18n";

/** What the owner chose; Same as Windows until they choose. */
export const choice = signal<LanguageChoice>("system");
/** Windows's display language, a BCP 47 tag ("cs-CZ"); empty when Go could not read it. */
export const windows = signal("");

const steps = failure();
/** Why the last choice was not stored; null when nothing went wrong. */
export const failed = steps.error;
/** Closes the note on why the last choice was not stored. */
export const dismiss = (): void => steps.dismiss();

/** Shows the language the choice gives, and names it on the page for the system's spelling and reading. */
function show(): void {
  const next = languageOf(choice.value, windows.value);
  setLanguage(next);
  document.documentElement.lang = next;
}

/** Reads the choice and Windows's language and shows the language; English when Go cannot say. */
export async function load(): Promise<void> {
  try {
    const info = await api.languageInfo();
    choice.value = asChoice(info.chosen);
    windows.value = info.windows;
  } catch {
    // English, the language of the build's own texts, until Go answers
  }
  show();
}

/** Shows a choice at once and stores it; the one before comes back when Go refused it. */
export async function choose(next: LanguageChoice): Promise<void> {
  const before = choice.value;
  choice.value = next;
  show();
  if (!(await steps.run(() => api.setLanguageChoice(next)))) {
    choice.value = before;
    show();
  }
}
