// The settings (design boards 7, 19, 98 and UiAbout), one tab drawn as
// every tool tab (board 98): over the browser, closed by its cross, Escape
// or Ctrl+W, no Back bar of its own. At the left the section list in
// groups (Library, Models and work, Data, App), at the right the section:
// the library folders and what is excluded from them, Files, Tags, the
// sidebar (board 103), the viewer (board 102), Browsing, Models whole
// (board 99) with Compare the taggers as its sub-page, background work,
// Backup and transfer, Thumbnails, storage with the data folder (board 70),
// the window and tray (board 162), appearance, the language (board 119),
// keyboard, Updates and "About and diagnostics" (board 176). A search over
// the sections at the top of the list (Ctrl+F) finds a setting by its words.
// The only markup written here is layout.

import * as groups from "../filegroups";
import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { LibraryDir } from "../api";
import { formatNumber, t } from "../i18n";
import { setSpacing, spacing, spacings } from "../gridspacing";
import * as assistants from "../assistants";
import * as extensions from "../extensions";
import { attentionCount } from "../extensionstate";
import * as ex from "../exclusions";
import * as leaving from "../leaving";
import * as lib from "../library";
import { sortRows, type Columns } from "../listview";
import { setShown } from "../nsfwhiding";
import { shown } from "../nsfwshown";
import * as set from "../settings";
import { handle, run } from "../commands";
import * as sf from "../settingsfind";
import { commandFor } from "../keymap";
import { closeSettings } from "../tabs";
import { themes } from "../theme";
import { Button, SegmentedControl, SettingRow, SidebarRow, Status, Switch, Heading, Table, useTableSort } from "../ui";
import type { TableColumn, TableRow } from "../ui";
import { AboutPage } from "./About";
import { AssistantsSection } from "./Assistants";
import { ExtensionsSection } from "./Extensions";
import { PrivacySection } from "./Privacy";
import { FileLogSettings } from "./FileLogSettings";
import { DataSection } from "./DataFolder";
import { ModelsPage } from "./Models";
import { LanguageSection } from "./SettingsLanguage";
import { StorageSection } from "./SettingsStorage";
import { Exclusions } from "./Exclusions";
import { HiddenNotes } from "./HiddenNotes";
import { RefusedBanner } from "./RefusedBanner";
import { FolderOverlaps } from "./FolderOverlaps";
import { BackgroundSection, WindowSection } from "./SettingsMore";
import { KeyboardSection } from "./SettingsKeyboard";
import { BrowsingSection, ThumbnailsSection, UpdatesSection } from "./SettingsMoved";
import { SettingsFound, SettingsSearchField, useMarkHit } from "./SettingsSearch";
import { SidebarSettings } from "./SettingsSidebar";
import { ViewerSettings } from "./SettingsViewer";
import { TagsSection } from "./TagSettings";
import { ComparePage } from "./TaggerCompare";
import { toolKeys } from "./takesKeys";
import { ToolTab } from "./ToolTab";
import { SectionGuide } from "./LearnMore";

/** Ctrl+F (or Ctrl+K): the cursor into the search over the sections. */
handle("settings", { find: sf.askFocus });

/** Alt+Left or Backspace: back from a sub-page to its section, as in a folder; Ctrl+F into the search. */
function backKey(event: KeyboardEvent): void {
  if (commandFor("settings", event) === "find") {
    event.preventDefault();
    run("settings", "find");
    return;
  }
  const back = (event.altKey && event.key === "ArrowLeft") || (event.key === "Backspace" && !event.altKey);
  if (back && set.back()) event.preventDefault();
}

/** Escape closes the tab, or first empties the search; Alt+Left and Backspace go back from a sub-page; Ctrl+F finds, from a field too. */
const onKey = toolKeys({
  close: () => (sf.search.value === "" ? closeSettings() : (sf.search.value = "")),
  act: backKey,
  inField: (event) => commandFor("settings", event) === "find",
});

/** The settings over the browser, or nothing while they are closed. */
export function Settings(): JSX.Element | null {
  return set.open.value ? <OpenSettings /> : null;
}

/** The open tab: the section list and the section. It takes the keyboard while it is open and gives it back after. */
function OpenSettings(): JSX.Element {
  useEffect(() => void Promise.all([lib.load(), ex.load(), assistants.load()]), []);
  const markRef = useMarkHit();
  return (
    <ToolTab name="settings" onKey={onKey}>
      <div class="settings__body">
        <SectionList />
        <div class="panel settings__content" ref={markRef}>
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
      <SettingsSearchField />
      {sf.search.value.trim() === "" ? <SectionGroups /> : <SettingsFound />}
      <p class="hint">{t("settings.savedAtOnce")}</p>
    </nav>
  );
}

/** The groups of sections, each under its level 3 heading. */
function SectionGroups(): JSX.Element {
  return (
    <>
      {set.groups.map((g) => (
        <div key={g.id} class="settings__group">
          <Heading level={3} title={t(`settings.group.${g.id}`)} />
          {g.sections.map((id) => (
            <SidebarRow
              key={id}
              label={t(`settings.section.${id}`)}
              current={set.section.value === id}
              {...sectionMark(id)}
              onClick={() => set.goTo(id)}
            />
          ))}
        </div>
      ))}
    </>
  );
}

