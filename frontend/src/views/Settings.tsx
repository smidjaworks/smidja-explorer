// The settings (design boards 7, 19, 98 and UiAbout), one tab drawn as
// every tool tab (board 98): over the browser, closed by its cross, Escape
// or Ctrl+W, no Back bar of its own. At the left the section list in
// groups (Library, Models and work, Data, App), at the right the section:
// the library folders and what is excluded from them, Files, Tags, the
// sidebar (board 103), the viewer (board 102), Models whole (board 99) with
// Compare the taggers as its sub-page, background work, the data folder
// and thumbnails, storage (board 70), the window and tray (board 162), appearance, the language (board 119),
// keyboard, and "About and diagnostics". The only markup written here is
// layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { LibraryDir } from "../api";
import { formatNumber, t } from "../i18n";
import { setSpacing, spacing, spacings } from "../gridspacing";
import * as assistants from "../assistants";
import * as ex from "../exclusions";
import * as leaving from "../leaving";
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
import { ModelsPage } from "./Models";
import { LanguageSection } from "./SettingsLanguage";
import { StorageSection } from "./SettingsStorage";
import { Exclusions } from "./Exclusions";
import { RefusedBanner } from "./RefusedBanner";
import { FolderOverlaps } from "./FolderOverlaps";
import { BackgroundSection, KeyboardSection, WindowSection } from "./SettingsMore";
import { SidebarSettings } from "./SettingsSidebar";
import { ViewerSettings } from "./SettingsViewer";
import { OrderRows } from "./SortOrder";
import { TagsSection } from "./TagSettings";
import { ComparePage } from "./TaggerCompare";
import { toolKeys } from "./takesKeys";
import { ToolTab } from "./ToolTab";

/** Alt+Left or Backspace: back from a sub-page to its section, as in a folder. */
function backKey(event: KeyboardEvent): void {
  const back = (event.altKey && event.key === "ArrowLeft") || (event.key === "Backspace" && !event.altKey);
  if (back && set.back()) event.preventDefault();
}

/** Escape closes the tab; Alt+Left and Backspace go back from a sub-page. */
const onKey = toolKeys({ close: closeSettings, act: backKey });

/** The settings over the browser, or nothing while they are closed. */
export function Settings(): JSX.Element | null {
  return set.open.value ? <OpenSettings /> : null;
}

/** The open tab: the section list and the section. It takes the keyboard while it is open and gives it back after. */
function OpenSettings(): JSX.Element {
  useEffect(() => void Promise.all([lib.load(), ex.load(), assistants.load()]), []);
  return (
    <ToolTab name="settings" onKey={onKey}>
      <div class="settings__body">
        <SectionList />
        <div class="panel settings__content">
          <SectionContent />
        </div>
      </div>
    </ToolTab>
  );
}

/** The section list in the sidebar's look (board 98): a level 3 heading per group over its sections, the current one marked. */
function SectionList(): JSX.Element {
  return (
    <nav class="panel settings__sections" aria-label={t("settings.sections")}>
      {set.groups.map((g) => (
        <div key={g.id} class="settings__group">
          <Heading level={3} title={t(`settings.group.${g.id}`)} />
          {g.sections.map((id) => (
            <SidebarRow
              key={id}
              label={t(`settings.section.${id}`)}
              current={set.section.value === id}
              {...(id === "assistants" && assistants.isOn(assistants.state.value)
                ? { note: t("settings.section.on") }
                : {})}
              onClick={() => set.goTo(id)}
            />
          ))}
        </div>
      ))}
    </nav>
  );
}

/** The library folders and what is excluded from them. */
function FoldersPage(): JSX.Element {
  return (
    <>
      <Folders />
      <Exclusions />
    </>
  );
}

/** Settings › Models (board 99), or its sub-page, Compare the taggers (board 47). */
function ModelsSection(): JSX.Element {
  return set.subpage.value === "compare" ? <ComparePage /> : <ModelsPage />;
}

/** Each section's page; a new section adds its entry here. */
const PAGES: Readonly<Record<set.Section, () => JSX.Element>> = {
  folders: FoldersPage,
  files: Files,
  tags: TagsSection,
  sidebar: SidebarSettings,
  viewer: ViewerSettings,
  models: ModelsSection,
  background: BackgroundSection,
  data: DataSection,
  storage: StorageSection,
  window: WindowSection,
  appearance: Appearance,
  language: LanguageSection,
  privacy: PrivacySection,
  assistants: AssistantsSection,
  keyboard: KeyboardSection,
  about: AboutPage,
};

/** The section chosen in the list. */
function SectionContent(): JSX.Element {
  const Page = PAGES[set.section.value];
  return <Page />;
}

/** The theme: Paper, Graphite, or the one Windows uses; the grids' spacing, Comfortable or Compact (board 154). */
function Appearance(): JSX.Element {
  return (
    <section class="settings__section">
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
      <div class="settings__row settings__row--plain">
        <span class="settings__label">{t("settings.spacing")}</span>
        <SegmentedControl
          aria-label={t("settings.spacing")}
          options={spacings.map((value) => ({ value, label: t(`settings.spacing.${value}`) }))}
          value={spacing.value}
          onChange={setSpacing}
        />
      </div>
    </section>
  );
}

/** The library folders: the table, the button that adds one, why the last one was refused, the overlaps with the app's folders, and the switch for hidden files. */
function Folders(): JSX.Element {
  const refused = lib.refused.value;
  return (
    <section class="settings__section">
      <div class="settings__head">
        <Heading level={1} title={t("settings.library.title")} />
        <Button variant="primary" onClick={() => void lib.add(t("settings.library.pick"))}>
          {t("settings.library.add")}
        </Button>
      </div>
      <p class="hint">{t("settings.library.hint")}</p>
      <RefusedBanner title={t("settings.library.refused")} error={refused} onDismiss={lib.dismiss} />
      <FolderOverlaps />
      <FolderTable />
      <Checkbox
        label={t("settings.showHidden")}
        checked={set.showHidden()}
        onChange={(on) => void set.setShowHidden(on)}
      />
      <Checkbox
        label={t("settings.showAppFiles")}
        checked={set.showAppFiles()}
        onChange={(on) => void set.setShowAppFiles(on)}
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
  { key: "act", label: "", width: "max-content" },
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
        <Button variant="plain" size="xs" onClick={() => void leaving.askRemove(folder.path)}>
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
