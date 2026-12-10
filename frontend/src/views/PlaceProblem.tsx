// The problem of a place's last press (boards 196 to 198): a call that
// failed, with Try again sending the same press; a refusal before it left,
// "not reachable" only when the tool could not be reached, Try again only
// where it can help, and Show again when Go no longer keeps the view; a
// reply that did not fit; the extension switched off. One Banner, at the
// end of the view (over the dialog's foot).

import type { JSX } from "preact";
import type { ApiError } from "../api";
import { unreachable, type PlaceProblem } from "../extensionplace";
import { failureText } from "../extensionstate";
import { errorText, t } from "../i18n";
import { Banner } from "../ui";

/** The one button of a problem: Try again (the same press), Show again (the view asked anew), or none. */
export type ProblemAction = "retry" | "showAgain" | null;

/** Whether sending the same press again can help after a refusal: the tool not reachable, too many calls at once, or the app's own trouble. */
const retryHelps = (err: ApiError): boolean =>
  unreachable(err) || err.reason === "extension_too_many" || !(err.reason ?? "").startsWith("extension");

/** What a refusal says, and its button. */
function refusedWords(err: ApiError, name: string): { text: string; action: ProblemAction } {
  const why = errorText(err);
  if (err.reason === "extension_dialog_gone") return { text: t("ext.dialog.gone"), action: "showAgain" };
  if (unreachable(err)) return { text: t("ext.dialog.refused", { name, why }), action: "retry" };
  return { text: t("ext.dialog.refusedOther", { name, why }), action: retryHelps(err) ? "retry" : null };
}

/** What the problem says, and its button. */
export function problemWords(p: PlaceProblem, name: string): { text: string; action: ProblemAction } {
  switch (p.kind) {
    case "failed":
      return {
        text: t("ext.dialog.failed", { name, why: failureText(p.failure, p.code, p.message) }),
        action: "retry",
      };
    case "refused":
      return refusedWords(p.error, name);
    case "misfit":
      return { text: t("ext.dialog.misfit"), action: null };
    case "off":
      return { text: t("ext.dialog.off", { name }), action: null };
  }
}

export interface PlaceProblemBannerProps {
  problem: PlaceProblem;
  /** The extension's name. */
  name: string;
  /** Try again: the same press sent again. */
  onRetry: () => void;
  /** Show again: the view asked anew; without it (the dialog) the problem has no button. */
  onShowAgain?: () => void;
}

/** The button's words and its call, when it has one. */
function actionOf(
  action: ProblemAction,
  onRetry: () => void,
  onShowAgain: (() => void) | undefined,
): { action?: string; onAction?: () => void } {
  if (action === "retry") return { action: t("ext.frame.tryAgain"), onAction: onRetry };
  if (action === "showAgain" && onShowAgain) return { action: t("ext.dialog.showAgain"), onAction: onShowAgain };
  return {};
}

/** The problem of the last press of a place. */
export function PlaceProblemBanner({ problem: p, name, onRetry, onShowAgain }: PlaceProblemBannerProps): JSX.Element {
  const { text, action } = problemWords(p, name);
  return (
    <Banner tone={p.kind === "misfit" ? "warn" : "danger"} {...actionOf(action, onRetry, onShowAgain)}>
      {text}
    </Banner>
  );
}
