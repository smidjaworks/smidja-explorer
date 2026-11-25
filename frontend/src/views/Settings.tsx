// The settings (design boards 7, 19 and UiAbout), as far as they are built:
// the library folders and what is excluded from them, the section "Files"
// with the switch that allows deleting, the data folder and thumbnails,
// background work, appearance, keyboard, and "About and diagnostics". They
// are a tab of their own (ADR 0022); Back and Escape close it. The only
// markup written here is layout.

import type { JSX } from "preact";
import type { LibraryDir } from "../api";
import { t } from "../i18n";
import * as ex from "../exclusions";
import * as lib from "../library";
import * as set from "../settings";
import { closeSettings } from "../tabs";
import { themes } from "../theme";
import { Button, Checkbox, SegmentedControl, SidebarRow, Status, Switch } from "../ui";
import { AboutPage } from "./About";
import { DataSection } from "./DataFolder";
import { Exclusions } from "./Exclusions";
import { RefusedBanner } from "./RefusedBanner";
import { BackgroundSection, KeyboardSection } from "./SettingsMore";
import { OrderRows } from "./SortOrder";
import { questionOpen, useTakesKeys } from "./takesKeys";

/** A field with text in it: Escape there is the field's, not the screen's. */
const holdsText = (target: EventTarget | null): boolean =>
  (target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) && target.value !== "";

/** Escape goes back to the folder, unless it was pressed in a field with text in it. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.key !== "Escape" || questionOpen() || holdsText(event.target)) return;
  event.preventDefault();
  closeSettings();
}

/** The settings over the browser, or nothing while they are closed. */
export function Settings(): JSX.Element | null {
  return set.open.value ? <OpenSettings /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenSettings(): JSX.Element {
  const root = useTakesKeys(onKey, () => void Promise.all([lib.load(), ex.load()]));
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
        <div class="panel settings__content">
          <SectionContent />
        </div>
      </div>
    </div>
  );
}

/** The section chosen in the list. */
function SectionContent(): JSX.Element {
  switch (set.section.value) {
    case "folders":
      return (
        <>
          <Folders />
          <Exclusions />
        </>
      );
    case "data":
      return <DataSection />;
    case "background":
      return <BackgroundSection />;
    case "appearance":
      return <Appearance />;
    case "keyboard":
      return <KeyboardSection />;
    case "about":
      return <AboutPage />;
    default:
      return <Files />;
  }
}

/** The theme: Paper, Graphite, or the one Windows uses. */
function Appearance(): JSX.Element {
  return (
    <section class="settings__section settings__section--wide">
      <h2 class="settings__heading">{t("settings.section.appearance")}</h2>
      <div class="settings__row settings__row--plain">
        <span class="settings__label">{t("settings.theme")}</span>
        <SegmentedControl
          aria-label={t("settings.theme")}
          options={themes.map((value) => ({ value, label: t(`settings.theme.${value}`) }))}
          value={set.theme()}
          onChange={(next) => void set.setTheme(next)}
        />
      </div>
    </section>
  );
}

/** The library folders: the list, the button that adds one, why the last one was refused, and the switch for hidden files. */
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
      <p class="hint">{t("settings.library.hint")}</p>
      <RefusedBanner title={t("settings.library.refused")} error={refused} onDismiss={lib.dismiss} />
      {lib.folders.value.map((folder) => (
        <LibraryFolder key={folder.id} folder={folder} />
      ))}
      <Checkbox
        label={t("settings.showHidden")}
        checked={set.showHidden()}
        onChange={(on) => void set.setShowHidden(on)}
      />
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
      return <Status>{t("settings.library.scanning", { count: folder.scanned })}</Status>;
    case "waiting":
      return <Status>{t("settings.library.waiting")}</Status>;
    case "watching":
      return <Status tone="ok">{t("settings.library.watching")}</Status>;
    case "missing":
      return <Status tone="warn">{t("settings.library.missing")}</Status>;
    case "failed":
      return <Status tone="danger">{t("settings.library.failed")}</Status>;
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
      <p class="hint">{t("settings.allowDelete.off")}</p>
      <p class="hint">{t("settings.allowDelete.how")}</p>
      <h3 class="settings__subheading">{t("settings.defaultOrder")}</h3>
      <div class="settings__order">
        <OrderRows order={set.defaultOrder()} onChange={(next) => void set.setDefaultOrder(next)} />
      </div>
      <p class="hint">{t("settings.defaultOrder.hint")}</p>
    </section>
  );
}
