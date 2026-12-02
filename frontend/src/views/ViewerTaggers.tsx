// "Taggers on this file" in the viewer's panel (boards 39 and 48): each
// model that reads files of its kind, with when it read the file shown and
// how many tags it gave, or why it did not: the photo rule, the score, a
// hold of the graphics card. Without the photo tagger, a banner says so and
// opens Models. A tagger's new name shows as a banner with "Create it". The
// only markup written here is layout.

import type { JSX } from "preact";
import * as api from "../api";
import * as fm from "../filemodels";
import { formatPercent, formatShortDateTime, t } from "../i18n";
import * as jobs from "../jobs";
import * as meta from "../metadata";
import { nameOf } from "../modelnames";
import { isRole } from "../modelwork";
import * as sugg from "../suggestions";
import { openModels } from "../tabs";
import { Banner, Disclosure, PropertyList } from "../ui";
import { evidenceLabel, fromModel } from "./reviewText";
import { heldText } from "../holds";
import { roleWork } from "./workText";
import { SourceChips } from "./SourceChips";
import { evidenceSources } from "./sourceText";

export interface ViewerTaggersProps {
  /** The file shown. */
  id: number;
}

/** The part, once the file's models are read; nothing outside the library or when no model reads files. */
export function ViewerTaggers({ id }: ViewerTaggersProps): JSX.Element | null {
  const now = fm.shown.value;
  if (!sugg.inLibrary.value || !now || now.file !== id) return null;
  const listed = now.models.filter((m) => m.state !== "not_present");
  if (listed.length === 0 && !fm.photoMissing(now.models)) return null;
  return (
    <>
      {listed.length > 0 ? (
        <Disclosure
          title={t("viewer.taggers.title")}
          open={meta.panel.value.taggers}
          onToggle={(o) => meta.setOpen("taggers", o)}
        >
          <PropertyList items={listed.map(row)} />
        </Disclosure>
      ) : null}
      {fm.photoMissing(now.models) ? <PhotoMissing /> : null}
    </>
  );
}

/** "The photo tagger is not installed", with Open Models. */
function PhotoMissing(): JSX.Element {
  return (
    <Banner action={t("viewer.taggers.openModels")} onAction={openModels}>
      {t("viewer.taggers.photoMissing")}
    </Banner>
  );
}

/** A model's row: its name, and what it did with the file. */
function row(m: api.ModelOnFile): { label: string; value: string } {
  const label = m.model !== "" ? nameOf(m.model) : isRole(m.role) ? roleWork(m.role) : m.role;
  return { label, value: stateText(m) };
}

/** Why the photo tagger read the file, or did not: the answer, the folder, the score. */
function whyText(m: api.ModelOnFile): string {
  switch (m.why) {
    case "confirmed":
      return t("viewer.taggers.why.confirmed");
    case "rejected":
      return t("viewer.taggers.why.rejected");
    case "folder_always":
      return t("viewer.taggers.why.folderAlways", { folder: m.folder });
    case "folder_never":
      return t("viewer.taggers.why.folderNever", { folder: m.folder });
    case "score":
      return m.state === "not_for_it"
        ? t("viewer.taggers.why.lowScore", { score: formatPercent(m.score) })
        : t("viewer.taggers.why.score", { score: formatPercent(m.score), min: formatPercent(m.min) });
    default:
      return t("viewer.taggers.why.notScored");
  }
}

/** What a model did with the file. */
function stateText(m: api.ModelOnFile): string {
  const photo = fm.conditional(m);
  switch (m.state) {
    case "read": {
      const time = formatShortDateTime(m.readMs);
      const read = m.role.startsWith("tagger:")
        ? t("viewer.taggers.read", { time, count: m.tags })
        : t("viewer.taggers.readOnly", { time });
      return photo && m.why !== "" ? t("viewer.taggers.because", { text: read, why: whyText(m) }) : read;
    }
    case "not_for_it":
      return t("viewer.taggers.notRead", { why: whyText(m) });
    case "undecided":
      return t("viewer.taggers.waitingFor", { why: whyText(m) });
    case "failed":
      return t("viewer.taggers.failed");
    default:
      return waitingText(m);
  }
}

/** Waiting: the hold's own sentence ("Held: blender.exe is running"), or in the backlog. */
function waitingText(m: api.ModelOnFile): string {
  const held = jobs.heavyHold(m.held);
  return held ? heldText(held.hold, held.program) : t("viewer.taggers.waiting");
}

// ---- a tagger's new name ----

/** The kind as it reads inside a sentence: "a character", "a general tag". */
function kindPhrase(type: string): string {
  switch (type) {
    case "character":
      return t("viewer.taggers.name.a.character");
    case "series":
      return t("viewer.taggers.name.a.series");
    case "artist":
      return t("viewer.taggers.name.a.artist");
    case "medium":
      return t("viewer.taggers.name.a.medium");
    case "subject":
      return t("viewer.taggers.name.a.subject");
    default:
      return t("viewer.taggers.name.a.general");
  }
}

export interface TaggerNameProps {
  entry: api.ReviewEntry;
}

/** A new name a tagger gave: "No tag has the name X.", where it came from, its kind and series, and "Create it". */
export function TaggerName({ entry }: TaggerNameProps): JSX.Element | null {
  const piece = entry.candidates[0]?.evidence.find(fromModel);
  if (!piece) return null;
  const series = entry.series?.[0] ?? "";
  const what = series
    ? t("viewer.taggers.name.series", { kind: kindPhrase(entry.type), series })
    : kindPhrase(entry.type);
  return (
    <Banner
      title={t("viewer.taggers.name.title", { name: entry.name })}
      action={t("viewer.taggers.name.create")}
      onAction={() => void sugg.createTag(entry)}
    >
      {t("viewer.taggers.name.body", { from: evidenceLabel(piece), what })}
      <SourceChips
        items={evidenceSources(entry.candidates[0]?.evidence ?? [])}
        aria-label={t("source.of", { name: entry.name })}
      />
    </Banner>
  );
}
