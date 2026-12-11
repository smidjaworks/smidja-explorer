// The People tab (design boards 163, 212 and 214, ADR 0070): a tab of its
// own, laid out as Review. The bar with how many faces were found, the kinds with their
// counts, and while the face models work how far they are; at the left the
// list of the kind (FacesList.tsx), in the middle the person or group chosen
// with its answers (FacesSet.tsx), at the right the face under the cursor
// (FacesFace.tsx). Without a tag that asks, the empty state says how to
// start; without a face model, what it needs. The keys are Review's.
// Escape shuts the field, then unpicks the groups, then closes the tab.
// Only layout is written here.

import type { JSX } from "preact";
import type * as api from "../api";
import { enabled, handle, run } from "../commands";
import * as answers from "../faceanswers";
import { findWithShown } from "../facefind";
import * as fp from "../faceparts";
import * as fv from "../faceview";
import { formatNumber, t } from "../i18n";
import { commandFor } from "../keymap";
import { wantFind } from "../listfind";
import { lookInFaces } from "../looks";
import { closeFaces, facesShown, openModels } from "../tabs";
import { Heading, SegmentedControl, Status, type SegmentOption } from "../ui";
import { FacesFace } from "./FacesFace";
import { FacesList } from "./FacesList";
import { FacesSet } from "./FacesSet";
import { FacesStart } from "./FacesStart";
import { Problem } from "./Problem";
import { ToolFailed, ToolState, ToolTab } from "./ToolTab";
import { toolKeys } from "./takesKeys";

/** Escape shuts the field, then lets the groups picked go, then closes the tab. */
function escape(): void {
  if (answers.naming.value !== null) answers.naming.value = null;
  else if (fv.picked.value.length > 0) fv.picked.value = [];
  else closeFaces();
}

/** Opens the photo of the face under the cursor; with none, the photos of the group shown. */
function openCursor(): void {
  const at = fp.cursor.value;
  if (at >= 0) lookInFaces(at);
  else if (answers.groupChosen()) answers.openPhotos();
}

/** Find pictures with the face under the cursor. */
function findCursor(): void {
  const face = fp.faceAt(fp.cursor.value);
  if (face) void findWithShown(face);
}

/** It is a face, on the face under the cursor of the row Marked not a face. */
function isFaceCursor(): void {
  const face = fp.faceAt(fp.cursor.value);
  if (face) void answers.isFace(face);
}

/** Whether the part under the cursor has ticks. */
const ticksHere = (): boolean => {
  const part = fp.cursorPart();
  return !!part && fp.tickable(part);
};

/** What each key does (board 163, section 5). */
handle("faces", {
  previous: () => fv.stepSet(-1),
  next: () => fv.stepSet(1),
  left: () => fp.move("ArrowLeft"),
  right: () => fp.move("ArrowRight"),
  up: () => fp.move("ArrowUp"),
  down: () => fp.move("ArrowDown"),
  first: () => fp.move("Home"),
  last: () => fp.move("End"),
  tick: { run: fp.tickCursor, enabled: ticksHere },
  tickAll: { run: () => fp.tickAll(fp.cursorPart()?.key ?? "faces", true), enabled: ticksHere },
  name: { run: answers.startNaming, enabled: () => answers.nameable(fp.cursorPart()) },
  yes: () => void answers.yesKey(),
  no: () => void answers.noKey(),
  open: { run: openCursor, enabled: () => fp.cursor.value >= 0 || answers.groupChosen() },
  find: wantFind,
  openPhotos: { run: answers.openPhotos, enabled: answers.groupChosen },
  hide: { run: () => void answers.hideGroup(), enabled: () => fp.chosen.value?.kind === "group" },
  show: { run: () => void answers.showGroup(), enabled: () => fp.chosen.value?.kind === "hidden" },
  someoneElse: {
    run: () => (answers.naming.value = "confirmed"),
    enabled: () => fp.tickedIn(fp.parts.value?.find((p) => p.key === "confirmed")).length > 0,
  },
  takeBack: { run: () => void answers.takeBack(), enabled: () => answers.canTakeBack() },
  findWith: { run: findCursor, enabled: () => fp.cursor.value >= 0 },
  notFace: { run: () => void answers.notFaceKey(), enabled: () => answers.notFaceTargets().length > 0 },
  isFace: { run: isFaceCursor, enabled: () => fp.chosen.value?.kind === "notface" && fp.cursor.value >= 0 },
});

/** The arrows, Home and End move the cursor through the parts; with Shift they tick as they go. */
const MOVES: Readonly<Record<string, "ArrowLeft" | "ArrowRight" | "ArrowUp" | "ArrowDown" | "Home" | "End">> = {
  left: "ArrowLeft",
  right: "ArrowRight",
  up: "ArrowUp",
  down: "ArrowDown",
  first: "Home",
  last: "End",
};

/** A key of the tab, used only when its command has something to act on; a key a field, a button or the list took is theirs. */
function onFaceKey(event: KeyboardEvent): void {
  if (event.defaultPrevented) return;
  const command = commandFor("faces", event);
  if (command === undefined) return;
  if ((command === "tick" || command === "open") && event.target instanceof HTMLButtonElement) return;
  const move = MOVES[command];
  if (move) {
    event.preventDefault();
    fp.move(move, event.shiftKey);
    return;
  }
  if (!enabled("faces", command)) return;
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

/** The kinds of the bar, each with its count. */
function kinds(o: api.FacesOverview | null): SegmentOption<fv.FaceKind>[] {
  return [
    { value: "people", label: t("faceview.kind.people", { count: o?.people.length ?? 0 }) },
    { value: "toname", label: t("faceview.kind.toname", { count: o?.groups.length ?? 0 }) },
    { value: "others", label: t("faceview.kind.others", { count: o ? fv.othersCount(o) : 0 }) },
  ];
}

/** The title, how many faces in how many photos, how far the face models are, and the kinds. */
function Bar(): JSX.Element {
  const o = fv.overview.value;
  return (
    <div class="panel tool__bar">
      <Heading title={t("faceview.title")}>
        {o && o.faces > 0
          ? t("faceview.summary", {
              faces: t("faceview.summary.faces", { count: o.faces }),
              photos: t("faceview.summary.photos", { count: o.photos }),
            })
          : null}
      </Heading>
      <Looking />
      {o && o.faces > 0 ? (
        <span class="dupes__push">
          <SegmentedControl
            options={kinds(o)}
            value={fv.kind.value}
            aria-label={t("faceview.kinds")}
            onChange={(k) => void fv.setKind(k)}
          />
        </span>
      ) : null}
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

/** While the list is read, the states with nothing to show, or the three panes. */
function Body(): JSX.Element | null {
  const o = fv.overview.value;
  if (o === null) return fv.loadFailed.value ? null : <ToolState title={t("faceview.reading")} />;
  const empty = emptyOf(o);
  if (empty) return empty;
  return (
    <div class="tool__body">
      <FacesList overview={o} />
      <FacesSet />
      <FacesFace />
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
  return <FacesStart />;
}
