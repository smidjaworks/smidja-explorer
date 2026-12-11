// "Where the files come from" under a model or the GPU pack (boards 87,
// 217): each file's name, the repository and commit or the host it comes
// from, its size and its SHA-256 (the two ends, the whole as its tooltip,
// Copy puts it on the clipboard), what the app checks after a download,
// then the entry's own note for getting the files by hand, the folder they
// go in, "Show in Explorer" (the folder made first) and "Copy the
// addresses" (each file's address and SHA-256 as text). Closed until it is
// opened.

import type { JSX } from "preact";
import type { Model, ModelFile } from "../api";
import { formatSize, t } from "../i18n";
import * as models from "../models";
import { fileSource, shaEnds, shortCommit } from "../modelsource";
import { Button, Disclosure, PropertyList, Table, type TableColumn, type TableRow } from "../ui";

export interface ModelFilesProps {
  model: Model;
}

type FileColumn = "name" | "from" | "size" | "sha" | "copy";

/** The table's columns: the file, where it comes from, its size, its SHA-256 and Copy. */
const fileColumns = (): readonly TableColumn<FileColumn>[] => [
  { key: "name", label: t("models.files.col.file"), width: "minmax(0, 1fr)", mono: true },
  { key: "from", label: t("models.files.col.from"), width: "minmax(0, 2fr)", mono: true },
  { key: "size", label: t("models.files.col.size"), width: "max-content", align: "end", mono: true },
  { key: "sha", label: t("models.files.col.sha"), width: "max-content", mono: true },
  { key: "copy", label: "", width: "max-content" },
];

/** Where a file comes from as its cell says it: the repository with its commit's seven characters, or the host. */
function fromText(f: ModelFile): string {
  const source = fileSource(f.url);
  return source.commit === ""
    ? source.label
    : t("models.files.from", { source: source.label, commit: shortCommit(source.commit) });
}

/** One file as a row of the table; the address and the whole SHA-256 are the tooltips of their cells. */
const fileRow = (f: ModelFile): TableRow => ({
  key: f.name,
  cells: [
    f.name,
    { text: <span title={f.url}>{fromText(f)}</span>, mono: true },
    { text: formatSize(f.size), mono: true, align: "end" },
    { text: <span title={f.sha256}>{t("models.files.sha", shaEnds(f.sha256))}</span>, mono: true },
    {
      text: (
        <Button
          size="xs"
          variant="plain"
          title={t("models.files.copyTitle", { name: f.name })}
          onClick={() => void models.copySha(f.name, f.sha256)}
        >
          {t("models.files.copy")}
        </Button>
      ),
    },
  ],
});

/** The fold of where the files come from, and how to get them by hand. */
export function ModelFiles({ model }: ModelFilesProps): JSX.Element | null {
  if (model.files.length === 0) return null;
  return (
    <Disclosure level={3} title={t("models.byHand.title")}>
      <span class="models__by-hand">
        <Table aria-label={t("models.files.table")} columns={fileColumns()} rows={model.files} draw={fileRow} />
        <span class="hint">{t("models.files.check")}</span>
        <ByHand model={model} />
      </span>
    </Disclosure>
  );
}

/** The entry's note for getting the files by hand, the folder, and the two buttons. */
function ByHand({ model }: ModelFilesProps): JSX.Element {
  return (
    <>
      <span>{model.manual}</span>
      <PropertyList items={[{ label: t("models.byHand.folder"), value: model.folder, mono: true }]} />
      <span>{t("models.byHand.then")}</span>
      <span class="models__by-hand-buttons">
        <Button size="sm" icon="folder" onClick={() => void models.showFiles(model.id)}>
          {t("models.byHand.show")}
        </Button>
        <Button
          size="sm"
          variant="plain"
          onClick={() => void models.copyAddresses(addressesText(model), model.files.length)}
        >
          {t("models.byHand.copy")}
        </Button>
      </span>
    </>
  );
}

/** What Copy the addresses puts on the clipboard: each file's name, address, SHA-256 and size, a blank line between them. */
export const addressesText = (m: Model): string =>
  m.files
    .map((f) => t("models.byHand.address", { name: f.name, url: f.url, sha256: f.sha256, size: formatSize(f.size) }))
    .join("\n\n");
