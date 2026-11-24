// What the folder panel shows in place of entries (design board 8): the
// folder is being read, it is empty, it is gone, or it cannot be read.

import type { JSX } from "preact";
import type { ApiError } from "../api";
import { errorText, t, textFor } from "../i18n";
import * as s from "../state";
import { EmptyState, GridTile, Status, type EmptyStateProps } from "../ui";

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
      <Status>{t("folder.loading")}</Status>
    </div>
  );
}

/** A folder with nothing in it. */
export function EmptyFolder(): JSX.Element {
  return (
    <div class="state">
      <EmptyState plain title={t("folder.empty.title")} />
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
