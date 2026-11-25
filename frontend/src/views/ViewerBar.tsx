// The bar of the viewer (boards 5 and 35): back to the folder, which file
// this is, the zoom, the turn and flips, grey and full screen.

import type { JSX } from "preact";
import { formatNumber, t } from "../i18n";
import { allowDelete } from "../settings";
import * as s from "../state";
import { Button, SegmentedControl, Switch, type IconName, type SegmentOption } from "../ui";
import * as v from "../viewer";
import * as vz from "../viewzoom";
import type { ZoomMode } from "../zoom";
import type { OpenViewerProps } from "./Viewer";
import { ZoomField } from "./ZoomField";

function zoomOptions(): SegmentOption<ZoomMode>[] {
  return [
    { value: "fit", label: t("viewer.zoom.fit") },
    { value: "fill", label: t("viewer.zoom.fill") },
    { value: "full", label: t("viewer.zoom.full") },
  ];
}

/** Fit, Fill or 100%; a custom zoom chooses none of them. */
function choose(mode: ZoomMode): void {
  if (mode !== "custom") vz.setMode(mode);
}

/** The size of the picture: Fit, Fill, 100%, and − and + round the field that says and takes the zoom. */
function ZoomTools(): JSX.Element {
  return (
    <div class="viewer__group">
      <SegmentedControl
        aria-label={t("viewer.zoom.label")}
        options={zoomOptions()}
        value={vz.mode.value}
        onChange={choose}
      />
      <Tool icon="zoom-out" label={t("viewer.zoom.out")} command="zoomOut" />
      <ZoomField />
      <Tool icon="zoom-in" label={t("viewer.zoom.in")} command="zoomIn" />
    </div>
  );
}

export interface ToolProps {
  icon: IconName;
  /** What it does, with its key; also the tooltip. */
  label: string;
  command: v.ViewerCommand;
}

/** An icon button that runs a command of the viewer. */
export function Tool({ icon, label, command }: ToolProps): JSX.Element {
  return (
    <Button variant="plain" icon={icon} iconOnly aria-label={label} title={label} onClick={() => v.run(command)} />
  );
}

/** The turns and the flips. */
function LookTools(): JSX.Element {
  return (
    <div class="viewer__group">
      <Tool icon="rotate-left" label={t("viewer.turnLeft")} command="turnLeft" />
      <Tool icon="rotate-right" label={t("viewer.turnRight")} command="turnRight" />
      <Tool icon="flip-horizontal" label={t("viewer.flipX")} command="flipX" />
      <Tool icon="flip-vertical" label={t("viewer.flipY")} command="flipY" />
    </div>
  );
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
        <ZoomTools />
        <span class="viewer__rule" />
        <LookTools />
        <Switch label={t("viewer.grey")} checked={v.grey.value} onChange={(on) => (v.grey.value = on)} />
        <span class="viewer__rule" />
        <Tool icon="full-screen" label={t("viewer.fullScreen")} command="fullScreen" />
        <Button onClick={() => void s.revealFile(id)}>{t("action.reveal")}</Button>
        {allowDelete() ? <Button onClick={v.askDelete}>{t("viewer.delete")}</Button> : null}
      </div>
    </div>
  );
}