/** What a section's row says beside its name: On for Assistants, the extensions that need attention as an alert. */
function sectionMark(id: set.Section): { note?: string; count?: string; alert?: boolean } {
  if (id === "assistants" && assistants.isOn(assistants.state.value)) return { note: t("settings.section.on") };
  const l = extensions.list.value;
  const n = id === "extensions" && l !== null ? attentionCount(l.extensions, l.on) : 0;
  return n > 0 ? { count: formatNumber(n), alert: true } : {};
}

/** The library folders, what is excluded from them, and the folders whose Not in the library note is hidden (board 168). */
function FoldersPage(): JSX.Element {
  return (
    <>
      <Folders />
      <Exclusions />
      <HiddenNotes />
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
  browsing: BrowsingSection,
  sidebar: SidebarSettings,
  viewer: ViewerSettings,
  models: ModelsSection,
  background: BackgroundSection,
  data: DataSection,
  thumbnails: ThumbnailsSection,
  storage: StorageSection,
  window: WindowSection,
  appearance: Appearance,
  language: LanguageSection,
  privacy: PrivacySection,
  assistants: AssistantsSection,
  extensions: ExtensionsSection,
  keyboard: KeyboardSection,
  updates: UpdatesSection,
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
      <SectionGuide section="appearance" />
      <SettingRow
        title={t("settings.theme")}
        control={
          <SegmentedControl
            aria-label={t("settings.theme")}
            options={themes.map((value) => ({ value, label: t(`settings.theme.${value}`) }))}
            value={set.theme()}
            onChange={(next) => void set.setTheme(next)}
          />
        }
      />
      <SettingRow
        title={t("settings.spacing")}
        hint={t("settings.spacing.hint")}
        control={
          <SegmentedControl
            aria-label={t("settings.spacing")}
            options={spacings.map((value) => ({ value, label: t(`settings.spacing.${value}`) }))}
            value={spacing.value}
            onChange={setSpacing}
          />
        }
      />
    </section>
  );
}

/** The page's one title, Folders (board 184), then the library folders: the table, the button that adds one, why the last one was refused, the overlaps with the app's folders, and the switch for hidden files. */
function Folders(): JSX.Element {
  const refused = lib.refused.value;
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.folders")} />
      <SectionGuide section="folders" />
      <Heading
        level={2}
        title={t("settings.library.title")}
        action={t("settings.library.add")}
        onAction={() => void lib.add(t("settings.library.pick"))}
      >
        {t("settings.library.hint")}
      </Heading>
      <RefusedBanner title={t("settings.library.refused")} error={refused} onDismiss={lib.dismiss} />
      <FolderOverlaps />
      <FolderTable />
      <SettingRow
        title={t("settings.showHidden")}
        controlId="folders-show-hidden"
        control={<Switch checked={set.showHidden()} onChange={(on) => void set.setShowHidden(on)} />}
      />
      <SettingRow
        title={t("settings.showNsfw")}
        hint={t("settings.showNsfw.hint")}
        controlId="folders-show-nsfw"
        control={<Switch checked={shown()} onChange={(on) => void setShown(on)} />}
      />
      <SettingRow
        title={t("settings.showAppFiles")}
        controlId="folders-show-app-files"
        control={<Switch checked={set.showAppFiles()} onChange={(on) => void set.setShowAppFiles(on)} />}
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
    width: "var(--column-short)",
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
        <Button
          variant="plain"
          size="xs"
          aria-label={t("settings.library.remove.label", { path: folder.path })}
          onClick={() => void leaving.askRemove(folder.path)}
        >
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

/** What is grouped by its name (board 257). */
function GroupSettings(): JSX.Element {
  return (
    <>
      <Heading level={2} title={t("settings.groups")}>
        {t("settings.groups.hint")}
      </Heading>
      {groups.GROUPED.map((by) => (
        <SettingRow
          key={by}
          title={t(`settings.groups.${by}`)}
          hint={t(`settings.groups.${by}.hint`)}
          controlId={`settings-${by}`}
          control={<Switch checked={groups.isGrouped(by)} onChange={(on) => void groups.setGrouped(by, on)} />}
        />
      ))}
    </>
  );
}

/** The section on what the app may do to files, and the file log. */
function Files(): JSX.Element {
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.files")} />
      <SectionGuide section="files" />
      <SettingRow
        title={t("settings.allowDelete")}
        hint={t("settings.allowDelete.how")}
        controlId="settings-allow-delete"
        control={<Switch checked={set.allowDelete()} onChange={(on) => void set.setAllowDelete(on)} />}
      >
        {set.allowDelete() ? null : <span class="hint">{t("settings.allowDelete.off")}</span>}
      </SettingRow>
      <FileLogSettings />
      <GroupSettings />
    </section>
  );
}
