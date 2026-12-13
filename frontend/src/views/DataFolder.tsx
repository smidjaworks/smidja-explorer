// The data folder (design board 7), at the top of Settings › Storage: where
// it is and how much it holds, opening and moving it, the old folder a move
// kept. And the section "Backup and transfer" (board 176): the export and
// the import, the copies of the library and their restore, and Check the
// library. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { DataFolderInfo, MoveTarget } from "../api";
import * as data from "../datafolder";
import { formatSize, t } from "../i18n";
import { Banner, Button, Dialog, Heading } from "../ui";
import { ExchangeCards } from "./ExchangeSettings";
import { LibraryCheckCard } from "./LibraryCheck";
import { RefusedBanner } from "./RefusedBanner";
import { LibraryCopies } from "./LibraryCopies";
import { SectionGuide } from "./LearnMore";

/** Backup and transfer: the export and the import, the copies of the library, and Check the library. */
export function DataSection(): JSX.Element {
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.data")} />
      <SectionGuide section="data" />
      <ExchangeCards />
      <LibraryCopies />
      <LibraryCheckCard />
    </section>
  );
}

/** The data folder: its path and size, the ways to open and move it, and what a move left. */
export function DataFolderPart(): JSX.Element {
  useEffect(() => void data.load(), []);
  const info = data.info.value;
  const refused = data.refused.value;
  const target = data.target.value;
  return (
    <div class="settings__part">
      <div class="settings__row">
        <span class="settings__data">
          <span>{t("settings.data.folder")}</span>
          <span class="settings__count">
            {info ? t("settings.data.where", { path: info.path, size: formatSize(info.bytes) }) : null}
          </span>
        </span>
        <Button variant="quiet" size="sm" onClick={() => void data.choose(t("settings.data.movePick"))}>
          {t("settings.data.move")}
        </Button>
        <Button variant="quiet" size="sm" onClick={() => void data.open()}>
          {t("settings.data.open")}
        </Button>
      </div>
      <p class="hint">{t("settings.data.hint")}</p>
      <RefusedBanner title={t("settings.data.refused")} error={refused} onDismiss={data.dismiss} />
      {info ? <MoveNotes info={info} /> : null}
      {target ? <ConfirmMove target={target} /> : null}
    </div>
  );
}

export interface MoveNotesProps {
  info: DataFolderInfo;
}

/** How the last move went, and the old folder it kept, named until the owner hides the note. */
function MoveNotes({ info }: MoveNotesProps): JSX.Element {
  return (
    <>
      {info.moveFailed ? (
        <Banner tone="warn" title={t("settings.data.notMoved.title")}>
          {t(info.moveFailed === "check_failed" ? "settings.data.notMoved.check" : "settings.data.notMoved.copy", {
            path: info.path,
          })}
        </Banner>
      ) : null}
      {info.keptCopy ? (
        <Banner
          title={t("settings.data.kept.title")}
          action={t("settings.data.open")}
          onAction={() => void data.openKept()}
        >
          {t("settings.data.kept.body", { path: info.path, old: info.keptCopy, size: formatSize(info.keptBytes) })}{" "}
          <Button variant="plain" size="sm" onClick={() => void data.hideKept()}>
            {t("settings.data.kept.hide")}
          </Button>
        </Banner>
      ) : null}
    </>
  );
}

export interface ConfirmMoveProps {
  target: MoveTarget;
}

/** Asks before the data folder moves; Cancel is the default. */
export function ConfirmMove({ target }: ConfirmMoveProps): JSX.Element {
  return (
    <Dialog
      title={t("settings.data.moveTitle")}
      confirm={t("settings.data.moveConfirm")}
      cancel={t("settings.data.moveCancel")}
      onConfirm={() => void data.move()}
      onCancel={data.cancel}
    >
      <span class="startup__body">
        <span>{t("settings.data.moveBody", { size: formatSize(target.bytes) })}</span>
        <span class="startup__path">{target.path}</span>
      </span>
    </Dialog>
  );
}
