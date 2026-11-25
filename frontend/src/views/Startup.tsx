// The start-up window (design board "Start-up"): the data folder cannot be
// reached, and a chosen folder without a library is asked about before a
// new one is started; or the data folder is being moved. The only markup
// written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { MoveProgress, StartupProblem, UpdateProgress } from "../api";
import { errorText, formatSize, t } from "../i18n";
import * as up from "../startup";
import { Button, Dialog, Progress } from "../ui";

/** The start-up window: one dialog on the app's background. */
export function Startup(): JSX.Element {
  useEffect(() => void up.load(), []);
  const problem = up.problem.value;
  const asking = up.asking.value;
  return <div class="startup">{asking !== null ? <NewLibrary path={asking} /> : <Problem problem={problem} />}</div>;
}

export interface ProblemProps {
  problem: StartupProblem | null;
}

/** The dialog for what stopped the start, once it is known. */
function Problem({ problem }: ProblemProps): JSX.Element | null {
  if (!problem) return null;
  if (problem.kind === "moving") return <Moving to={problem.to} />;
  if (problem.kind === "newer") return <Newer path={problem.path} version={problem.version} />;
  if (problem.kind === "updating") return <Updating />;
  return <Unreachable path={problem.path} />;
}

export interface MovingProps {
  to: string;
}

/** How far a move or an update is, from 0 to 100; 0 until it is known. */
function percentOf(now: { done: number; total: number } | null): number {
  return now && now.total > 0 ? (now.done / now.total) * 100 : 0;
}

/** The data folder is being copied to its new place; the app starts again when it is done. */
function Moving({ to }: MovingProps): JSX.Element {
  useEffect(() => up.follow(), []);
  const now = up.moving.value;
  return (
    <Dialog title={t("startup.moving.title")} onClose={() => undefined}>
      <span class="startup__body">
        <span>{t("startup.moving.body", { path: to })}</span>
        <Progress value={percentOf(now)} label={movingLabel(now)} />
      </span>
    </Dialog>
  );
}

/** What the bar says: the file copied and how far, or the copy being checked. */
function movingLabel(now: MoveProgress | null): string {
  if (!now?.file) return "";
  if (now.checking) return t("startup.moving.checking", { file: now.file });
  return t("startup.moving.copying", { file: now.file, done: formatSize(now.done), total: formatSize(now.total) });
}

export interface NewerProps {
  path: string;
  version: string;
}

/** A database was written by a newer version of the app: it is not opened, and the app can only quit. */
function Newer({ path, version }: NewerProps): JSX.Element {
  return (
    <Dialog
      title={t("startup.newer.title")}
      confirm={t("startup.quit")}
      cancel={t("startup.choose")}
      onConfirm={() => void up.quit()}
      onCancel={() => void up.choose(t("startup.pick"))}
      onClose={() => undefined}
    >
      <span class="startup__body">
        <span>{t("startup.newer.body", { version })}</span>
        <span class="startup__path">{path}</span>
        {up.failed.value ? <span class="startup__note">{errorText(up.failed.value)}</span> : null}
      </span>
    </Dialog>
  );
}

/** The databases are brought up to date after an update of the app; the app starts again when they are. */
function Updating(): JSX.Element {
  useEffect(() => up.followUpdate(), []);
  const now = up.updating.value;
  if (now?.failed) return <UpdateFailed now={now} />;
  return (
    <Dialog title={t("startup.updating.title")} onClose={() => undefined}>
      <span class="startup__body">
        <span>{t("startup.updating.body")}</span>
        <Progress
          value={percentOf(now)}
          label={
            now && now.total > 0
              ? t("startup.updating.step", { step: Math.min(now.done + 1, now.total), total: now.total })
              : ""
          }
        />
      </span>
    </Dialog>
  );
}

export interface UpdateFailedProps {
  now: UpdateProgress;
}

/** The update failed: the copy is back in place, and the reason and the log are named. */
function UpdateFailed({ now }: UpdateFailedProps): JSX.Element {
  return (
    <Dialog
      title={t("startup.updateFailed.title")}
      confirm={t("startup.quit")}
      onConfirm={() => void up.quit()}
      onClose={() => undefined}
    >
      <span class="startup__body">
        <span>{t("startup.updateFailed.body", { file: now.file })}</span>
        <span class="startup__path">{now.detail}</span>
        <span>{t("startup.updateFailed.log")}</span>
        <span class="startup__path">{now.logFolder}</span>
      </span>
    </Dialog>
  );
}

export interface FolderProps {
  path: string;
}

/** The data folder is away: try again, choose another, or quit. */
function Unreachable({ path }: FolderProps): JSX.Element {
  const failed = up.failed.value;
  return (
    <Dialog
      title={t("startup.unreachable.title")}
      confirm={t("startup.tryAgain")}
      cancel={t("startup.choose")}
      onConfirm={() => void up.tryAgain()}
      onCancel={() => void up.choose(t("startup.pick"))}
      onClose={() => undefined}
    >
      <span class="startup__body">
        <span>{t("startup.unreachable.body")}</span>
        <span class="startup__path">{path}</span>
        {up.stillAway.value ? <span class="startup__note">{t("startup.stillAway")}</span> : null}
        {failed ? <span class="startup__note">{errorText(failed)}</span> : null}
        <span>
          <Button variant="plain" size="sm" onClick={() => void up.quit()}>
            {t("startup.quit")}
          </Button>
        </span>
      </span>
    </Dialog>
  );
}

/** A chosen folder holds no library: start a new, empty one there only when the owner says so. */
function NewLibrary({ path }: FolderProps): JSX.Element {
  return (
    <Dialog
      title={t("startup.newLibrary.title")}
      confirm={t("startup.newLibrary.start")}
      cancel={t("startup.back")}
      onConfirm={() => void up.startNew()}
      onCancel={up.back}
    >
      <span class="startup__body">
        <span>{t("startup.newLibrary.body")}</span>
        <span class="startup__path">{path}</span>
      </span>
    </Dialog>
  );
}
