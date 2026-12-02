// "Get the files by hand" under a model or the GPU pack (board 87): the
// entry's own note, the folder the files go in and their names and sizes,
// "Show in Explorer" (the folder made first) and "Copy the addresses"
// (each file's address and SHA-256 as text). Closed until it is opened.

import type { JSX } from "preact";
import type { Model } from "../api";
import { formatList, formatSize, t } from "../i18n";
import * as models from "../models";
import { Button, Disclosure, PropertyList } from "../ui";

export interface ModelFilesProps {
  model: Model;
}

/** The fold of the files got by hand. */
export function ModelFiles({ model }: ModelFilesProps): JSX.Element | null {
  if (model.files.length === 0) return null;
  const items = [
    { label: t("models.byHand.folder"), value: model.folder, mono: true },
    { label: t("models.byHand.files"), value: filesText(model), mono: true },
  ];
  return (
    <Disclosure level={3} title={t("models.byHand.title")}>
      <span class="models__by-hand">
        <span>{model.manual}</span>
        <PropertyList items={items} />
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
      </span>
    </Disclosure>
  );
}

/** "onnx/vision_model_fp16.onnx (186.6 MB), tokenizer.model (4.2 MB)". */
export const filesText = (m: Model): string =>
  formatList(m.files.map((f) => t("models.byHand.file", { name: f.name, size: formatSize(f.size) })));

/** What Copy the addresses puts on the clipboard: each file's name, address, SHA-256 and size, a blank line between them. */
export const addressesText = (m: Model): string =>
  m.files
    .map((f) => t("models.byHand.address", { name: f.name, url: f.url, sha256: f.sha256, size: formatSize(f.size) }))
    .join("\n\n");
