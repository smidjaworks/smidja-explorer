// The Tags part of the viewer's panel (design boards 24, 39 and 88): a
// Disclosure like every part, open at first and kept with the panel's
// folds, folded to how many tags and suggestions; Review this file at its
// end while something waits. Inside: the file's tags grouped by kind, the
// field that adds one, then the suggestions and their groups (Not sure,
// Why, Taggers on this file, ...) as flush level 3 headings.

import type { JSX } from "preact";
import type { TagOnFile } from "../api";
import { formatPercent, t } from "../i18n";
import * as meta from "../metadata";
import * as nsfw from "../nsfw";
import * as sugg from "../suggestions";
import { ruleMade } from "../tagrules";
import { Button, Chip, Disclosure, SourceChip } from "../ui";
import { shownTagName } from "../shipped";
import * as tagging from "../tagging";
import * as v from "../viewer";
import { KindRows } from "./KindRows";
import { TagField } from "./TagField";
import { onTagContextMenu } from "./TagMenu";
import { ReviewThisFile, SuggestionsLine, ViewerSuggestions } from "./ViewerSuggestions";
import { tipOf } from "../tagcontext";

export interface ViewerTagsProps {
  /** The file shown. */
  id: number;
}

export interface FileTagProps {
  tag: TagOnFile;
}

/** A tag on the file shown, with the cross that takes it off; NSFW says what it does (board 232). */
function FileTag({ tag }: FileTagProps): JSX.Element {
  return (
    <Chip
      {...(isNsfw(tag) ? { title: t("nsfw.tag.title") } : tipOf(tag.tag))}
      onRemove={() => void v.untag(tag.tag)}
      removeLabel={t("tags.takeOff", { name: shownTagName(tag) })}
      onContextMenu={onTagContextMenu(tag.tag)}
    >
      {shownTagName(tag)}
    </Chip>
  );
}

/** A tag a rule put on (board 262): it says so, with how sure the image model was; Confirm makes it the owner's, Not … takes it off. */
function RuledTag({ tag }: FileTagProps): JSX.Element {
  const name = shownTagName(tag);
  return (
    <div class="viewer__ruled">
      <span class="viewer__suggest-item">
        <FileTag tag={tag} />
        <SourceChip
          source="examples"
          label={t("tagrule.by")}
          score={formatPercent(tag.score)}
          title={t("tagrule.by.title", { name })}
        />
      </span>
      <div class="viewer__actions">
        <Button size="sm" onClick={() => void v.confirmTag(tag.tag)}>
          {t("tagrule.confirm")}
        </Button>
        <Button size="sm" variant="quiet" onClick={() => void v.untag(tag.tag)}>
          {t("tagrule.not", { name })}
        </Button>
      </div>
    </div>
  );
}

/** The folded part on one line: "3 tags · 2 suggested · 1 not sure", each count only when it has one. */
export function tagsSummary(id: number): string {
  const count = v.fileTags.value?.file === id ? v.fileTags.value.tags.length : 0;
  const pieces = [count === 0 ? t("viewer.tags.none") : t("viewer.tags.count", { count })];
  const r = sugg.shown.value;
  if (sugg.inLibrary.value && r?.file === id) {
    const { suggested, unsure } = sugg.partsOf(r.entries);
    if (suggested.length > 0) pieces.push(t("viewer.tags.suggested", { count: suggested.length }));
    if (unsure.length > 0) pieces.push(t("viewer.tags.unsure", { count: unsure.length }));
  }
  return meta.joined(pieces);
}

/** Whether a tag on the file is the app's own NSFW. */
const isNsfw = (tag: TagOnFile): boolean => nsfw.isTag(tagging.tagById(tag.tag));

/** The tags of the file grouped by kind, NSFW before them all, the field that adds one, and the line under it. */
function FileTags({ id }: ViewerTagsProps): JSX.Element {
  const tags = v.fileTags.value?.tags ?? [];
  const mark = tags.find(isNsfw);
  const others = tags.filter((x) => x !== mark);
  return (
    <div class="viewer__tags">
      {mark ? (
        <div class="tag-list">
          <FileTag tag={mark} />
        </div>
      ) : null}
      {others.length > 0 ? (
        <KindRows
          items={others}
          typeOf={(x) => x.type}
          nameOf={(x) => x.name}
          keyOf={(x) => x.tag}
          render={(x) => (ruleMade(x) ? <RuledTag tag={x} /> : <FileTag tag={x} />)}
        />
      ) : null}
      <TagField
        on={new Set([...tags.map((x) => x.tag), ...tagging.notFor([id])])}
        onAdd={(tag) => void v.tag(tag)}
        takesT
      />
      <SuggestionsLine />
    </div>
  );
}

/** The Tags part of the panel: the file's tags and what waits on it, in one fold. */
export function ViewerTags({ id }: ViewerTagsProps): JSX.Element {
  return (
    <Disclosure
      title={t("tags.title")}
      open={meta.isOpen("tags")}
      onToggle={(open) => meta.setOpen("tags", open)}
      summary={tagsSummary(id)}
      end={<ReviewThisFile id={id} />}
    >
      <FileTags id={id} />
      <ViewerSuggestions id={id} />
    </Disclosure>
  );
}
