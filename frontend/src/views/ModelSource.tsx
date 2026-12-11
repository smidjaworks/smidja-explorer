// The From line of a model (board 217): the repositories its files come
// from, each a link that opens its page in the browser, in the model's row
// and in the question before its download; in the row, Files checked once
// its files passed the check. A part of the GPU pack has its own From line,
// the download it comes in (board 217, 5).

import type { JSX } from "preact";
import type { Model } from "../api";
import { formatAndParts, t } from "../i18n";
import { openPage } from "../modelactions";
import { addressLabel, fileSource, sourcePages } from "../modelsource";
import { Button, Status } from "../ui";

export interface ModelFromProps {
  model: Model;
  /** Files checked at the end: an installed model's files passed their check. */
  checked?: boolean;
}

export interface SourceLinkProps {
  page: string;
}

/** One repository's page as a plain link with the external mark. */
function SourceLink({ page }: SourceLinkProps): JSX.Element {
  const address = addressLabel(page);
  return (
    <Button
      variant="plain"
      size="xs"
      icon="external"
      title={t("models.from.open", { address })}
      onClick={() => void openPage(page)}
    >
      {address}
    </Button>
  );
}

/** "From" and each page the model's files come from, listed as the language lists them ("A, B and C"); nothing for a model without one. */
export function ModelFrom({ model, checked = false }: ModelFromProps): JSX.Element | null {
  const pages = sourcePages(
    model.homepage,
    model.files.map((f) => f.url),
  );
  if (pages.length === 0) return null;
  return (
    <span class="models__from">
      <span class="hint">{t("models.from")}</span>
      <span class="models__from-pages">
        {formatAndParts(pages).map((part, i) =>
          part.item ? (
            <SourceLink key={i} page={part.text} />
          ) : (
            <span key={i} class="hint">
              {part.text}
            </span>
          ),
        )}
      </span>
      {checked ? (
        <Status tone="ok" icon="check">
          {t("models.from.checked")}
        </Status>
      ) : null}
    </span>
  );
}

export interface PartFromProps {
  /** The address of the download the part comes in; "" when the app holds its text. */
  from: string;
}

/** "From" and where one part of a pack is downloaded: its repository's page as a link, else its host; nothing without an address. */
export function PartFrom({ from }: PartFromProps): JSX.Element | null {
  if (from === "") return null;
  const source = fileSource(from);
  return (
    <span class="models__from">
      <span class="hint">{t("models.from")}</span>
      {source.page !== "" ? <SourceLink page={source.page} /> : <span class="ap-mono">{source.label}</span>}
    </span>
  );
}
