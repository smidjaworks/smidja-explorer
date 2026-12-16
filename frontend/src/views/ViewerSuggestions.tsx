// The suggestions in the viewer's panel (design boards 39 and 88, ADR 0045
// §7 "Viewer panel"): inside the Tags part, under the confirmed tags and the
// field, each group only when it has something, a flush level 3 heading:
// Suggested, Not sure, Why, the taggers on the file (ViewerTaggers.tsx),
// Conflict, New names, Ignored; "Review this file" at the end of the part's
// heading. Each suggestion is followed by its sources (board 60). The only
// markup written here is layout.

import type { JSX } from "preact";
import type { ReviewEntry } from "../api";
import { handle, run, type CommandId } from "../commands";
import { titleWith } from "../commandtext";
import { formatChoices, formatPercent, t } from "../i18n";
import * as meta from "../metadata";
import * as sugg from "../suggestions";
import { openTags, reviewGroup } from "../tabs";
import {
  Button,
  Chip,
  Heading,
  pointOf,
  PropertyList,
  Table,
  type MenuEntry,
  type TableColumn,
  type TableRow,
} from "../ui";
import { commandItem } from "./commandLines";
import * as v from "../viewer";
import { MenuAt } from "./MenuAt";
import { candidateRow, foundFrom, fromModel } from "./reviewText";
import { WhyRows } from "./WhyRows";
import { kindName } from "./kindText";
import { KindRows } from "./KindRows";
import { TaggerName, ViewerTaggers } from "./ViewerTaggers";
import { SourceChips } from "./SourceChips";
import { evidenceSources } from "./sourceText";
import { shownNameOf, tagById } from "../tagging";
import { tipOf } from "../tagcontext";

/** A new name: the name as found, the kind proposed, where it was found. */

export interface FileProps {
  /** The file shown. */
  id: number;
}

export interface EntriesProps {
  entries: readonly ReviewEntry[];
}

export interface PartsProps {
  parts: sugg.Parts;
}

/** The one muted line under the field: outside the library, not read yet, or nothing waiting. */
export function SuggestionsLine(): JSX.Element | null {
  const now = sugg.standingNow();
  if (now === "outside") return <span class="viewer__suggest-line">{t("viewer.suggest.outside")}</span>;
  if (now === "due") return <span class="viewer__suggest-line">{t("viewer.suggest.due")}</span>;
  if (now === "none") return <span class="viewer__suggest-line">{t("viewer.suggest.none")}</span>;
  return null;
}

/** The groups of what waits on the file shown; nothing outside the library or while it is read. */
export function ViewerSuggestions({ id }: FileProps): JSX.Element | null {
  const r = sugg.shown.value;
  if (!sugg.inLibrary.value || !r || r.file !== id) return null;
  const parts = sugg.partsOf(r.entries);
  return (
    <>
      <SuggestedPart parts={parts} />
      <ViewerTaggers id={id} />
      {parts.conflicts.length > 0 ? <ConflictPart entries={parts.conflicts} /> : null}
      {parts.names.length > 0 ? <NamesPart id={id} entries={parts.names} /> : null}
      {parts.ignored.length > 0 ? <IgnoredPart entries={parts.ignored} /> : null}
      <SuggestionMenu id={id} entries={r.entries} />
    </>
  );
}

// ---- suggested and not sure ----

