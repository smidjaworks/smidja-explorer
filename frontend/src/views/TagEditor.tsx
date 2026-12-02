// Tags by hand (design boards 24, 26 and 39): the "Tags" part of the
// viewer's panel, for one file, grouped by kind; and the tag editor, for a
// selection, where kinds are mixed and each chip says its kind in words. The only markup
// written here is layout.

import type { JSX } from "preact";
import type { Tag, TagOnFile } from "../api";
import { formatNumber, t } from "../i18n";
import * as tagging from "../tagging";
import { Chip, Dialog, Heading } from "../ui";
import * as v from "../viewer";
import { KindRows } from "./KindRows";
import { kindWord } from "./kindText";
import { TagField } from "./TagField";
import { SuggestionsLine } from "./ViewerSuggestions";
import { onTagContextMenu } from "./TagMenu";

export interface FileTagProps {
  tag: TagOnFile;
}

/** A tag on the file shown, with the cross that takes it off. */
function FileTag({ tag }: FileTagProps): JSX.Element {
  return (
    <Chip
      onRemove={() => void v.untag(tag.tagId)}
      removeLabel={t("tags.takeOff", { name: tag.name })}
      onContextMenu={onTagContextMenu(tag.tagId)}
    >
      {tag.name}
    </Chip>
  );
}

/** The tags of the file in the viewer's panel, and the field that adds one. */
export function ViewerTags(): JSX.Element {
  const tags = v.fileTags.value?.tags ?? [];
  return (
    <section class="viewer__tags" aria-label={t("tags.title")}>
      <Heading level={3} flush title={t("tags.title")} />
      {tags.length > 0 ? (
        <KindRows
          items={tags}
          typeOf={(x) => x.type}
          nameOf={(x) => x.name}
          keyOf={(x) => x.tagId}
          render={(x) => <FileTag tag={x} />}
        />
      ) : null}
      <TagField
        on={new Set(tags.map((x) => x.tagId))}
        onAdd={(tag) => void v.tag(tag)}
        onEmptyBackspace={v.untagLast}
      />
      <SuggestionsLine />
    </section>
  );
}

export interface HeldTagProps {
  held: tagging.Held;
  /** The tag is on some of the files: a click on its name puts it on all. */
  some?: boolean;
}

/** A tag of the selection: the cross takes it off every file; on some, its name puts it on all. */
function HeldTag({ held, some = false }: HeldTagProps): JSX.Element {
  const { tag, count } = held;
  const remove = (): void => void tagging.takeOffAll(tag.id);
  const label = t("tags.takeOffAll", { name: tag.name });
  if (!some) {
    return (
      <Chip kind={kindWord(tag.type)} onRemove={remove} removeLabel={label}>
        {tag.name}
      </Chip>
    );
  }
  return (
    <Chip
      kind={kindWord(tag.type)}
      count={formatNumber(count)}
      onClick={() => void tagging.addToAll(tag)}
      pressLabel={t("tags.putOnAll", { name: tag.name })}
      onRemove={remove}
      removeLabel={label}
    >
      {tag.name}
    </Chip>
  );
}

export interface HeldTagsProps {
  label: string;
  held: readonly tagging.Held[];
  some?: boolean;
}

/** One part of the editor: its heading and its tags; nothing when it has none. */
function HeldTags({ label, held, some = false }: HeldTagsProps): JSX.Element | null {
  if (held.length === 0) return null;
  return (
    <div class="tag-editor__part">
      <Heading level={3} flush title={label} />
      <div class="tag-list">
        {held.map((h) => (
          <HeldTag key={h.tag.id} held={h} some={some} />
        ))}
      </div>
    </div>
  );
}

export interface OpenTagEditorProps {
  files: readonly number[];
}

/** The editor on the files of a selection. */
function OpenTagEditor({ files }: OpenTagEditorProps): JSX.Element {
  const total = files.length;
  const { all, some } = tagging.split(tagging.counts.value, tagging.vocabulary.value, total);
  const on = new Set(all.map((h) => h.tag.id));
  const add = (tag: Tag | string): void => void tagging.addToAll(tag);
  return (
    <Dialog
      title={t("tags.editor.title", { count: total })}
      confirm={t("tags.editor.done")}
      onConfirm={tagging.closeEditor}
      onClose={tagging.closeEditor}
    >
      <div class="tag-editor">
        <TagField on={on} onAdd={add} autoFocus placeholder={t("tags.editor.add", { count: total })} />
        <HeldTags label={t("tags.editor.onAll", { count: total })} held={all} />
        <HeldTags label={t("tags.editor.onSome")} held={some} some />
        {all.length === 0 && some.length === 0 ? <p class="tag-editor__none">{t("tags.editor.none")}</p> : null}
        <p class="hint">{t("tags.editor.hint")}</p>
      </div>
    </Dialog>
  );
}

/** The tag editor while a selection is being tagged, or nothing. */
export function TagEditor(): JSX.Element | null {
  const files = tagging.editing.value;
  return files ? <OpenTagEditor files={files} /> : null;
}
