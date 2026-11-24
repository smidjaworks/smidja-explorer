// The bar at the bottom of the folder panel while something is selected.

import type { JSX } from "preact";
import * as act from "../actions";
import { t } from "../i18n";
import { size } from "../selection";
import * as s from "../state";
import { Button, SelectionBar } from "../ui";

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
      {act.selectedFiles().length > 0 ? (
        <Button size="sm" onClick={act.editTags}>
          {t("tags.title")}
        </Button>
      ) : null}
      <Button size="sm" onClick={() => void act.copyPath()}>
        {t("action.copyPath")}
      </Button>
      <Button size="sm" variant="primary" onClick={act.clearSelection}>
        {t("selection.clear")}
      </Button>
    </SelectionBar>
  );
}
