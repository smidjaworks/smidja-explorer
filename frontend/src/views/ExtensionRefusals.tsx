// Why the last change in the Extensions tab was refused (board 210): one
// place for every view of the tab and for Settings › Extensions, since a
// change started in one view (an update from Updates, an install from
// Discover) is refused by the extensions or by the marketplace, whichever
// the owner is shown meanwhile.

import type { JSX } from "preact";
import * as x from "../extensions";
import { t } from "../i18n";
import * as m from "../market";
import { RefusedBanner } from "./RefusedBanner";

/** The extensions' refusal and the marketplace's, or nothing while there is none. */
export function ExtensionRefusals(): JSX.Element {
  return (
    <>
      <RefusedBanner title={t("ext.refused")} error={x.refused.value} onDismiss={x.dismiss} />
      <RefusedBanner title={t("market.refused")} error={m.refused.value} onDismiss={m.dismiss} />
    </>
  );
}
