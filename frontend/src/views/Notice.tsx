// The toast: what just happened, for a few seconds, over the bottom of the window.

import type { JSX } from "preact";
import { t } from "../i18n";
import { notice, type Notice as Told } from "../notice";
import { Toast } from "../ui";

const sentences = {
  copied: "toast.pathsCopied",
  deleted: "toast.deleted",
  skipped: "toast.skipped",
} as const satisfies Record<Told["kind"], string>;

/** The toast for the last thing done, or nothing. */
export function Notice(): JSX.Element | null {
  const now = notice.value;
  if (!now) return null;
  return (
    <div class="toast-spot">
      <Toast>{t(sentences[now.kind], { count: now.count })}</Toast>
    </div>
  );
}
