// What the folder panel shows in place of entries (design board 8): the
// folder is being read, it is empty, it is gone, or it cannot be read; and
// under the entries, how far the walk behind the expanded view is. And
// the banner over the entries of a folder in a state of its own: a library
// folder that cannot be reached (board 8), or a folder outside the library
// (board 2).

import { driveOf as driveOfPath } from "../folderpath";
import type { JSX } from "preact";
import { NSFW_HIDDEN, type ApiError, type DirNode } from "../api";
import * as firstStart from "../firststart";
import * as fi from "../folderimport";
import { errorText, t, textFor } from "../i18n";
import * as library from "../library";
import * as notInLibrary from "../notinlibrary";
import { shown } from "../nsfwshown";
import * as s from "../state";
import * as problem from "../problem";
import * as filtering from "../filtering";
import * as walking from "../walking";
import { Banner, Button, EmptyState, GridTile, Status, type EmptyStateProps } from "../ui";
import { FirstStartCard } from "./FirstStart";
import { NsfwHidden } from "./NsfwHidden";

export interface FolderProblemProps {
  error: ApiError;
}

const PLACEHOLDERS: readonly number[] = [0, 1, 2, 3, 4, 5, 6, 7, 8, 9];

/** A folder that takes a while to read: tiles still to come, and a line that says so. */
export function Loading(): JSX.Element {
  return (
    <div class="state state--loading" aria-busy>
      <Placeholders />
      <ReadSoFar />
    </div>
  );
}

/** The expanded view while its walk has found nothing yet: tiles still to come; the walk's line follows. */
export function WalkingEmpty(): JSX.Element {
  return (
    <div class="state state--loading" aria-busy>
      <Placeholders />
    </div>
  );
}

/** Tiles still to come. */
function Placeholders(): JSX.Element {
  return (
    <div class="state__tiles">
      {PLACEHOLDERS.map((n) => (
        <GridTile key={n} state="loading" ratio="1" />
      ))}
    </div>
  );
}

/** The walk of the open folder's expanded view while it runs; null otherwise. */
export const walkHere = (): walking.Walk | null => {
  const now = walking.walk.value;
  return now && now.dir === s.location.value?.dir.id ? now : null;
};

/** What a walk has found so far. */
function walkText({ files, folders }: walking.Walk): string {
  if (folders === 0) return t("folder.walk.start");
  if (folders === 1) return t("folder.walk.oneFolder", { count: files });
  return t("folder.walk", { count: files, folders });
}

/** How far the walk behind the expanded view is, with the way to stop it (board 8); nothing when none runs. */
export function WalkProgress(): JSX.Element | null {
  const now = walkHere();
  if (!now) return null;
  return (
    <div class="state__count walk-status" aria-live="polite">
      <Status>{walkText(now)}</Status>
      <Button size="sm" onClick={walking.stop}>
        {t("folder.walk.stop")}
      </Button>
    </div>
  );
}

/** Under the files a long first listing found so far: how many, with the way to stop it (board 8); nothing otherwise. */
export function ListingProgress(): JSX.Element | null {
  if (!s.filling.value) return null;
  return (
    <div class="walk-status" aria-live="polite">
      <ReadSoFar />
    </div>
  );
}

/** How far the read is: a count once a long listing says one, with the way to stop it. */
function ReadSoFar(): JSX.Element {
  const count = s.listed.value;
  if (count === null) return <Status>{t("folder.loading")}</Status>;
  return (
    <div class="state__count">
      <Status>{t("folder.listing", { count })}</Status>
      <Button size="sm" onClick={s.stopReading}>
        {t("folder.listing.stop")}
      </Button>
    </div>
  );
}

export interface AwayBannerProps {
  dir: DirNode;
}

/** The drive of a path, as "E:"; undefined for a path without a drive letter. */
const driveOf = (path: string): string | undefined => driveOfPath(path).toUpperCase() || undefined;

