// The settings (design boards 7 and 19), as far as they are built: the
// library folders, and the section "Files" with the switch that allows
// deleting. They are a tab of their own (ADR 0022); Back and Escape close
// it. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { LibraryDir } from "../api";
import { asking } from "../deleting";
import { errorText, t } from "../i18n";
import * as lib from "../library";
import * as set from "../settings";
import { closeSettings } from "../tabs";
import { Banner, Button, SidebarRow, Switch } from "../ui";
import { OrderRows } from "./SortOrder";

/** Escape goes back to the folder. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.key !== "Escape" || asking.value) return;
  event.preventDefault();
  closeSettings();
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
    void lib.load();
    return () => {
      window.removeEventListener("keydown", onKey);
      if (before instanceof HTMLElement) before.focus();
    };
  }, []);
  return (
    <div class="settings" ref={root} tabIndex={-1}>
      <div class="panel settings__bar">
        <Button icon="chevron-left" onClick={closeSettings}>
          {t("settings.back")}
        </Button>
        <span class="settings__title">{t("settings.title")}</span>
      </div>
      <div class="settings__body">
        <nav class="panel settings__sections" aria-label={t("settings.sections")}>
          {set.sections.map((id) => (
            <SidebarRow
              key={id}
              label={t(`settings.section.${id}`)}
              current={set.section.value === id}
              onClick={() => (set.section.value = id)}
            />
          ))}
        </nav>
        <div class="panel settings__content">{set.section.value === "folders" ? <Folders /> : <Files />}</div>
      </div>
    </div>
  );
}

/** The library folders: the list, the button that adds one, and why the last one was refused. */
function Folders(): JSX.Element {
  const refused = lib.refused.value;
  return (
    <section class="settings__section settings__section--wide">
      <div class="settings__head">
        <h2 class="settings__heading">{t("settings.library.title")}</h2>
        <Button variant="primary" onClick={() => void lib.add(t("settings.library.pick"))}>
          {t("settings.library.add")}
        </Button>
      </div>
      <p class="settings__hint">{t("settings.library.hint")}</p>
      {refused ? (
        <Banner
          tone="warn"
          title={t("settings.library.refused")}
          action={t("settings.library.dismiss")}
          onAction={lib.dismiss}
        >
          {errorText(refused)}
        </Banner>
      ) : null}
      {lib.folders.value.map((folder) => (
        <LibraryFolder key={folder.id} folder={folder} />
      ))}
    </section>
  );
}

export interface LibraryFolderProps {
  folder: LibraryDir;
}

/** One library folder: its path, how many files it holds, how far its walk is, and the way out. */
function LibraryFolder({ folder }: LibraryFolderProps): JSX.Element {
  return (
    <div class="settings__row">
      <span class="settings__path">{folder.path}</span>
      <span class="settings__count">{t("files.count", { count: folder.files })}</span>
      <ScanState folder={folder} />
      <Button variant="quiet" size="sm" onClick={() => void lib.remove(folder.path)}>
        {t("settings.library.remove")}
      </Button>
    </div>
  );
}

export interface ScanStateProps {
  folder: LibraryDir;
}

/** How far the walk of a library folder is, or that it is watched; nothing when it is neither. */
function ScanState({ folder }: ScanStateProps): JSX.Element | null {
  switch (folder.state) {
    case "scanning":
      return <span class="settings__state">{t("settings.library.scanning", { count: folder.scanned })}</span>;
    case "waiting":
      return <span class="settings__state">{t("settings.library.waiting")}</span>;
    case "watching":
      return <span class="settings__state settings__state--ok">{t("settings.library.watching")}</span>;
    case "missing":
      return <span class="settings__state settings__state--warn">{t("settings.library.missing")}</span>;
    case "failed":
      return <span class="settings__state settings__state--warn">{t("settings.library.failed")}</span>;
    default:
      return null;
  }
}

/** The section on what the app may do to files, and the order folders follow. */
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
      <h3 class="settings__subheading">{t("settings.defaultOrder")}</h3>
      <div class="settings__order">
        <OrderRows order={set.defaultOrder()} onChange={(next) => void set.setDefaultOrder(next)} />
      </div>
      <p class="settings__hint">{t("settings.defaultOrder.hint")}</p>
    </section>
  );
}
