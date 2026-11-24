// The toast: what just happened, for a few seconds, over the bottom of the window.

import type { JSX } from "preact";
import { notice } from "../actions";
import { t } from "../i18n";
import { Toast } from "../ui";

/** The toast for the last thing done, or nothing. */
export function Notice(): JSX.Element | null {
  const now = notice.value;
  if (!now) return null;
  return (
    <div class="toast-spot">
      <Toast>{t("toast.pathsCopied", { count: now.count })}</Toast>
    </div>
  );
}
