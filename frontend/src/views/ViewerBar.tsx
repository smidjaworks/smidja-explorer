// The bar of the viewer: back to the folder, which file this is, and how
// the picture is shown.

import type { JSX } from "preact";
import { formatNumber, t } from "../i18n";
import { allowDelete } from "../settings";
import * as s from "../state";
import { Button, SegmentedControl, Switch, type SegmentOption } from "../ui";
import * as v from "../viewer";
import type { OpenViewerProps } from "./Viewer";

function zoomOptions(): SegmentOption<v.Zoom>[] {
  return [
    { value: "fit", label: t("viewer.zoom.fit") },
    { value: "full", label: t("viewer.zoom.full") },
  ];
}

/** The bar over the stage. */
export function ViewerBar({ id, index }: OpenViewerProps): JSX.Element {
  s.rowsVersion.value; // the name comes with the row
  const folder = s.location.value?.dir.name ?? "";
  const position = { index: formatNumber(index + 1), total: formatNumber(s.ids.value.length) };
  return (
    <div class="panel viewer__bar">
      <Button icon="chevron-left" title={t("viewer.back", { name: folder })} onClick={v.close}>
        {folder}
      </Button>
      <span class="viewer__name">{s.row(id)?.name}</span>
      <span class="viewer__position">{t("viewer.position", position)}</span>
      <div class="viewer__tools">
        <SegmentedControl
          aria-label={t("viewer.zoom.label")}
          options={zoomOptions()}
          value={v.zoom.value}
          onChange={(next) => (v.zoom.value = next)}
        />
        <Switch label={t("viewer.flip")} checked={v.flip.value} onChange={(on) => (v.flip.value = on)} />
        <Switch label={t("viewer.grey")} checked={v.grey.value} onChange={(on) => (v.grey.value = on)} />
        <Button onClick={() => void s.revealFile(id)}>{t("action.reveal")}</Button>
        {allowDelete() ? <Button onClick={v.askDelete}>{t("viewer.delete")}</Button> : null}
      </div>
    </div>
  );
}
