// Several descriptions picked (boards 96, 113 and 239), in Lines as in
// Cards: the bar under the list with Open as a tab, Describe again and Copy
// the descriptions; and the question before describing again over your
// words, from the bar or from Reading.

import type { JSX } from "preact";
import * as describing from "../describing";
import * as dv from "../descriptionsview";
import { t } from "../i18n";
import { Button, Dialog, SelectionBar } from "../ui";

/** Opens the picked pictures in a browser tab, as a search's results. */
const openPicked = (files: readonly number[]): Promise<void> =>
  dv.openPicked(files, {
    title: t("descriptions.picked.title", { count: files.length }),
    body: t("descriptions.picked.body"),
  });

/** The bar under the list while several rows are picked: Open as a tab, Describe again, Copy the descriptions. */
export function PickedBar(): JSX.Element | null {
  const count = dv.picked.value.size;
  if (count < 2) return null;
  const files = [...dv.picked.value];
  return (
    <SelectionBar
      moreLabel={t("selection.more")}
      summary={t("descriptions.picked", { count, total: dv.total.value ?? count })}
      aria-label={t("descriptions.picked.label")}
    >
      <Button size="sm" onClick={() => void openPicked(files)}>
        {t("descriptions.picked.open")}
      </Button>
      {describing.inUse() ? (
        <Button size="sm" onClick={() => dv.describeAgain(files)}>
          {t("description.menu.again")}
        </Button>
      ) : null}
      <Button size="sm" onClick={() => void dv.copyPicked()}>
        {t("descriptions.picked.copy")}
      </Button>
      <Button size="sm" variant="primary" onClick={() => void dv.unpick()}>
        {t("selection.clear")}
      </Button>
    </SelectionBar>
  );
}

/** "Describe again over your words?" (board 96): the model's new one goes under Earlier; yours stays. */
export function AgainOverYours(): JSX.Element | null {
  const files = dv.againOverYours.value;
  if (!files) return null;
  return (
    <Dialog
      title={t("descriptions.again.title")}
      confirm={t("description.menu.again")}
      cancel={t("descriptions.again.cancel")}
      onConfirm={dv.againAnyway}
      onCancel={dv.keepYours}
    >
      {files.length === 1 ? t("descriptions.again.one") : t("descriptions.again.many", { count: files.length })}
    </Dialog>
  );
}
