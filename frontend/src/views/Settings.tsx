// The settings (design boards 7, 19 and UiAbout), as far as they are built:
// the library folders and what is excluded from them, the section "Files"
// with the switch that allows deleting, which tags show where (board 59),
// the data folder and thumbnails, what the library takes on disk (board 70),
// background work, appearance, keyboard, and "About and diagnostics". They
// are a tab of their own (ADR 0022); Back and Escape close it. The only
// markup written here is layout.

import type { JSX } from "preact";
import type { LibraryDir } from "../api";
import { formatNumber, t } from "../i18n";
import * as assistants from "../assistants";
import * as ex from "../exclusions";
import * as lib from "../library";
import { sortRows, type Columns } from "../listview";
import * as set from "../settings";
import { closeSettings } from "../tabs";
import { themes } from "../theme";
import { Button, Checkbox, SegmentedControl, SidebarRow, Status, Switch, Heading, Table, useTableSort } from "../ui";
import type { TableColumn, TableRow } from "../ui";
import { AboutPage } from "./About";
import { AssistantsSection } from "./Assistants";
import { PrivacySection } from "./Privacy";
import { FileLogSettings } from "./FileLogSettings";
import { DataSection } from "./DataFolder";
import { ModelsSection } from "./ModelsSettings";
import { StorageSection } from "./SettingsStorage";
import { Exclusions } from "./Exclusions";
import { RefusedBanner } from "./RefusedBanner";
import { BackgroundSection, KeyboardSection } from "./SettingsMore";
import { OrderRows } from "./SortOrder";
import { TagsSection } from "./TagSettings";
import { escapeCloses, useTakesKeys } from "./takesKeys";

/** Escape goes back to the folder. */
const onKey = escapeCloses(closeSettings);

/** The settings over the browser, or nothing while they are closed. */
export function Settings(): JSX.Element | null {
  return set.open.value ? <OpenSettings /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenSettings(): JSX.Element {
  const root = useTakesKeys(onKey, () => void Promise.all([lib.load(), ex.load(), assistants.load()]));
  return (
    <div class="settings" ref={root} tabIndex={-1}>
      <div class="panel settings__bar">
        <Button icon="chevron-left" onClick={closeSettings}>
          {t("settings.back")}
        </Button>
        <Heading title={t("settings.title")} />
      </div>
      <div class="settings__body">
        <nav class="panel settings__sections" aria-label={t("settings.sections")}>
          {set.sections.map((id) => (
            <SidebarRow
              key={id}
              label={t(`settings.section.${id}`)}
              current={set.section.value === id}
              {...(id === "assistants" && assistants.isOn(assistants.state.value)
                ? { note: t("settings.section.on") }
                : {})}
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
    case "tags":
      return <TagsSection />;
    case "data":
      return <DataSection />;
    case "storage":
      return <StorageSection />;
    case "models":
      return <ModelsSection />;
    case "background":
      return <BackgroundSection />;
    case "appearance":
      return <Appearance />;
    case "privacy":
      return <PrivacySection />;
    case "assistants":
      return <AssistantsSection />;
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
      <Heading level={1} title={t("settings.section.appearance")} />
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

/** The library folders: the table, the button that adds one, why the last one was refused, and the switch for hidden files. */
function Folders(): JSX.Element {
  const refused = lib.refused.value;
  return (
    <section class="settings__section settings__section--wide">
      <div class="settings__head">
        <Heading level={1} title={t("settings.library.title")} />
        <Button variant="primary" onClick={() => void lib.add(t("settings.library.pick"))}>
          {t("settings.library.add")}
        </Button>
      </div>
      <p class="hint">{t("settings.library.hint")}</p>
      <RefusedBanner title={t("settings.library.refused")} error={refused} onDismiss={lib.dismiss} />
      <FolderTable />
      <Checkbox
        label={t("settings.showHidden")}
        checked={set.showHidden()}
        onChange={(on) => void set.setShowHidden(on)}
      />
    </section>
  );
}

/** The columns of the library folders that sort. */
type FolderSort = "path" | "files";
const FOLDER_SORTS: readonly FolderSort[] = ["path", "files"];

/** The library folders' columns (board 68): the path in count type, the files at the right, the walk, Remove. */
const folderColumns = (): readonly TableColumn<FolderSort | "state" | "act">[] => [
  { key: "path", label: t("settings.library.col.folder"), mono: true, sortable: true },
  {
    key: "files",
    label: t("settings.library.col.files"),
    width: "96px",
    align: "end",
    mono: true,
    sortable: true,
    first: "descending",
  },
  { key: "state", label: t("settings.library.col.state"), width: "minmax(0, 1.2fr)" },
  { key: "act", label: "", width: "88px" },
];

/** What each sortable column of the library folders sorts by. */
const folderValues: Columns<LibraryDir, FolderSort> = { path: (f) => f.path, files: (f) => f.files };

/** One library folder as a row: its path, how many files it holds, how far its walk is, and the way out. */
const folderRow = (folder: LibraryDir): TableRow => ({
  key: folder.id,
  cells: [
    folder.path,
    formatNumber(folder.files),
    { text: <ScanState folder={folder} /> },
    {
      text: (
        <Button variant="plain" size="xs" onClick={() => void lib.remove(folder.path)}>
          {t("settings.library.remove")}
        </Button>
      ),
    },
  ],
});

/** The library folders as a Table, by path at first, sorted again by a press on Folder or Files. */
function FolderTable(): JSX.Element {
  const [sort, onSort] = useTableSort<FolderSort>({ key: "path", dir: "ascending" }, FOLDER_SORTS);
  return (
    <Table
      aria-label={t("settings.library.table")}
      columns={folderColumns()}
      rows={sortRows(lib.folders.value, sort, folderValues, (f) => f.path)}
      draw={folderRow}
      sort={sort}
      onSort={onSort}
      empty={{ title: t("settings.library.none") }}
    />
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
      <Heading level={1} title={t("settings.files")} />
      <Switch
        label={t("settings.allowDelete")}
        checked={set.allowDelete()}
        onChange={(on) => void set.setAllowDelete(on)}
      />
      <p class="hint">{t("settings.allowDelete.off")}</p>
      <p class="hint">{t("settings.allowDelete.how")}</p>
      <FileLogSettings />
      <Heading level={3} flush title={t("settings.defaultOrder")} />
      <div class="settings__order">
        <OrderRows order={set.defaultOrder()} onChange={(next) => void set.setDefaultOrder(next)} />
      </div>
      <p class="hint">{t("settings.defaultOrder.hint")}</p>
    </section>
  );
}
