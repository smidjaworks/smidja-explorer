// The chosen tag in the tag manager (design boards 32, 38 and 243), in one
// column, from the wide breakpoint in two, what follows the links beside the
// form (frame 5), and from the broad one in three, the description and the
// links between them (frame 7): its picture (board 230) and name, its
// files and suggested files, kind and which files it applies to (board 59),
// its other names (TagManagerIdentity.tsx), its description with the hint of
// why to write one, its links (board 111) and relations; then the rarely used
// sections, folded with a line each (TagManagerFolds.tsx): how it is scored
// (phase 4) with "Find images for this tag", how it is suggested from the
// descriptions (TagManagerContext.tsx), a character's series and a person's
// Recognise by face (TagManagerFaces.tsx); across the bottom, what can be
// done with it. Every change is saved at once: a name on Enter or on leaving
// the field, a description on leaving it. The only markup written here is
// layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { Tag, TagKind } from "../api";
import { formatNumber, formatPercent, formatShortDateTime, t } from "../i18n";
import { nameOf } from "../modelnames";
import { findImagesFor, reviewTag, showTagged } from "../tabs";
import * as tm from "../tagmanager";
import * as scoring from "../tagscoring";
import { isKind } from "../kinds";
import { run } from "../commands";
import { shownTagName } from "../shipped";
import * as tagging from "../tagging";
import * as tp from "../tagpicture";
import { Button, Field, PropertyList, SegmentedControl, type MenuEntry, MenuButton, pointOf } from "../ui";
import { kindName } from "./kindText";
import { JoinHelp } from "./JoinHelp";
import { TagField, type NewRow } from "./TagField";
import { OtherNames, Relations, SeriesChips } from "./TagManagerIdentity";
import { HowSuggested, TagLinks } from "./TagManagerContext";
import { ByFace } from "./TagManagerFaces";
import { TagPicture } from "./TagPicture";
import { TagFold, scoringSummary } from "./TagManagerFolds";
import { pictureLines } from "./TagPictureMenu";
import { describes } from "../tagcontext";

export interface TagPanelProps {
  tag: Tag;
}

/**
 * Everything about one tag (board 243): the form, what it is and is called; its words, what it means; then what it
 * goes with, the rarely used sections folded, and the actions: one column, two in a wide panel (frame 5), three in
 * a broad one (frame 7).
 */
export function TagPanel({ tag }: TagPanelProps): JSX.Element {
  return (
    <div class="tagman__tag tagman__tag--columns">
      <div class="tagman__form">
        <PanelHead tag={tag} />
        <Counts tag={tag} />
        <div class="tagman__choices">
          <KindPicker tag={tag} />
          <MediaChoice tag={tag} />
        </div>
        <OtherNames tag={tag} />
      </div>
      <div class="tagman__words">
        <Description key={tag.description} tag={tag} />
        <TagLinks key={tag.id} tag={tag} />
      </div>
      <div class="tagman__more">
        <Relations tag={tag} />
        <RarelyUsed tag={tag} />
        <Actions tag={tag} />
      </div>
    </div>
  );
}

/** The rarely used sections, each folded with its line (board 243): how it is scored and suggested, the series, by face. */
function RarelyUsed({ tag }: TagPanelProps): JSX.Element {
  return (
    <div class="tagman__folds">
      {scoring.shown() ? <Scoring tag={tag} /> : null}
      <HowSuggested tag={tag} />
      {tag.type === "character" ? <SeriesChips tag={tag} /> : null}
      <ByFace tag={tag} />
    </div>
  );
}

/** The tag's picture at 72 px beside its name, with what can be done with the picture under the name (board 230, 1). */
function PanelHead({ tag }: TagPanelProps): JSX.Element {
  const on = (event?: MouseEvent): tagging.TagTarget => ({ tag: tag.id, at: event ? pointOf(event) : { x: 0, y: 0 } });
  const square = tag.picture !== undefined && tag.picture !== null && !tag.picture.gone;
  return (
    <div class="tagman__head">
      <TagPicture
        large
        tag={tag}
        aria-label={t("tagpic.of", { name: shownTagName(tag) })}
        onClick={(event) => run("tag", square ? "pictureSquare" : "pictureChoose", on(event))}
      />
      <div class="tagman__headwords">
        <NameField key={tag.name} tag={tag} />
        <MenuButton
          size="sm"
          label={t(tp.shownOf(tag) === "icon" ? "tagpic.choose" : "tagpic.change")}
          items={pictureLines(tag, on().at)}
          onSelect={(command) => run("tag", command, on())}
        />
      </div>
    </div>
  );
}

