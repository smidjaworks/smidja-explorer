// The part of the folder settings that says what is left out of the
// library (design board 19): the excluded folders as a Table (board 68),
// the excluded names, and the .ignore file. The only markup written here is
// layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { ExcludedDir } from "../api";
import * as ex from "../exclusions";
import { t } from "../i18n";
import { sortRows, type Columns } from "../listview";
import { Button, Chip, Field, Heading, Table, useTableSort } from "../ui";
import type { TableColumn, TableRow } from "../ui";
import { RefusedBanner } from "./RefusedBanner";

/** The excluded folders and names, with what was refused last. */
export function Exclusions(): JSX.Element {
  const refused = ex.refused.value;
  return (
    <section class="settings__section">
      <div class="settings__head">
        <Heading level={1} title={t("settings.excluded.title")} />
        <Button onClick={() => void ex.excludeDir(t("settings.excluded.pick"))}>{t("settings.excluded.add")}</Button>
      </div>
      <p class="hint">{t("settings.excluded.hint")}</p>
      <RefusedBanner title={t("settings.excluded.refused")} error={refused} onDismiss={ex.dismiss} />
      <ExcludedTable />
      <ExcludedNames />
      <p class="hint">{t("settings.excluded.ignore", { file: ".ignore" })}</p>
    </section>
  );
}

/** The columns of the excluded folders that sort. */
type ExcludedSort = "path" | "why";
const EXCLUDED_SORTS: readonly ExcludedSort[] = ["path", "why"];

/** The excluded folders' columns (board 68): the path in count type, why, and the way back. */
const excludedColumns = (): readonly TableColumn<ExcludedSort | "act">[] => [
  { key: "path", label: t("settings.excluded.col.folder"), mono: true, sortable: true },
  { key: "why", label: t("settings.excluded.col.why"), width: "minmax(0, 1fr)", sortable: true },
  { key: "act", label: "", width: "var(--column-word)" },
];

/** Why a folder is excluded, in words. */
const whyText = (dir: ExcludedDir): string =>
  t(dir.why === "setting" ? "settings.excluded.chosen" : "settings.excluded.byIgnore");

/** What each sortable column of the excluded folders sorts by. */
const excludedValues: Columns<ExcludedDir, ExcludedSort> = { path: (d) => d.path, why: whyText };

/** One excluded folder as a row: its path, why, and the way back. A folder with a .ignore file comes back when the file goes. */
const excludedRow = (dir: ExcludedDir): TableRow => ({
  key: dir.path,
  cells: [dir.path, whyText(dir), { text: <ExcludedAction dir={dir} /> }],
});

export interface ExcludedActionProps {
  dir: ExcludedDir;
}

/** The way back of an excluded folder: Include again when it was chosen here, else Show the file. */
function ExcludedAction({ dir }: ExcludedActionProps): JSX.Element {
  return dir.why === "setting" ? (
    <Button
      variant="plain"
      size="xs"
      aria-label={t("settings.excluded.include.label", { path: dir.path })}
      onClick={() => void ex.includeDir(dir.path)}
    >
      {t("settings.excluded.include")}
    </Button>
  ) : (
    <Button
      variant="plain"
      size="xs"
      aria-label={t("settings.excluded.showFile.label", { path: dir.path })}
      onClick={() => void ex.showIgnoreFile(dir.path)}
    >
      {t("settings.excluded.showFile")}
    </Button>
  );
}

/** The excluded folders as a Table, by path at first, sorted again by a press on Folder or Why. */
function ExcludedTable(): JSX.Element {
  const [sort, onSort] = useTableSort<ExcludedSort>({ key: "path", dir: "ascending" }, EXCLUDED_SORTS);
  return (
    <Table
      aria-label={t("settings.excluded.table")}
      columns={excludedColumns()}
      rows={sortRows(ex.current.value.dirs, sort, excludedValues, (d) => d.path)}
      draw={excludedRow}
      sort={sort}
      onSort={onSort}
      empty={{ title: t("settings.excluded.none") }}
    />
  );
}

/** The excluded names as chips, and the field that adds one with Enter; a name that matches every file is refused under the field. */
function ExcludedNames(): JSX.Element {
  const [text, setText] = useState<string>("");
  const all = ex.matchesAll(text);
  const [tried, setTried] = useState<boolean>(false);
  const type = (next: string): void => {
    setTried(false);
    setText(next);
  };
  const submit = (e: SubmitEvent): void => {
    e.preventDefault();
    if (all) setTried(true);
    else void ex.addPattern(text).then(() => setText(""));
  };
  return (
    <div class="settings__names">
      <Heading level={3} flush title={t("settings.excluded.names")} />
      <form class="settings__chips" onSubmit={submit}>
        {ex.current.value.patterns.map((name) => (
          <Chip
            key={name}
            onRemove={() => void ex.removePattern(name)}
            removeLabel={t("settings.excluded.removeName", { name })}
          >
            {name}
          </Chip>
        ))}
        <Field
          aria-label={t("settings.excluded.addName")}
          placeholder={t("settings.excluded.addName")}
          spellcheck={false}
          value={text}
          onChange={type}
          {...(all && tried ? { error: t("settings.excluded.everything") } : {})}
        />
      </form>
      <p class="hint">{t("settings.excluded.namesHint")}</p>
    </div>
  );
}
