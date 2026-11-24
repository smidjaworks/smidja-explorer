// The settings (design board 7), as far as they are built: the section
// "Files" with the switch that allows deleting. It lies over the browser
// until the tab strip exists. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import { asking } from "../deleting";
import { t } from "../i18n";
import * as set from "../settings";
import { Button, SidebarRow, Switch } from "../ui";

/** Escape goes back to the folder. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.key !== "Escape" || asking.value) return;
  event.preventDefault();
  set.hide();
}

/** The settings over the browser, or nothing while they are closed. */
export function Settings(): JSX.Element | null {
  return set.open.value ? <OpenSettings /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenSettings(): JSX.Element {
  const root = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const before = document.activeElement;
    root.current!.focus();
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
      if (before instanceof HTMLElement) before.focus();
    };
  }, []);
  return (
    <div class="settings" ref={root} tabIndex={-1}>
      <div class="panel settings__bar">
        <Button icon="chevron-left" onClick={set.hide}>
          {t("settings.back")}
        </Button>
        <span class="settings__title">{t("settings.title")}</span>
      </div>
      <div class="settings__body">
        <nav class="panel settings__sections" aria-label={t("settings.sections")}>
          <SidebarRow label={t("settings.files")} current />
        </nav>
        <div class="panel settings__content">
          <Files />
        </div>
      </div>
    </div>
  );
}

/** The section on what the app may do to files. */
function Files(): JSX.Element {
  return (
    <section class="settings__section">
      <h2 class="settings__heading">{t("settings.files")}</h2>
      <Switch
        label={t("settings.allowDelete")}
        checked={set.allowDelete()}
        onChange={(on) => void set.setAllowDelete(on)}
      />
      <p class="settings__hint">{t("settings.allowDelete.off")}</p>
      <p class="settings__hint">{t("settings.allowDelete.how")}</p>
    </section>
  );
}