/** On how many files the tag is, confirmed and only suggested. */
function onFiles({ count, suggested }: Tag): string {
  if (suggested === 0) return count === 0 ? t("tagman.onNoFile") : t("tagman.onFiles", { count });
  if (count === 0) return t("tagman.onNoFileSuggested", { count: suggested });
  return t("tagman.onFilesSuggested", { count, suggested: formatNumber(suggested) });
}

/** The counts, and "Review N suggested", which opens the review tab on the tag. */
function Counts({ tag }: TagPanelProps): JSX.Element {
  return (
    <div class="tagman__counts">
      <span class="tagman__note">{onFiles(tag)}</span>
      {tag.suggested > 0 ? (
        <Button size="sm" variant="plain" onClick={() => reviewTag(tag.id)}>
          {t("tagman.reviewSuggested", { count: tag.suggested })}
        </Button>
      ) : null}
    </div>
  );
}

/** What leaving a part of the panel does: called once the focus has left it altogether. */
const onLeave =
  (done: () => void) =>
  (event: FocusEvent): void => {
    const to = event.relatedTarget;
    if (!(to instanceof Node) || !(event.currentTarget instanceof Node) || !event.currentTarget.contains(to)) done();
  };

/** The name as typed, saved by `save`; an empty name, and Esc, put the stored name back. */
function useNameText(tag: Tag): {
  text: string;
  setText: (text: string) => void;
  save: () => void;
  key: (e: KeyboardEvent) => void;
} {
  const [text, setText] = useState(tag.name);
  const save = (): void => {
    if (text.trim() === "") setText(tag.name);
    else void tm.rename(text);
  };
  const key = (event: KeyboardEvent): void => {
    if (event.key !== "Escape" || text === tag.name) return;
    event.preventDefault();
    event.stopPropagation();
    tm.nameTaken.value = null;
    setText(tag.name);
  };
  return { text, setText, save, key };
}

/** The name: saved on Enter and on leaving the field, Esc and an empty name keeping the stored one; a name taken in the kind offers the merge. */
function NameField({ tag }: TagPanelProps): JSX.Element {
  const { text, setText, save, key } = useNameText(tag);
  const taken = tm.nameTaken.value;
  const submit = (event: Event): void => {
    event.preventDefault();
    save();
  };
  return (
    <form class="tagman__name" onSubmit={submit} onFocusOut={onLeave(save)} onKeyDown={key}>
      <Field
        label={t("tagman.name")}
        spellcheck={false}
        value={text}
        {...(tag.builtin === "" ? {} : { disabled: true, hint: t("nsfw.appTag") })}
        {...(taken ? { error: t("tagman.nameTaken", { kind: kindName(taken.type), name: taken.name }) } : {})}
        onChange={setText}
      />
      {taken ? (
        <div class="tagman__row-actions">
          <Button size="sm" onClick={() => void tm.merge(taken)}>
            {t("tagman.mergeIntoIt")}
          </Button>
        </div>
      ) : null}
    </form>
  );
}

export interface ChoiceProps<V extends string | number> {
  label: string;
  value: string;
  items: MenuEntry<V>[];
  /** Why it cannot be chosen now; none while it can. */
  reason?: string | undefined;
  onSelect: (value: V) => void;
}

/** A label over a picker whose list opens under it. */
function Choice<V extends string | number>({ label, value, items, reason, onSelect }: ChoiceProps<V>): JSX.Element {
  return (
    <div class="tagman__choice">
      <span class="tagman__note">{label}</span>
      <MenuButton
        value={value}
        menuLabel={label}
        items={items}
        onSelect={onSelect}
        {...(reason === undefined ? {} : { disabled: true, title: reason })}
      />
    </div>
  );
}

/** The kind; one whose name is taken offers the merge, as a rename does. */
function KindPicker({ tag }: TagPanelProps): JSX.Element {
  const items = tm.kindOrder().map((kind): MenuEntry<TagKind> => ({
    value: kind,
    label: kindName(kind),
    checked: kind === tag.type,
  }));
  return (
    <Choice
      label={t("tagman.kind")}
      value={kindName(tag.type)}
      items={items}
      reason={tag.builtin === "" ? undefined : t("nsfw.appTag")}
      onSelect={(k) => void tm.setKind(k)}
    />
  );
}

/** "Applies to" (board 59, ADR 0053): any file, images or videos; one step of undo. */
function MediaChoice({ tag }: TagPanelProps): JSX.Element {
  const label = t("tags.media.label");
  return (
    <div class="tagman__media">
      <span class="tagman__note">{label}</span>
      <SegmentedControl
        aria-label={label}
        options={tagging.MEDIA.map((value) => ({ value, label: t(`tags.media.${value}`) }))}
        value={tagging.mediaOf(tag)}
        onChange={(media) => void tm.setMedia(media)}
      />
    </div>
  );
}

