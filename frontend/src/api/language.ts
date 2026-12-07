// The UI's calls to Go: the language of the app's own words (ADR 0030,
// board 119), read by the main window and the start-up window alike.
// Only the files of this folder talk to Go (ADR 0019).

import type { Language as LanguageInfo } from "../../bindings/reflib/internal/api/models";
import * as LanguageService from "../../bindings/reflib/internal/app/feature/datafolder/languageservice";

export type { LanguageInfo };

/** The language the owner chose ("system" until one is) and Windows's display language. */
export const languageInfo = (): Promise<LanguageInfo> => LanguageService.Language();
/** Stores the choice: "system", "en" or "cs". */
export const setLanguageChoice = (chosen: string): Promise<void> => LanguageService.SetLanguage(chosen);
