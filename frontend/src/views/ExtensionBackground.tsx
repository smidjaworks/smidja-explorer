// An extension's background line (step 3.4, board 191, 7): the switch that
// has it look for the sources of the files with no site yet, a few a
// minute, while the app's background work is not paused. Shown only for an
// extension that offers it; off until the owner switches it on, and only
// with Suggest sources (sources.claim) granted.

import type { JSX } from "preact";
import * as x from "../extensions";
import { formatNumber, t } from "../i18n";
import { SettingRow, Switch } from "../ui";
import type { ExtensionPartProps } from "./ExtensionParts";

/** The claim permission the line needs (internal/extensions' PermClaim). */
const CLAIM = "sources.claim";

/** Look for sources in the background: the switch, with what it does or why it cannot. */
export function ExtensionBackground({ e }: ExtensionPartProps): JSX.Element | null {
  if (!e.background.offered) return null;
  const claims = x.grantedNow(e).includes(CLAIM);
  const hint = claims
    ? t("ext.background.hint", { count: formatNumber(e.background.perMinute) })
    : t("ext.background.needsClaim");
  return (
    <SettingRow
      variant="plain"
      title={t("ext.background")}
      hint={hint}
      controlId={`ext-background-${e.id}`}
      disabled={!claims || x.awaitsReview(e)}
      control={
        <Switch
          checked={e.background.on}
          disabled={!claims || x.awaitsReview(e)}
          onChange={(on) => void x.switchBackground(e.id, on)}
        />
      }
    />
  );
}
