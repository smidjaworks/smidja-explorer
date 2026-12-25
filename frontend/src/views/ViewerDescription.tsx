// The Description part of the viewer's panel (boards 83, 86 and 88): a
// Disclosure like every part, open at first, after Metadata and before the
// tags. What the picture shows, in the description model's words: the text,
// its fields under it, one mute line of who made it; the state in the
// Queue's words while there is none; a menu at the end of the heading:
// Copy, Search with this description, Describe again. Opened from a search,
// the words that matched are marked, and a sentence's two estimates stand
// under it. Edit puts your words in place of the model's (board 96), the
// model's then kept under Earlier; All descriptions opens their tab.

import type { JSX } from "preact";
import type * as api from "../api";
import * as ask from "../describeask";
import * as describing from "../describing";
import { searchWith } from "../describesearch";
import { formatPercent, t } from "../i18n";
import * as meta from "../metadata";
import { bothSources, matchOf } from "../searching";
import * as src from "../sources";
import * as s from "../state";
import { openDescriptions, openModels, openQueue } from "../tabs";
import {
  Button,
  Dialog,
  Disclosure,
  Field,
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

/** What a state's button does: Describe this folder… asks about the folder the viewer's file is in. */
function act(action: LineAction, id: number): void {
  if (action === "queue") openQueue();
  else if (action === "models") openModels();
  else if (action === "folder") askFolderOf();
  else void describing.describeNow([id]);
}

/** "Describe this folder…" from the viewer: the open folder, when it is a library folder. */
function askFolderOf(): void {
  const dir = s.location.value?.dir;
  if (dir?.library) ask.askFolder(dir.id);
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
      {line.second ? <SecondAction id={id} action={line.second} /> : null}
    </>
  );
}

export interface SecondActionProps {
  id: number;
  action: LineAction;
}

/** A state's second button, under its line. */
function SecondAction({ id, action }: SecondActionProps): JSX.Element {
  return (
    <span>
      <Button size="sm" variant="plain" onClick={() => act(action, id)}>
        {actionText(action)}
      </Button>
    </span>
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
      {d.current || d.edited ? null : <StateLine id={id} line={earlierLine()} />}
      {d.edited && d.earlier.text !== "" ? <EarlierPart earlier={d.earlier} /> : null}
    </>
  );
}

export interface EarlierPartProps {
  earlier: api.EarlierDescription;
}

/** The model's description under your words (board 96), folded. */
function EarlierPart({ earlier }: EarlierPartProps): JSX.Element {
  return (
    <Disclosure level={3} title={t("descriptions.earlier")} defaultOpen={false} summary={earlier.text}>
      <span>{earlier.text}</span>
      <span class="viewer__view-hint">{madeBy(earlier)}</span>
    </Disclosure>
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
type MenuChoice = "copy" | "search" | "all" | "edit" | "again";

/** The menu at the end of the heading: Copy and Search with a description; Describe again while a description model is in use. */
function DescriptionMenu({ id, description: d }: DescriptionMenuProps): JSX.Element | null {
  const written = d.text !== "";
  const items: MenuEntry<MenuChoice>[] = written
    ? [
        { value: "copy", label: t("description.menu.copy") },
        { value: "search", label: t("description.menu.search") },
        { value: "all", label: t("description.menu.all"), active: true },
        "-",
        { value: "edit", label: t("descriptions.edit") },
      ]
    : [];
  if (describing.inUse()) {
    items.push({ value: "again", label: t(written ? "description.menu.again" : "description.menu.now") });
  }
  if (items.length === 0) return null;
  const onSelect = (c: MenuChoice): void => {
    if (c === "copy") void describing.copy(d.text);
    else if (c === "search") void searchWith(id, d.text);
    else if (c === "all") openDescriptions();
    else if (c === "edit") describing.startEdit(id, d.text);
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

/** The Description part, once the file's detail is read, with what it is for beside the Note (board 135); nothing before, nor outside the library, whose files are never described (as Source). */
export function ViewerDescription({ id }: ViewerDescriptionProps): JSX.Element | null {
  const d = describing.of(id);
  if (!d || !(v.looking() || src.applies())) return null;
  return (
    <>
      <Disclosure
        title={t("viewer.description")}
        open={meta.isOpen("description")}
        onToggle={(open) => meta.setOpen("description", open)}
        summary={summaryOf(d, describing.inUse())}
        end={<DescriptionMenu id={id} description={d} />}
      >
        <DescriptionBody id={id} description={d} />
        <p class="hint">{t("description.hint")}</p>
      </Disclosure>
      <EditDialog />
    </>
  );
}

/** "Edit the description" from the viewer's menu (board 96): your words in place of the model's. Beside the part, not in it: the menu is there while the part is folded too. */
function EditDialog(): JSX.Element | null {
  const now = describing.editing.value;
  if (!now) return null;
  return (
    <Dialog
      title={t("descriptions.edit.title")}
      confirm={t("descriptions.edit.save")}
      confirmDisabled={now.text.trim() === ""}
      cancel={t("descriptions.edit.cancel")}
      onConfirm={() => void describing.saveEdit()}
      onCancel={describing.cancelEdit}
    >
      <Field
        multiline
        aria-label={t("descriptions.edit.label")}
        hint={t("descriptions.edit.hint")}
        value={now.text}
        onChange={(text) => (describing.editing.value = { ...now, text })}
      />
    </Dialog>
  );
}
