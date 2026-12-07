// The Tags part of the viewer's panel (design boards 24, 39 and 88): a
// Disclosure like every part, open at first and kept with the panel's
// folds, folded to how many tags and suggestions; Review this file at its
// end while something waits. Inside: the file's tags grouped by kind, the
// field that adds one, then the suggestions and their groups (Not sure,
// Why, Taggers on this file, ...) as flush level 3 headings.

import type { JSX } from "preact";
import type { TagOnFile } from "../api";
import { t } from "../i18n";
import * as meta from "../metadata";
import * as sugg from "../suggestions";
import { Chip, Disclosure } from "../ui";
import { shownTagName } from "../shipped";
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

/** A tag on the file shown, with the cross that takes it off. */
function FileTag({ tag }: FileTagProps): JSX.Element {
  return (
    <Chip
      {...tipOf(tag.tag)}
      onRemove={() => void v.untag(tag.tag)}
      removeLabel={t("tags.takeOff", { name: shownTagName(tag) })}
      onContextMenu={onTagContextMenu(tag.tag)}
    >
      {shownTagName(tag)}
    </Chip>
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

/** The tags of the file grouped by kind, the field that adds one, and the line under it. */
function FileTags(): JSX.Element {
  const tags = v.fileTags.value?.tags ?? [];
  return (
    <div class="viewer__tags">
      {tags.length > 0 ? (
        <KindRows
          items={tags}
          typeOf={(x) => x.type}
          nameOf={(x) => x.name}
          keyOf={(x) => x.tag}
          render={(x) => <FileTag tag={x} />}
        />
      ) : null}
      <TagField
        on={new Set(tags.map((x) => x.tag))}
        onAdd={(tag) => void v.tag(tag)}
        onEmptyBackspace={v.untagLast}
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
      <FileTags />
      <ViewerSuggestions id={id} />
    </Disclosure>
  );
}
