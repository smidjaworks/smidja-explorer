// "Use as the picture of a tag…" on an image (board 231, 1): which tag, in
// a Popover at the menu's point. The file's own tags come first, each with
// its picture and whose that is; typing finds any tag, one that is not on
// the file too, and the file does not get the tag. The choice opens the
// square. The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { FileRow, Tag } from "../api";
import { t } from "../i18n";
import { shownTagName } from "../shipped";
import * as tagging from "../tagging";
import { pictureOf, shownOf } from "../tagpicture";
import * as edit from "../tagpictureedit";
import { Field, Popover, ReorderList, type ReorderItem } from "../ui";

/** The width the popover takes. */
const WIDTH = 320;

/** The tags the file has, confirmed. */
const ownTags = (file: FileRow): Tag[] => (file.tags ?? []).flatMap((id) => tagging.tagById(id) ?? []);

/** A tag as a row: its picture, its name, and whose the picture is when it has one. */
function rowOf(tag: Tag): ReorderItem<number> {
  const shown = shownOf(tag);
  return {
    key: tag.id,
    label: shownTagName(tag),
    face: pictureOf(tag),
    ...(shown === "icon" ? {} : { note: t(shown === "yours" ? "tagpic.ask.yours" : "tagpic.ask.face") }),
  };
}

export interface AskProps {
  file: FileRow;
  at: { x: number; y: number };
}

/** The question: the field, the tags, and what a choice does. */
function Ask({ file, at }: AskProps): JSX.Element {
  const [text, setText] = useState("");
  const typed = text.trim() !== "";
  const tags = typed ? tagging.offered(text, tagging.vocabulary.value, new Set()) : ownTags(file);
  const list = t(typed ? "tagpic.ask.found" : "tagpic.ask.onFile");
  const first = (event: Event): void => {
    event.preventDefault();
    if (typed && tags[0]) void edit.answer(tags[0].id);
  };
  return (
    <Popover
      autoFocus
      title={t("tagpic.ask.title")}
      closeLabel={t("tagpic.ask.close")}
      width={WIDTH}
      at={at}
      onClose={edit.stopAsking}
    >
      <form class="tag-picture-ask" onSubmit={first}>
        <Field
          search
          aria-label={t("tagpic.ask.which")}
          placeholder={t("tagpic.ask.which")}
          spellcheck={false}
          value={text}
          onChange={setText}
        />
        <span class="tag-picture-ask__head">{list}</span>
        <ReorderList
          aria-label={list}
          items={tags.map(rowOf)}
          empty={t(typed ? "tagpic.ask.none" : "tagpic.ask.noTags")}
          onPress={(tag) => void edit.answer(tag)}
        />
        <span class="hint">{t("tagpic.ask.hint")}</span>
      </form>
    </Popover>
  );
}

/** Which tag, while it is asked, or nothing. */
export function TagPictureAsk(): JSX.Element | null {
  const open = edit.asking.value;
  return open ? <Ask key={open.file.id} file={open.file} at={open.at} /> : null;
}
