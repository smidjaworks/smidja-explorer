// Whether files and folders marked NSFW are shown (ADR 0079), and the words
// for a name Go left out as they are not. Apart from nsfw.ts, which marks
// them, since the toasts' texts ask too.

import * as boot from "./boot";
import { t } from "./i18n";

/** Whether files and folders marked NSFW are listed. On until the settings have been read. */
export const shown = (): boolean => boot.info.value?.settings?.showNsfw ?? true;

/** A name Go left out, as it is hidden, in words: "an NSFW file", "an NSFW folder"; any other name as it is. */
export function named(name: string, what: "file" | "folder" = "file"): string {
  return name === "" && !shown() ? t(`nsfw.unnamed.${what}`) : name;
}
