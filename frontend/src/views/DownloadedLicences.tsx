// About › Licences, "Downloaded models and runtime" (board 17): what was
// downloaded on request, each licence part a row with its version and
// licence; a row opens the licence with when it was accepted and where the
// files came from. With the models folder away, the rows the library keeps,
// greyed, under a note. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { DownloadedLicence } from "../api";
import { errorText, formatDate, t, textFor } from "../i18n";
import * as lic from "../modellicences";
import * as models from "../models";
import { openModels } from "../tabs";
import { Banner, Button, LicenceBlock, Heading } from "../ui";
import { spdxText } from "./modelText";

/** The part's heading, its note, and a row per licence of what was downloaded. */
export function DownloadedLicences(): JSX.Element {
  useEffect(() => void Promise.all([lic.load(), models.load()]), []);
  const rows = lic.rows.value ?? [];
  const failed = lic.failed.value;
  const path = models.state.value?.folder.path ?? "";
  return (
    <section class="licences__group" aria-label={t("about.licences.part.models")}>
      <Heading level={3} flush title={t("about.licences.part.models")} />
      <p class="hint">
        {rows.length > 0 ? t("about.models.hint", { path }) : t("about.models.none")}{" "}
        <Button size="xs" variant="plain" onClick={openModels}>
          {t("models.settings.open")}
        </Button>
      </p>
      {failed ? <Banner tone="warn">{errorText(failed)}</Banner> : null}
      {lic.away(rows) ? (
        <Banner tone="warn" title={t("models.folder.missing.title")}>
          {t("about.models.away", { path })}
        </Banner>
      ) : null}
      {rows.map((r) => (
        <Row key={lic.keyOf(r)} row={r} />
      ))}
    </section>
  );
}

export interface RowProps {
  row: DownloadedLicence;
}

/** What a row is called: the model's name, or the part of the GPU pack. */
const nameOf = (r: DownloadedLicence): string =>
  r.part === "model" ? r.name : (textFor(`models.part.${r.part}`) ?? r.name);

/** One licence part: its name, version and licence; opened, the licence with its text. */
function Row({ row }: RowProps): JSX.Element {
  const open = lic.opened.value === lic.keyOf(row);
  return (
    <details
      class={row.missing ? "licences__row models__away" : "licences__row"}
      open={open}
      onToggle={(e) => {
        if (e.currentTarget.open !== open) void lic.toggle(row);
      }}
    >
      <summary class="licences__summary">
        <span class="licences__name">{nameOf(row)}</span>
        <span class="about__value--mono">{row.version}</span>
        <span class="licences__licence">{spdxText(row.spdx)}</span>
      </summary>
      {open ? (
        <LicenceBlock
          name={nameOf(row)}
          licence={spdxText(row.spdx)}
          summary={textFor(row.summary) ?? ""}
          source={row.source}
          accepted={row.acceptedMs > 0 ? t("about.models.accepted", { date: formatDate(row.acceptedMs) }) : ""}
          open
        >
          {lic.text.value || null}
        </LicenceBlock>
      ) : null}
    </details>
  );
}
