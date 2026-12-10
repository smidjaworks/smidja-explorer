// The words of the extensions' Copy buttons, the same in the blocks, the
// frame and Settings › Extensions.

import { t } from "../../i18n";

/** A Copy button's words and its two seconds after a copy, as Snippet takes them. */
export const copyWords = (): { copyLabel: string; copiedLabel: string } => ({
  copyLabel: t("ext.copy"),
  copiedLabel: t("ext.copied"),
});
