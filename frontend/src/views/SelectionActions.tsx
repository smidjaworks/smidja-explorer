// The bar at the foot of a grid of files while something is picked (boards
// 41, 83, 112): how many of how many, Show in Explorer for one, with files
// among it Find similar, Tags, Add to favourites, Add to a collection and
// Make a sequence of two or more in the browse grid (board 117), and
// Describe now while a description model is in use, then Copy path, the
// screen's own buttons, and Clear. One view for the browse grid, Find
// similar, Palette like and a look-alike group, handed the files picked.

import type { ComponentChildren, JSX } from "preact";
import * as act from "../actions";
import * as describing from "../describing";
import * as meta from "../metafiles";
import { t } from "../i18n";
import * as picked from "../pickedfiles";
import { size } from "../selection";
import * as s from "../state";
import { Button, SelectionBar } from "../ui";
import { PickerButton } from "./CollectionPicker";

export interface FileButtonsProps {
  /** The files picked, by ID. */
  files: readonly number[];
  onFindSimilar: () => void;
  /** Make a sequence of the files picked, in the grid's order; only the browse grid gives it (board 117). */
  onMakeSequence?: (() => void) | undefined;
}

/** Find similar or Find images like these (board 25), Tags, Add to favourites (or take out, when every one is in), Add to a collection, Describe now (board 83) and Write metadata files… (board 118). */
function FileButtons({ files, onFindSimilar, onMakeSequence }: FileButtonsProps): JSX.Element {
  const every = picked.allFavourite(files);
  return (
    <>
      <Button size="sm" onClick={onFindSimilar}>
        {files.length > 1 ? t("action.findLikeThese") : t("action.findSimilar")}
      </Button>
      <Button size="sm" icon="tag" onClick={() => picked.editTags(files)}>
        {t("tags.title")}
      </Button>
      <Button size="sm" icon={every ? "heart-filled" : "heart"} onClick={() => picked.toggleFavourite(files)}>
        {every ? t("action.unfavourite") : t("action.favourite")}
      </Button>
      <PickerButton label={t("action.addToCollection")} files={() => files} />
      {onMakeSequence && files.length >= 2 ? (
        <Button size="sm" onClick={onMakeSequence}>
          {t("action.makeSequence")}
        </Button>
      ) : null}
      {describing.inUse() ? (
        <Button size="sm" onClick={() => picked.describeNow(files)}>
          {t("action.describeNow")}
        </Button>
      ) : null}
      <Button size="sm" onClick={() => meta.openFiles(files)}>
        {t("metafiles.menu")}
      </Button>
    </>
  );
}

export interface FilesBarProps {
  /** How many of how many are picked. */
  summary: string;
  "aria-label": string;
  /** The files picked, by ID; the file buttons show while there is one. */
  files: readonly number[];
  onFindSimilar: () => void;
  /** Make a sequence, from two files picked; only the browse grid gives it. */
  onMakeSequence?: (() => void) | undefined;
  /** Show in Explorer, while one item is picked; none leaves it out. */
  onReveal?: (() => void) | undefined;
  onCopyPath: () => void;
  onClear: () => void;
  /** The screen's own buttons, before Clear: the look-alikes' Take out. */
  children?: ComponentChildren;
}

/** The bar of the files picked on any screen of files: the same buttons in the same order everywhere, Clear last. */
export function FilesBar({
  summary,
  "aria-label": ariaLabel,
  files,
  onFindSimilar,
  onMakeSequence,
  onReveal,
  onCopyPath,
  onClear,
  children,
}: FilesBarProps): JSX.Element {
  return (
    <SelectionBar summary={summary} aria-label={ariaLabel}>
      {onReveal ? (
        <Button size="sm" onClick={onReveal}>
          {t("action.reveal")}
        </Button>
      ) : null}
      {files.length > 0 ? (
        <FileButtons files={files} onFindSimilar={onFindSimilar} onMakeSequence={onMakeSequence} />
      ) : null}
      <Button size="sm" onClick={onCopyPath}>
        {t("action.copyPath")}
      </Button>
      {children}
      <Button size="sm" variant="primary" onClick={onClear}>
        {t("selection.clear")}
      </Button>
    </SelectionBar>
  );
}

/** The browse grid's bar: how many of the folder's entries are selected and what can be done with them; nothing while nothing is selected. */
export function SelectionActions(): JSX.Element | null {
  const count = size(s.selection.value);
  if (count === 0) return null;
  return (
    <FilesBar
      summary={t("selection.count", { count, total: act.count() })}
      aria-label={t("selection.label")}
      files={act.selectedFiles()}
      onFindSimilar={act.findSimilar}
      onMakeSequence={act.makeSequence}
      onReveal={count === 1 ? act.reveal : undefined}
      onCopyPath={() => void act.copyPath()}
      onClear={act.clearSelection}
    />
  );
}
