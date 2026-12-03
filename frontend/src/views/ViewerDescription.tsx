// The Description part of the viewer's panel (boards 83, 86 and 88): a
// Disclosure like every part, open at first, after Metadata and before the
// tags. What the picture shows, in the description model's words: the text,
// its fields under it, one mute line of who made it; the state in the
// Queue's words while there is none; a menu at the end of the heading:
// Copy, Search with this description, Describe again. Opened from a search,
// the words that matched are marked, and a sentence's two estimates stand
// under it. The model's, not the owner's: nothing here edits it.

import type { JSX } from "preact";
import type * as api from "../api";
import * as describing from "../describing";
import { formatPercent, t } from "../i18n";
import * as meta from "../metadata";
import { bothSources, matchOf } from "../searching";
import * as src from "../sources";
import * as s from "../state";
import { openModels, openQueue } from "../tabs";
import {
  Disclosure,
  Marked,
  MenuButton,
  PropertyList,
  SourceChip,
  Status,
  type MarkRange,
  type MenuEntry,
} from "../ui";
import * as v from "../viewer";
import {
  actionText,
  earlierLine,
  fieldLabel,
  lineOf,
  madeBy,
  summaryOf,
  type Line,
  type LineAction,
} from "./descriptionText";

export interface ViewerDescriptionProps {
  /** The file shown, an image. */
  id: number;
}

export interface DescriptionBodyProps {
  id: number;
  description: api.Description;
}

export interface StateLineProps {
  id: number;
  line: Line;
}

export interface DescriptionMenuProps {
  id: number;
  description: api.Description;
}

/** What a state's button does. */
function act(action: LineAction, id: number): void {
  if (action === "queue") openQueue();
  else if (action === "models") openModels();
  else void describing.describeNow([id]);
}

/** A state of the part: its Status with its button, and the line under it. */
function StateLine({ id, line }: StateLineProps): JSX.Element {
  const { action } = line;
  return (
    <>
      <Status
        tone={line.tone}
        {...(line.icon ? { icon: line.icon } : {})}
        {...(line.detail ? { detail: line.detail } : {})}
        {...(action ? { action: actionText(action), onAction: () => act(action, id) } : {})}
      >
        {line.status}
      </Status>
      {line.body ? <span class="viewer__view-hint">{line.body}</span> : null}
    </>
  );
}

/** The words of the description that matched the search the viewer walks, by UTF-16 offsets in the text; none outside a search. */
function marksIn(id: number, text: string): MarkRange[] {
  const match = matchOf(id);
  if (match?.field !== "described") return [];
  const at = text.replace(/[\n\r\t]/g, " ").indexOf(match.excerpt);
  return at < 0 ? [] : match.marks.map((m) => ({ start: m.start + at, end: m.end + at }));
}

/** A sentence's estimates of the file, by the picture and by the description, while the viewer walks its results (board 86). */
function SentenceChips({ id }: ViewerDescriptionProps): JSX.Element | null {
  const walks = v.list.value.from === undefined && bothSources(s.searched.value.search);
  const by = walks ? s.searched.value.fitBy.get(id) : undefined;
  if (!by || by.length === 0) return null;
  return (
    <div class="tag-list">
      {by.map((f) => (
        <SourceChip
          key={f.source}
          source={f.source}
          label={t(`search.by.${f.source}`)}
          score={formatPercent(f.estimate)}
        />
      ))}
    </div>
  );
}

/** The description written: the text, its fields, who made it; an earlier model's says so. */
function Written({ id, description: d }: DescriptionBodyProps): JSX.Element {
  const fields = d.fields.map((f) => ({ label: fieldLabel(f.name), value: f.value }));
  return (
    <>
      <span>
        <Marked text={d.text} marks={marksIn(id, d.text)} />
      </span>
      {fields.length > 0 ? <PropertyList items={fields} /> : null}
      <span class="viewer__view-hint">{madeBy(d)}</span>
      {d.current ? null : <StateLine id={id} line={earlierLine()} />}
    </>
  );
}

/** The part's body: the description and the state that holds a new one, or the state alone; the sentence's chips under it. */
function DescriptionBody({ id, description: d }: DescriptionBodyProps): JSX.Element {
  const line = lineOf(d, describing.inUse());
  return (
    <>
      {d.text !== "" ? <Written id={id} description={d} /> : null}
      {line ? <StateLine id={id} line={line} /> : null}
      <SentenceChips id={id} />
    </>
  );
}

/** What the part's menu does. */
type MenuChoice = "copy" | "search" | "again";

/** The menu at the end of the heading: Copy and Search with a description; Describe again while a description model is in use. */
function DescriptionMenu({ id, description: d }: DescriptionMenuProps): JSX.Element | null {
  const written = d.text !== "";
  const items: MenuEntry<MenuChoice>[] = written
    ? [
        { value: "copy", label: t("description.menu.copy") },
        { value: "search", label: t("description.menu.search") },
      ]
    : [];
  if (describing.inUse()) {
    if (written) items.push("-");
    items.push({ value: "again", label: t(written ? "description.menu.again" : "description.menu.now") });
  }
  if (items.length === 0) return null;
  const onSelect = (c: MenuChoice): void => {
    if (c === "copy") void describing.copy(d.text);
    else if (c === "search") void describing.searchWith(id, d.text);
    else void describing.describeNow([id]);
  };
  return (
    <MenuButton<MenuChoice>
      variant="plain"
      size="xs"
      iconOnly
      icon="chevron-down"
      aria-label={t("description.menu.label")}
      items={items}
      onSelect={onSelect}
    />
  );
}

/** The Description part, once the file's detail is read; nothing before, nor outside the library, whose files are never described (as Source). */
export function ViewerDescription({ id }: ViewerDescriptionProps): JSX.Element | null {
  const d = describing.of(id);
  if (!d || !(v.looking() || src.applies())) return null;
  return (
    <Disclosure
      title={t("viewer.description")}
      open={meta.partOpen("description")}
      onToggle={(open) => meta.setPartOpen("description", open)}
      summary={summaryOf(d, describing.inUse())}
      end={<DescriptionMenu id={id} description={d} />}
    >
      <DescriptionBody id={id} description={d} />
    </Disclosure>
  );
}
