// The problem of a place's last press (boards 196 to 198), as the design
// system's InlineError says a failure of a form or a dialog goes: a danger
// InlineError above the buttons. A call that failed, with Try again sending
// the same press; a refusal before it left, "not reachable" only when the
// tool could not be reached, Try again only where it can help, and Show
// again when Go no longer keeps the view; a reply that did not fit, with
// Open log. The extension switched off is no failure of the press: a warn
// Banner with Open log (the dialog draws it at the top of its body).

import type { JSX } from "preact";
import type { ApiError } from "../api";
import { isGoneRefusal, unreachable, type PlaceProblem } from "../extensionplace";
import { failureText } from "../extensionstate";
import { errorText, t } from "../i18n";
import { Banner, InlineError } from "../ui";
import { openExtensionLog } from "./openExtension";

/** The one button of a problem: Try again (the same press), Show again (the view asked anew), Open log, or none. */
export type ProblemAction = "retry" | "showAgain" | "log" | null;

/** Whether sending the same press again can help after a refusal: the tool not reachable, too many calls at once, or the app's own trouble. */
const retryHelps = (err: ApiError): boolean =>
  unreachable(err) || err.reason === "extension_too_many" || !(err.reason ?? "").startsWith("extension");

/** What a refusal says, and its button. */
function refusedWords(err: ApiError, name: string): { text: string; action: ProblemAction } {
  const why = errorText(err);
  if (isGoneRefusal(err)) return { text: t("ext.dialog.gone"), action: "showAgain" };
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
      return { text: t("ext.dialog.misfit"), action: "log" };
    case "off":
      return { text: t("ext.dialog.off", { name }), action: "log" };
  }
}

export interface PlaceProblemLineProps {
  problem: PlaceProblem;
  /** The extension's name. */
  name: string;
  /** The extension's ID, for Open log. */
  extension: string;
  /** Try again: the same press sent again. */
  onRetry: () => void;
  /** Show again: the view asked anew; without it (the dialog) the problem has no button. */
  onShowAgain?: () => void;
}

/** The button's words and its call, when it has one. */
function actionOf(
  action: ProblemAction,
  { extension, onRetry, onShowAgain }: Pick<PlaceProblemLineProps, "extension" | "onRetry" | "onShowAgain">,
): { action?: string; onAction?: () => void } {
  if (action === "retry") return { action: t("ext.frame.tryAgain"), onAction: onRetry };
  if (action === "log") return { action: t("ext.frame.log"), onAction: () => openExtensionLog(extension) };
  if (action === "showAgain" && onShowAgain) return { action: t("ext.dialog.showAgain"), onAction: onShowAgain };
  return {};
}

export interface OffBannerProps {
  name: string;
  extension: string;
}

/** The extension switched off while its view is open: nothing more is sent; Open log. */
export function OffBanner({ name, extension }: OffBannerProps): JSX.Element {
  return (
    <Banner tone="warn" action={t("ext.frame.log")} onAction={() => openExtensionLog(extension)}>
      {t("ext.dialog.off", { name })}
    </Banner>
  );
}

/** The problem of the last press of a place: switched off as a warn Banner, any other as an InlineError. */
export function PlaceProblemLine(props: PlaceProblemLineProps): JSX.Element {
  const { problem: p, name, extension } = props;
  if (p.kind === "off") return <OffBanner name={name} extension={extension} />;
  const { text, action } = problemWords(p, name);
  return <InlineError {...actionOf(action, props)}>{text}</InlineError>;
}