/** The description's height in lines: the panel has the room, so a few sentences show whole (board 243). */
const DESCRIPTION_ROWS = 6;

/** What an image with the tag shows; saved on leaving the field. */
function Description({ tag }: TagPanelProps): JSX.Element {
  const [text, setText] = useState(tag.description);
  return (
    <div onFocusOut={onLeave(() => void tm.describe(text))}>
      <Field
        multiline
        rows={DESCRIPTION_ROWS}
        label={t("tagman.description")}
        value={text}
        {...(describes(tag.type) ? { hint: t("tagman.description.hint") } : {})}
        onChange={setText}
      />
    </div>
  );
}

/** "Merge into…"'s last row (board 49): the rename that keeps the old name, while no tag of the kind has the very name. */
const renameRow =
  (tag: Tag) =>
  (name: string): NewRow | null =>
    tm.kindHas(tm.tags.value, tag.type, name) ? null : { label: t("tagman.mergeRename", { name, old: tag.name }) };

/** Across the bottom under a hairline: merge and show the files, then delete apart at the end, in the danger tone with its count (boards 172 and 243); the merge first asks which tag to merge into, or the name to rename to. The help on merge or other name follows. */
function Actions({ tag }: TagPanelProps): JSX.Element {
  const into = (target: Tag | string): void =>
    void (typeof target === "string" ? tm.renameKeeping(target) : tm.merge(target));
  // A tag that comes with the app (NSFW) stays as it is (board 232)
  const kept = tag.builtin === "" ? {} : { disabled: true, reason: t("nsfw.appTag") };
  return (
    <div class="tagman__tag-actions">
      <div class="tagman__row-actions">
        <Button size="sm" {...kept} onClick={() => (tm.choosingTarget.value = !tm.choosingTarget.value)}>
          {t("tagman.merge")}
        </Button>
        <Button size="sm" variant="quiet" onClick={() => void showTagged(tag.id)}>
          {t("tagman.showFiles")}
        </Button>
        <div class="tagman__danger">
          <Button size="sm" variant="danger" icon="trash" {...kept} onClick={() => void tm.remove(tag)}>
            {tag.count > 0 ? t("tagman.deleteFrom", { count: tag.count }) : t("tagman.delete")}
          </Button>
        </div>
      </div>
      {tm.choosingTarget.value ? (
        <TagField
          autoFocus
          allowNew={false}
          {...(isKind(tag.type) ? { only: tag.type } : {})}
          on={new Set([tag.id])}
          label={t("tagman.mergeTarget")}
          placeholder={t("tagman.mergeTarget")}
          newRow={renameRow(tag)}
          onAdd={into}
        />
      ) : null}
      <JoinHelp hint={t("tagman.join.hint")} />
    </div>
  );
}

// ---- how the tag is scored (board 38, phase 4) ----

/** The panel's longer words of how it is scored. */
function scoredLong(sc: scoring.Scored): string {
  if (sc.how === "examples")
    return t("tagman.scored.examplesLong", { count: sc.examples, rejected: sc.rule?.negatives ?? 0 });
  if (sc.how === "description") return t("tagman.scored.descriptionLong", { need: sc.needed });
  return t("tagman.scored.noneLong", { have: sc.examples, need: sc.needed });
}

/** The rows: scored, when the rule was fitted and for which model, and from what score it suggests. */
function scoringRows(sc: scoring.Scored): { label: string; value: string }[] {
  const rows = [{ label: t("tagman.scoring.scored"), value: scoredLong(sc) }];
  const rule = sc.rule;
  if (rule && rule.fittedMs > 0) {
    const fitted = t("tagman.scoring.fittedFor", {
      time: formatShortDateTime(rule.fittedMs),
      model: nameOf(scoring.state.value?.embedder ?? ""),
    });
    rows.push({
      label: t("tagman.scoring.fitted"),
      value: rule.due ? t("tagman.scoring.again", { text: fitted }) : fitted,
    });
  }
  if (rule && rule.suggestsAt > 0)
    rows.push({
      label: t("tagman.scoring.suggests"),
      value: t("tagman.scoring.from", { score: formatPercent(rule.suggestsAt) }),
    });
  return rows;
}

/** How the tag is scored, and "Find images for this tag" once it can be; folded with its line (board 243). */
function Scoring({ tag }: TagPanelProps): JSX.Element {
  const sc = scoring.scoredOf(tag);
  return (
    <TagFold part="tagScoring" title={t("tagman.scoring")} summary={scoringSummary(sc)}>
      <PropertyList items={scoringRows(sc)} />
      {sc.how === "none" ? null : (
        <div class="tagman__row-actions">
          <Button size="sm" onClick={() => findImagesFor(tag.id)}>
            {t("tagmatch.find")}
          </Button>
        </div>
      )}
    </TagFold>
  );
}
