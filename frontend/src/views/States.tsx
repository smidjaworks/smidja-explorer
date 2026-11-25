// What the folder panel shows in place of entries (design board 8): the
// folder is being read, it is empty, it is gone, or it cannot be read. And
// the banner over the entries of a folder in a state of its own: a library
// folder that cannot be reached (board 8), or a folder outside the library
// (board 2).

import type { JSX } from "preact";
import type { ApiError, DirNode } from "../api";
import { errorText, t, textFor } from "../i18n";
import * as library from "../library";
import * as s from "../state";
import { Banner, Button, EmptyState, GridTile, Status, type EmptyStateProps } from "../ui";

export interface FolderProblemProps {
  error: ApiError;
}

const PLACEHOLDERS: readonly number[] = [0, 1, 2, 3, 4, 5, 6, 7, 8, 9];

/** A folder that takes a while to read: tiles still to come, and a line that says so. */
export function Loading(): JSX.Element {
  return (
    <div class="state state--loading" aria-busy>
      <div class="state__tiles">
        {PLACEHOLDERS.map((n) => (
          <GridTile key={n} state="loading" ratio="1" />
        ))}
      </div>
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
const driveOf = (path: string): string | undefined => /^[A-Za-z]:/.exec(path)?.[0].toUpperCase();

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

/** The banner the open folder's state asks for: cannot be reached, or not in the library; nothing otherwise. */
export function FolderBanner(): JSX.Element | null {
  const loc = s.location.value;
  if (!loc || s.failure.value || s.loading.value) return null;
  if (loc.dir.unreachable) return <AwayBanner dir={loc.dir} />;
  if (!loc.mayAdd) return null;
  return (
    <Banner action={t("folder.notInLibrary.add")} primary onAction={() => void library.addOpenFolder()}>
      {t("folder.notInLibrary.text")}
    </Banner>
  );
}

/** A folder with nothing in it, and that what is added to it shows by itself (it is watched while open). */
export function EmptyFolder(): JSX.Element {
  return (
    <div class="state">
      <EmptyState plain title={t("folder.empty.title")}>
        {t("folder.empty.text")}
      </EmptyState>
    </div>
  );
}

/** A folder whose filter leaves nothing: one line, and the way back to everything. */
export function NoMatch(): JSX.Element {
  return (
    <div class="state">
      <EmptyState plain title={t("folder.nomatch.title")} action={t("folder.nomatch.clear")} onAction={s.clearFilter} />
    </div>
  );
}

/**
 * A folder that is gone or cannot be read: one line and its path, never a
 * dialog. One that Windows refuses is marked with a lock.
 */
export function FolderProblem({ error }: FolderProblemProps): JSX.Element {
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