/** Suggested with "Confirm all N", Not sure, and Why; nothing when neither has an item. */
function SuggestedPart({ parts }: PartsProps): JSX.Element | null {
  const { suggested, unsure } = parts;
  if (suggested.length === 0 && unsure.length === 0) return null;
  return (
    <section class="viewer__suggest" aria-label={t("viewer.suggest.suggested")}>
      {suggested.length > 0 ? (
        <>
          <div class="viewer__suggest-head">
            <Heading level={3} flush title={t("viewer.suggest.suggested")} />
            <Button
              size="xs"
              variant="plain"
              icon="check"
              title={titleWith(t("viewer.suggest.confirmAll", { count: suggested.length }), "viewer", "confirmAll")}
              onClick={() => void sugg.confirmAll()}
            >
              {t("viewer.suggest.confirmAll", { count: suggested.length })}
            </Button>
          </div>
          <SuggestedChips entries={suggested} />
        </>
      ) : null}
      {unsure.length > 0 ? (
        <>
          <Heading level={3} flush title={t("viewer.suggest.unsure")} />
          <SuggestedChips entries={unsure} />
        </>
      ) : null}
      <WhyPart entries={[...suggested, ...unsure]} />
    </section>
  );
}

/** The chips of suggestions or Not sure items, grouped by kind as the tags are (board 39). */
function SuggestedChips({ entries }: EntriesProps): JSX.Element {
  return (
    <KindRows
      items={entries}
      typeOf={(e) => tagById(sugg.tagOf(e))?.type ?? e.type}
      nameOf={(e) => shownNameOf(sugg.tagOf(e))}
      keyOf={(e) => e.key}
      render={(e) => <SuggestedItem entry={e} />}
    />
  );
}

export interface SuggestedChipProps {
  entry: ReviewEntry;
}

/** A suggestion followed by its sources on its line; a click on a source opens Why for it (board 60). */
function SuggestedItem({ entry }: SuggestedChipProps): JSX.Element {
  const tag = sugg.tagOf(entry);
  return (
    <span class="viewer__suggest-item">
      <SuggestedChip entry={entry} />
      <SourceChips
        items={evidenceSources(entry.candidates[0]?.evidence ?? [], entry.candidates[0]?.tag ?? 0)}
        onWhy={() => sugg.explain(tag)}
        aria-label={t("source.of", { name: shownNameOf(tag) })}
      />
    </span>
  );
}

/** A suggested tag: a click on the name confirms it, the cross rejects it, a right click opens its menu. Not sure ones are muted. */
function SuggestedChip({ entry }: SuggestedChipProps): JSX.Element {
  const tag = sugg.tagOf(entry);
  const name = shownNameOf(tag);
  const onContextMenu = (event: MouseEvent): void => {
    event.preventDefault();
    sugg.openMenu({ tag }, pointOf(event));
  };
  return (
    <Chip
      variant="suggested"
      {...tipOf(tag)}
      muted={entry.kind === "unsure"}
      confidence={formatPercent(entry.score)}
      onClick={() => void sugg.confirm(tag)}
      pressIcon="check"
      pressLabel={t("viewer.suggest.confirm", { name })}
      onRemove={() => void sugg.reject(tag)}
      removeLabel={t("viewer.suggest.reject", { name })}
      onContextMenu={onContextMenu}
    >
      {name}
    </Chip>
  );
}

/** One row of Why: the tag, where it was found and how sure. */
const whyRow = (e: ReviewEntry): { label: string; value: string } => ({
  label: shownNameOf(sugg.tagOf(e)),
  value: t("review.why.value", { text: foundFrom(e.candidates[0]), score: formatPercent(e.score) }),
});

/** The row of the file shown, for the face a suggestion was found by. */
const shownRow = (): ReturnType<typeof v.row> => {
  const id = v.file();
  return id === undefined ? undefined : v.row(id);
};

/** Why, folded and remembered: a row per item, and the evidence of the tag a chip's menu asked about. */
function WhyPart({ entries }: EntriesProps): JSX.Element {
  const open = meta.panel.value.why;
  const asked = entries.find((e) => sugg.tagOf(e) === sugg.whyTag.value);
  return (
    <>
      <Heading
        level={3}
        flush
        title={t("viewer.suggest.why")}
        open={open}
        onToggle={sugg.setWhyOpen}
        toggleLabel={t(open ? "viewer.suggest.why.hide" : "viewer.suggest.why.show")}
      />
      {open ? <PropertyList items={entries.map(whyRow)} /> : null}
      {open && asked ? (
        <>
          <Heading level={3} flush title={t("viewer.suggest.why.of", { name: shownNameOf(sugg.tagOf(asked)) })} />
          <WhyRows entry={asked} file={shownRow()} />
        </>
      ) : null}
    </>
  );
}

