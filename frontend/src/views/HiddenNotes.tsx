// Settings › Folders: the folders whose Not in the library banner was
// closed (board 168, Q3), each with Show again. Drawn only while there is one.
// The only markup written here is layout.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as notInLibrary from "../notinlibrary";
import { Button, Heading, Table } from "../ui";
import type { TableColumn, TableRow } from "../ui";

/** The columns: the folder's path in count type, and Show again. */
const columns = (): readonly TableColumn<"path" | "act">[] => [
  { key: "path", label: t("settings.notInLibrary.col.folder"), mono: true },
  { key: "act", label: "", width: "var(--column-word)" },
];

/** One folder as a row: its path and Show again. */
const row = (path: string): TableRow => ({
  key: path,
  cells: [
    path,
    {
      text: (
        <Button variant="plain" size="xs" onClick={() => void notInLibrary.showAgain(path)}>
          {t("settings.notInLibrary.show")}
        </Button>
      ),
    },
  ],
});

/** The folders the Not in the library banner is hidden for, with Show again; nothing while there is none. */
export function HiddenNotes(): JSX.Element | null {
  const folders = notInLibrary.hiddenFolders();
  if (folders.length === 0) return null;
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.notInLibrary.title")} />
      <p class="hint">{t("settings.notInLibrary.hint")}</p>
      <Table aria-label={t("settings.notInLibrary.table")} columns={columns()} rows={folders} draw={row} />
    </section>
  );
}
