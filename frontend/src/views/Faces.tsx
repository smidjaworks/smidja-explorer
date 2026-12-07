// The Faces tab (design board 151, ADR 0070): a tab of its own, laid out as
// the duplicates. The bar with how many faces were found and, while the
// face models work, how far they are; at the left the people named, the
// groups of the faces no one is named for and the others (FacesList.tsx);
// at the right the set chosen (FacesSet.tsx). Without a tag that asks, the
// empty state says how to start; without a face model, what it needs.
// Escape clears the selection, then closes the tab. Only layout is written
// here.

import type { JSX } from "preact";
import type * as api from "../api";
import { enabled, handle, run } from "../commands";
import * as fv from "../faceview";
import { formatNumber, t } from "../i18n";
import { commandFor } from "../keymap";
import { lookInFaces } from "../looks";
import { closeFaces, facesShown, openModels } from "../tabs";
import { Heading, Status } from "../ui";
import { FacesList } from "./FacesList";
import { FacesSet } from "./FacesSet";
import { Problem } from "./Problem";
import { ToolFailed, ToolState, ToolTab } from "./ToolTab";
import { toolKeys } from "./takesKeys";

/** Escape clears the selection, then closes the tab. */
function escape(): void {
  if (fv.naming.value !== null) fv.naming.value = null;
  else if (!fv.clearSelection()) closeFaces();
}

/** Opens the photo of the face under the cursor; with none, the photos of the group shown. */
function openCursor(): void {
  const at = fv.selection.value.cursor;
  if (at >= 0) lookInFaces(at);
  else if (fv.groupChosen()) fv.openPhotos();
}

/** T: This is… on the faces selected, else Name… on the group shown. */
function startNaming(): void {
  const set = fv.chosen.value;
  if (fv.selectedFaces().length > 0) fv.naming.value = "selected";
  else if (set?.kind === "group") fv.naming.value = "group";
  else if (fv.targets().length > 0) fv.naming.value = "selected";
}

/** What each key does (board 151). */
handle("faces", {
  previous: () => fv.stepSet(-1),
  next: () => fv.stepSet(1),
  previousFace: () => fv.moveCursor(-1),
  nextFace: () => fv.moveCursor(1),
  toggle: fv.toggleCursor,
  selectAll: fv.selectAll,
  name: startNaming,
  yes: { run: () => void fv.answer("yes"), enabled: () => fv.targets().some((f) => f.score > 0) },
  apart: {
    run: () => void fv.apart(),
    enabled: () => fv.chosen.value?.kind === "group" || fv.picked.value.length === 2,
  },
  open: { run: openCursor, enabled: () => fv.selection.value.cursor >= 0 || fv.groupChosen() },
  openPhotos: { run: fv.openPhotos, enabled: fv.groupChosen },
  hide: { run: () => void fv.hideGroup(), enabled: () => fv.chosen.value?.kind === "group" },
  show: { run: () => void fv.showGroup(), enabled: () => fv.chosen.value?.kind === "hidden" },
});

/** A key of the tab, used only when its command had something to act on; Space and Enter on a button are the button's. */
function onFaceKey(event: KeyboardEvent): void {
  const command = commandFor("faces", event);
  if (command === undefined || !enabled("faces", command)) return;
  if ((command === "toggle" || command === "open") && event.target instanceof HTMLButtonElement) return;
  event.preventDefault();
  run("faces", command);
}

const onKey = toolKeys({ close: escape, act: onFaceKey });

/** The Faces tab over the browser while it is shown, or nothing. */
export function Faces(): JSX.Element | null {
  return facesShown() ? <OpenFaces /> : null;
}

/** The open tab. It takes the keyboard while it is open and gives it back after. */
function OpenFaces(): JSX.Element {
  return (
    <ToolTab name="dupes faces" onKey={onKey}>
      <Bar />
      <Problem />
      <Failed />
      <Body />
    </ToolTab>
  );
}

/** How many faces were found and of what, in one sentence. */
function summary(o: api.FacesOverview): string {
  return t("faceview.summary", {
    faces: t("faceview.summary.faces", { count: o.faces }),
    photos: t("faceview.summary.photos", { count: o.photos }),
    people: t("faceview.summary.people", { count: o.people.length }),
    waiting: t("faceview.summary.waiting", { count: o.waiting }),
    groups: t("faceview.summary.groups", { count: o.groups.length }),
  });
}

/** The title, the counts, and how far the face models are. */
function Bar(): JSX.Element {
  const o = fv.overview.value;
  return (
    <div class="panel tool__bar">
      <Heading title={t("faceview.title")} />
      {o && o.faces > 0 ? <span class="hint">{summary(o)}</span> : null}
      <span class="dupes__push">
        <Looking />
      </span>
    </div>
  );
}

/** While the face models work: how far; with the last switch off: that nothing is looked for. */
function Looking(): JSX.Element | null {
  const o = fv.overview.value;
  if (!o || o.faces === 0) return null;
  if (o.state === "stopped") return <Status>{t("faceview.stopped")}</Status>;
  if (o.due + o.toRead === 0) return null;
  return (
    <Status>
      {t("faceview.looking", {
        done: formatNumber(o.looked),
        all: formatNumber(o.looked + o.due),
        toRead: t("faceview.toRead", { count: o.toRead }),
      })}
    </Status>
  );
}

/** A read that failed, with Try again. */
function Failed(): JSX.Element | null {
  const failed = fv.loadFailed.value;
  if (!failed) return null;
  return <ToolFailed title={t("faceview.failed")} error={failed} onRetry={() => void fv.load()} />;
}

/** While the list is read, the states with nothing to show, or the list and the set chosen. */
function Body(): JSX.Element | null {
  const o = fv.overview.value;
  if (o === null) return fv.loadFailed.value ? null : <ToolState title={t("faceview.reading")} />;
  const empty = emptyOf(o);
  if (empty) return empty;
  return (
    <div class="tool__body tool__body--wrap">
      <FacesList overview={o} />
      <FacesSet />
    </div>
  );
}

/** What the tab says with no face to show: how to start, what it needs, how far the looking is. */
function emptyOf(o: api.FacesOverview): JSX.Element | null {
  if (o.state === "no_model") {
    return (
      <ToolState state="needs" title={t("faceview.needs")} action={t("tabstate.openModels")} onAction={openModels}>
        {t("faceview.needsBody")}
      </ToolState>
    );
  }
  if (o.faces > 0) return null;
  if (o.state === "looking") {
    return (
      <ToolState title={t("faceview.lookingFor")}>
        {t("faceview.lookingFor.body", { done: formatNumber(o.looked), all: formatNumber(o.looked + o.due) })}
      </ToolState>
    );
  }
  return (
    <ToolState state="empty" icon="tag" title={t("faceview.off")}>
      {t("faceview.offBody")}
    </ToolState>
  );
}