// ---- conflicts ----

/** The conflicts on the file: "It is …" for each candidate, and Neither. */
function ConflictPart({ entries }: EntriesProps): JSX.Element {
  return (
    <section class="viewer__suggest" aria-label={t("viewer.suggest.conflict")}>
      <Heading level={3} flush title={t("viewer.suggest.conflict")} />
      {entries.map((e) => (
        <Conflict key={e.key} entry={e} />
      ))}
    </section>
  );
}

export interface ConflictProps {
  entry: ReviewEntry;
}

/** One conflict: its question, each candidate with where it was found, and the answers. */
function Conflict({ entry }: ConflictProps): JSX.Element {
  // In the order of the key, by tag ID, as the review screen names it.
  const candidates = [...entry.candidates].sort((a, b) => a.tag - b.tag);
  const names = formatChoices(candidates.map((c) => shownNameOf(c.tag)).filter((n) => n !== ""));
  return (
    <>
      <span class="viewer__suggest-question">{t("review.conflict.title", { kind: kindName(entry.type), names })}</span>
      <PropertyList items={candidates.map(candidateRow)} />
      <div class="viewer__actions">
        {candidates.map((c) => (
          <Button key={c.tag} size="sm" onClick={() => void sugg.pick(entry.key, c.tag)}>
            {t("review.conflict.pick", { name: shownNameOf(c.tag) })}
          </Button>
        ))}
        <Button size="sm" variant="quiet" onClick={() => void sugg.pick(entry.key, 0)}>
          {t("review.conflict.neither")}
        </Button>
      </div>
    </>
  );
}

// ---- new names ----

export interface NamesPartProps {
  id: number;
  entries: readonly ReviewEntry[];
}

/** The new names on the file, one chosen, and the answers for it. */
function NamesPart({ id, entries }: NamesPartProps): JSX.Element {
  const chosen = sugg.chosen(entries);
  return (
    <section class="viewer__suggest viewer__suggest--names" aria-label={t("viewer.suggest.names")}>
      <Heading level={3} flush title={t("viewer.suggest.names")} />
      <Table
        aria-label={t("viewer.suggest.names.table")}
        columns={nameColumns()}
        rows={entries}
        draw={nameRow}
        chosen={chosen?.key ?? ""}
        onChoose={(e) => void (sugg.chosenName.value = e.key)}
      />
      {chosen ? <TaggerName entry={chosen} /> : null}
      {chosen ? <NameActions id={id} entry={chosen} /> : null}
    </section>
  );
}

/** The columns of the new names: the name, its kind, what it was found from; nothing sorts. */
const nameColumns = (): TableColumn<"name" | "kind" | "from">[] => [
  { key: "name", label: t("review.names.head.name"), width: "minmax(0, 1fr)" },
  { key: "kind", label: t("review.names.head.kind"), width: "var(--column-short)" },
  { key: "from", label: t("review.conflict.found"), width: "minmax(0, 1fr)" },
];

/** One new name as a row; a click or the keys choose it. */
const nameRow = (entry: ReviewEntry): TableRow => ({
  key: entry.key,
  cells: [entry.name, kindName(entry.type), foundFrom(entry.candidates[0])],
});

export interface NameActionsProps {
  id: number;
  entry: ReviewEntry;
}

