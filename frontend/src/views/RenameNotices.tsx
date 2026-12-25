// What a rename asks and reports besides its field (design board 15): the
// question when the ending changes, and the banner when the disk refused.

import type { JSX } from "preact";
import { errorText, t } from "../i18n";
import * as rn from "../renaming";
import { Banner, Dialog } from "../ui";

/** The question, as the ending goes, comes or changes. */
function question({ from, to }: rn.EndingQuestion): string {
  if (!from) return t("rename.ending.add", { to });
  if (!to) return t("rename.ending.remove", { from });
  return t("rename.ending.change", { from, to });
}

/** Asked when a file's ending changes: keep the old one, or change it. Keeping it comes first. */
export function EndingDialog(): JSX.Element | null {
  const asked = rn.ending.value;
  if (!asked) return null;
  return (
    <Dialog
      title={question(asked)}
      cancel={asked.from ? t("rename.ending.keep", { from: asked.from }) : t("rename.ending.leaveOff")}
      confirm={t("rename.ending.confirm")}
      onCancel={() => void rn.answerEnding(false)}
      onConfirm={() => void rn.answerEnding(true)}
      onClose={rn.cancel}
    >
      <p>{t("rename.ending.body")}</p>
    </Dialog>
  );
}

/**
 * The rename the disk refused, with Try again, until the next rename. One the
 * disk made and the library could not record has nothing to try again.
 */
export function RenameBanner(): JSX.Element | null {
  const refused = rn.refused.value;
  if (!refused) return null;
  const again =
    refused.error.reason === "rename_unrecorded"
      ? {}
      : { action: t("rename.tryAgain"), onAction: () => void rn.tryAgain() };
  return (
    <div class="rename-banner">
      <Banner tone="danger" {...again}>
        {errorText(refused.error)}
      </Banner>
    </div>
  );
}
