// The problem of a place's last press (boards 196 to 198): a call that
// failed or was refused, with Try again sending the same press; a reply
// that did not fit; the extension switched off. One Banner, at the end of
// the view (over the dialog's foot).

import type { JSX } from "preact";
import type { PlaceProblem } from "../extensionplace";
import { failureWords } from "../extensionstate";
import { errorText, t } from "../i18n";
import { Banner } from "../ui";

/** What the problem says, and whether it offers Try again. */
export function problemWords(p: PlaceProblem, name: string): { text: string; retry: boolean } {
  switch (p.kind) {
    case "failed": {
      const { key, values } = failureWords(p.failure, p.code);
      const said = p.failure === "error" && p.message !== "" ? p.message : t(key);
      const why = values.code === "" ? said : t("ext.failure.withCode", { failure: said, code: values.code });
      return { text: t("ext.dialog.failed", { name, why }), retry: true };
    }
    case "refused":
      return { text: t("ext.dialog.refused", { name, why: errorText(p.error) }), retry: true };
    case "misfit":
      return { text: t("ext.dialog.misfit"), retry: false };
    case "off":
      return { text: t("ext.dialog.off", { name }), retry: false };
  }
}

export interface PlaceProblemBannerProps {
  problem: PlaceProblem;
  /** The extension's name. */
  name: string;
  /** Try again: the same press sent again. */
  onRetry: () => void;
}

/** The problem of the last press of a place. */
export function PlaceProblemBanner({ problem: p, name, onRetry }: PlaceProblemBannerProps): JSX.Element {
  const { text, retry } = problemWords(p, name);
  return (
    <Banner
      tone={p.kind === "misfit" ? "warn" : "danger"}
      {...(retry ? { action: t("ext.frame.tryAgain"), onAction: onRetry } : {})}
    >
      {text}
    </Banner>
  );
}