/** Create the tag and Not a tag in place; Another name for… opens the review tab on the name, with Review's rules. */
function NameActions({ id, entry }: NameActionsProps): JSX.Element {
  const banner = entry.candidates[0]?.evidence.some(fromModel) ?? false; // the banner has "Create it"
  return (
    <div class="viewer__actions">
      {banner ? null : (
        <Button size="sm" onClick={() => void sugg.createTag(entry)}>
          {t("review.name.create")}
        </Button>
      )}
      <Button size="sm" onClick={() => reviewGroup("unresolved", entry.key, id)}>
        {t("review.name.same")}
      </Button>
      <Button size="sm" variant="quiet" onClick={() => void sugg.notATag(entry)}>
        {t("review.name.not")}
      </Button>
    </div>
  );
}

// ---- ignored, and the review tab ----

/** The names of the file's evidence the merge drops, folded; nothing to answer. */
function IgnoredPart({ entries }: EntriesProps): JSX.Element {
  const open = sugg.ignoredOpen.value;
  return (
    <section class="viewer__suggest" aria-label={t("viewer.suggest.ignored", { count: entries.length })}>
      <Heading
        level={3}
        flush
        title={t("viewer.suggest.ignored", { count: entries.length })}
        open={open}
        onToggle={(next) => (sugg.ignoredOpen.value = next)}
        toggleLabel={t(open ? "viewer.suggest.ignored.hide" : "viewer.suggest.ignored.show")}
      />
      {open ? (
        <PropertyList items={entries.map((e) => ({ label: e.name, value: foundFrom(e.candidates[0]) }))} />
      ) : null}
    </section>
  );
}

export interface FileEntriesProps {
  id: number;
  entries: readonly ReviewEntry[];
}

/** Opens the review tab on the group of the file's first item, with the file under the cursor. */
function reviewFile(id: number, entries: readonly ReviewEntry[]): void {
  const first = sugg.firstItem(entries);
  if (first && first.kind !== "ignored") reviewGroup(first.kind, first.key, id);
}

/** "Review this file" at the end of the Tags part's heading, while something waits on the file; nothing otherwise. */
export function ReviewThisFile({ id }: FileProps): JSX.Element | null {
  const r = sugg.shown.value;
  if (!sugg.inLibrary.value || r?.file !== id || !sugg.waits(r.entries)) return null;
  return (
    <Button size="xs" variant="plain" icon="tag" onClick={() => reviewFile(id, r.entries)}>
      {t("viewer.suggest.review")}
    </Button>
  );
}

/** What a chip's menu runs: the commands of a suggested tag (commands.ts). */
type ChipCommand = CommandId<"suggestion">;

/** What each line of a chip's menu does; Enter and Backspace on the chip (ui/Chip) confirm and reject as the first two. */
handle("suggestion", {
  confirm: ({ tag }) => void sugg.confirm(tag),
  reject: ({ tag }) => void sugg.reject(tag),
  why: ({ tag }) => sugg.explain(tag),
  manage: ({ tag }) => openTags(tag),
  review: ({ file, entries }) => reviewFile(file, entries),
});

/** The items of a suggested chip's menu. */
const menuItems = (on: sugg.ChipTarget): MenuEntry<ChipCommand>[] => [
  commandItem("suggestion", "confirm", { active: true }, on),
  commandItem("suggestion", "reject", {}, on),
  "-",
  commandItem("suggestion", "why", {}, on),
  commandItem("suggestion", "manage", {}, on),
  commandItem("suggestion", "review", {}, on),
];

/** The open menu of a suggested chip, or nothing. A press outside closes it. */
function SuggestionMenu({ id, entries }: FileEntriesProps): JSX.Element | null {
  const open = sugg.menu.value;
  if (!open) return null;
  const on: sugg.ChipTarget = { tag: open.tag, file: id, entries };
  return (
    <MenuAt
      at={open.at}
      label={t("viewer.suggest.menu.label", { name: shownNameOf(open.tag) })}
      items={menuItems(on)}
      onSelect={(command) => run("suggestion", command, on)}
      onClose={sugg.closeMenu}
    />
  );
}
