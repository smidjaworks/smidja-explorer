// The bar at the bottom of the folder panel while something is selected:
// with files among it, Tags, Add to favourites and Add to a collection
// (board 41), Make a sequence of two or more (board 117), and Describe now
// while a description model is in use (board 83).

import type { JSX } from "preact";
import * as act from "../actions";
import * as describing from "../describing";
import { t } from "../i18n";
import { size } from "../selection";
import * as s from "../state";
import { Button, SelectionBar } from "../ui";
import { PickerButton } from "./CollectionPicker";

/** Find similar or Find images like these (board 25), Tags, Add to favourites (or take out, when every one is in), Add to a collection, and Describe now (board 83). */
function FileButtons(): JSX.Element {
  const several = act.selectedFiles().length > 1;
  return (
    <>
      <Button size="sm" onClick={act.findSimilar}>
        {several ? t("action.findLikeThese") : t("action.findSimilar")}
      </Button>
      <Button size="sm" onClick={act.editTags}>
        {t("tags.title")}
      </Button>
      <Button size="sm" icon={act.allFavourite() ? "heart-filled" : "heart"} onClick={act.toggleFavourite}>
        {act.allFavourite() ? t("action.unfavourite") : t("action.favourite")}
      </Button>
      <PickerButton label={t("action.addToCollection")} files={act.selectedFiles} />
      {act.canMakeSequence() ? (
        <Button size="sm" onClick={act.makeSequence}>
          {t("action.makeSequence")}
        </Button>
      ) : null}
      {describing.inUse() ? (
        <Button size="sm" onClick={() => void describing.describeNow(act.selectedFiles())}>
          {t("action.describeNow")}
        </Button>
      ) : null}
    </>
  );
}

/** How many are selected and what can be done with them; nothing while nothing is selected. */
export function SelectionActions(): JSX.Element | null {
  const count = size(s.selection.value);
  if (count === 0) return null;
  return (
    <SelectionBar summary={t("selection.count", { count })} aria-label={t("selection.label")}>
      {count === 1 ? (
        <Button size="sm" onClick={act.reveal}>
          {t("action.reveal")}
        </Button>
      ) : null}
      {act.selectedFiles().length > 0 ? <FileButtons /> : null}
      <Button size="sm" onClick={() => void act.copyPath()}>
        {t("action.copyPath")}
      </Button>
      <Button size="sm" variant="primary" onClick={act.clearSelection}>
        {t("selection.clear")}
      </Button>
    </SelectionBar>
  );
}
