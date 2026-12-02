// Why something asked for was refused, with the button that lets it go:
// one banner for the library folders, the exclusions, the data folder,
// the models and the comparison of the taggers.

import type { JSX } from "preact";
import type { ApiError } from "../api";
import { errorText, t } from "../i18n";
import { Banner } from "../ui";

export interface RefusedBannerProps {
  /** What was refused, as a heading; none when the reason says it alone. */
  title?: string;
  /** Why; nothing is drawn while it is null. */
  error: ApiError | null;
  onDismiss: () => void;
}

/** The banner of a refusal, or nothing when there is none. */
export function RefusedBanner({ title, error, onDismiss }: RefusedBannerProps): JSX.Element | null {
  if (!error) return null;
  return (
    <Banner tone="warn" {...(title ? { title } : {})} action={t("settings.library.dismiss")} onAction={onDismiss}>
      {errorText(error)}
    </Banner>
  );
}
