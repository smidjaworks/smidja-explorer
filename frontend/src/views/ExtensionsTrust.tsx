// The Extensions tab's short trust line (boards 224 to 226): one line with
// the shield, the same on Discover, Installed and an extension's page, and
// How they are checked, which opens the levels in a dialog; at its end,
// on Discover, how many are listed and Read again.

import type { ComponentChildren, JSX } from "preact";
import { useState } from "preact/hooks";
import { t } from "../i18n";
import { Button, Dialog, Icon, PropertyList } from "../ui";

export interface TrustLineProps {
  /** At the line's end: Discover's count and Read again. */
  end?: ComponentChildren;
}

/** The line: each extension runs as you, starts off and gets only what you allow; How they are checked. */
export function TrustLine({ end }: TrustLineProps): JSX.Element {
  const [open, setOpen] = useState(false);
  return (
    <div class="extab__trust">
      <span class="extab__trustline">
        <Icon name="shield" size={14} />
        <span>{t("extab.trust")}</span>
        <Button variant="plain" size="xs" onClick={() => setOpen(true)}>
          {t("extab.trust.how")}
        </Button>
      </span>
      {end !== undefined ? <span class="extab__trustend">{end}</span> : null}
      {open ? <LevelsDialog onClose={() => setOpen(false)} /> : null}
    </div>
  );
}

export interface LevelsDialogProps {
  onClose: () => void;
}

/** The levels a listed version can have, each with what it means (ADR 0076). */
function LevelsDialog({ onClose }: LevelsDialogProps): JSX.Element {
  const levels = (["signed", "verified", "reviewed"] as const).map((level) => ({
    label: t(`ext.trust.${level}`),
    value: t(`ext.trust.${level}.line`),
  }));
  return (
    <Dialog title={t("extab.trust.title")} cancel={t("extab.trust.close")} onCancel={onClose} width={560}>
      <p>{t("extab.trust.body")}</p>
      <PropertyList items={levels} />
      <p class="hint">{t("extab.trust.least")}</p>
    </Dialog>
  );
}
