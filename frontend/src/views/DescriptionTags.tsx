// The tags beside the descriptions (board 111): "Tags like this sentence"
// over the list while a sentence is searched by meaning, a press opening
// the tag manager on one (D12); and "Tags it suggests" at the side, as on
// the viewer's Tags: a click on the name confirms it, the cross rejects it,
// Not sure (one signal of the two) in the lighter style (D7, D8). The only
// markup written here is layout.

import type { JSX } from "preact";
import * as api from "../api";
import * as dt from "../descriptiontags";
import { formatNumber, formatPercent, t } from "../i18n";
import * as problem from "../problem";
import { openTags } from "../tabs";
import { tipOf } from "../tagcontext";
import * as tagging from "../tagging";
import { Chip, Heading } from "../ui";
import { kindName } from "./kindText";

/** "Tags like this sentence": the five tags nearest the sentence, each opening the tag manager on it; nothing without any. */
export function LikeTags(): JSX.Element | null {
  const like = dt.like.value;
  if (like.length === 0) return null;
  return (
    <div class="descriptions__like" aria-label={t("descriptions.likeTags")}>
      <span class="descriptions__like-label">{t("descriptions.likeTags")}</span>
      {like.map((l) => (
        <Chip
          key={l.tag}
          kind={kindName(l.type)}
          {...tipOf(l.tag)}
          count={formatNumber(tagging.tagById(l.tag)?.count ?? 0)}
          onClick={() => openTags(l.tag)}
          pressLabel={t("descriptions.likeTags.open", { name: l.name })}
        >
          {l.name}
        </Chip>
      ))}
    </div>
  );
}

/** Confirms or rejects the tag on the file, then reads the tags again. */
async function answer(file: number, tag: number, yes: boolean): Promise<void> {
  if (await problem.attempt(() => (yes ? api.confirmTag([file], tag) : api.rejectTag([file], tag)))) {
    dt.drop(tag);
    await dt.readSuggested(file);
  }
}

export interface SuggestedChipProps {
  file: number;
  like: api.TagLike;
}

/** One tag the description suggests: both signals a suggestion, one alone Not sure, in the lighter style. */
function SuggestedChip({ file, like }: SuggestedChipProps): JSX.Element {
  return (
    <Chip
      variant="suggested"
      {...tipOf(like.tag)}
      muted={like.by !== "both"}
      confidence={formatPercent(dt.shareOf(like))}
      onClick={() => void answer(file, like.tag, true)}
      pressLabel={t("viewer.suggest.confirm", { name: like.name })}
      onRemove={() => void answer(file, like.tag, false)}
      removeLabel={t("viewer.suggest.reject", { name: like.name })}
    >
      {like.name}
    </Chip>
  );
}

export interface SuggestedTagsProps {
  file: number;
}

/** "Tags it suggests" of the chosen description; nothing while none. */
export function SuggestedTags({ file }: SuggestedTagsProps): JSX.Element | null {
  const now = dt.suggested.value;
  if (now?.file !== file || now.tags.tags.length === 0) return null;
  return (
    <>
      <Heading level={3} title={t("descriptions.suggests")} />
      <div class="tag-list">
        {now.tags.tags.map((l) => (
          <SuggestedChip key={l.tag} file={file} like={l} />
        ))}
      </div>
    </>
  );
}