/** Over a library folder that cannot be reached: what is kept, and the way to look again. */
export function AwayBanner({ dir }: AwayBannerProps): JSX.Element {
  const drive = dir.unreachable === "drive" ? driveOf(dir.path) : undefined;
  const look = (): void => void library.lookAgain();
  if (drive) {
    return (
      <Banner
        tone="warn"
        title={t("folder.away.drive.title", { drive })}
        action={t("folder.away.lookAgain")}
        onAction={look}
      >
        {t("folder.away.drive.text")}
      </Banner>
    );
  }
  return (
    <Banner tone="warn" title={t("folder.away.folder.title")} action={t("folder.away.lookAgain")} onAction={look}>
      {t("folder.away.folder.text")}
    </Banner>
  );
}

/**
 * The banner the open folder's state asks for: cannot be reached, the first start's card (board 177), or not in
 * the library, which Hide for this folder puts away for that folder (board 168); nothing otherwise.
 */
export function FolderBanner(): JSX.Element | null {
  const loc = s.location.value;
  if (!loc || problem.failure.value || s.loading.value) return null;
  if (loc.dir.unreachable) return <AwayBanner dir={loc.dir} />;
  if (firstStart.shown()) return <FirstStartCard />;
  if (!loc.mayAdd || notInLibrary.isHidden(loc.dir.path)) return null;
  const path = loc.dir.path;
  return (
    <Banner
      action={t("folder.notInLibrary.add")}
      primary
      onAction={() => void library.addOpenFolder()}
      onClose={() => void notInLibrary.hide(path)}
      closeLabel={t("folder.notInLibrary.hide")}
    >
      {t("folder.notInLibrary.text")}
    </Banner>
  );
}

/** A folder with nothing in it, and that what is added to it shows by itself (it is watched while open); in the library, the import with tags as its button (board 90). */
export function EmptyFolder(): JSX.Element {
  const here = s.location.value?.dir;
  const importing: Pick<EmptyStateProps, "action" | "onAction"> = fi.takesImport(here)
    ? { action: t("folderImport.menu"), onAction: () => void fi.begin(here.path, t("folderImport.pickFrom")) }
    : {};
  return (
    <div class="state">
      <EmptyState plain title={t(shown() ? "folder.empty.title" : "nsfw.empty.title")} {...importing}>
        <NsfwHidden />
        {t(importing.action ? "folder.empty.libraryText" : "folder.empty.text")}
      </EmptyState>
    </div>
  );
}

/** A folder whose filter leaves nothing: one line, and the way back to everything. */
export function NoMatch(): JSX.Element {
  return (
    <div class="state">
      <EmptyState
        plain
        title={t("folder.nomatch.title")}
        action={t("folder.nomatch.clear")}
        onAction={filtering.clearFilter}
      >
        <NsfwHidden />
      </EmptyState>
    </div>
  );
}

export interface FolderHiddenProps {
  /** The marked folder, where its path was typed; a folder asked for otherwise is not named. */
  path: string | undefined;
}

/** A marked folder, or one inside it, opened by its path while NSFW files are hidden (board 233): why nothing shows, and the way to show it. */
function FolderHidden({ path }: FolderHiddenProps): JSX.Element {
  return (
    <div class="state">
      <EmptyState plain title={t("nsfw.folder.title")}>
        <NsfwHidden />
        {path === undefined || path === "" ? null : t("nsfw.folder.text", { path })}
      </EmptyState>
    </div>
  );
}

/**
 * A folder that is gone or cannot be read: one line and its path, never a
 * dialog. One that Windows refuses is marked with a lock.
 */
export function FolderProblem({ error }: FolderProblemProps): JSX.Element {
  if (error.reason === NSFW_HIDDEN) return <FolderHidden path={error.values?.["path"]?.toString()} />;
  const title = textFor(`folder.problem.${error.reason ?? ""}`) ?? errorText(error);
  const lock: Pick<EmptyStateProps, "icon"> = error.reason === "folder_unreadable" ? { icon: "lock" } : {};
  return (
    <div class="state">
      <EmptyState plain title={title} action={t("folder.problem.retry")} onAction={s.retry} {...lock}>
        {error.values?.["path"]}
      </EmptyState>
    </div>
  );
}
