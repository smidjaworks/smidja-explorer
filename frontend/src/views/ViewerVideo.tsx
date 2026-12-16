// A video on the viewer's stage until the app plays one (board 254, ADR
// 0082): its frame, no larger than the stage, over Open with the default
// program; or why there is none.

import type { JSX } from "preact";
import type { FileRow } from "../api";
import { t } from "../i18n";
import * as shellcalls from "../shellcalls";
import { openSettingsAt } from "../tabs";
import { Button, EmptyState } from "../ui";
import * as videos from "../videos";

export interface VideoStillProps {
  row: FileRow;
}

/** Why a video has no picture, with Open with the default program, or the way to the settings while there is no ffmpeg. */
function NoFrame({ row }: VideoStillProps): JSX.Element {
  const why = videos.unframed(row);
  const act =
    why === "no_tool"
      ? { action: t("video.openSettings"), onAction: () => openSettingsAt("thumbnails") }
      : { action: t("viewer.openExternal"), onAction: () => void shellcalls.openFile(row.id) };
  return (
    <EmptyState plain icon="film" title={t(`video.${why}.title`)} {...act}>
      {t(`video.${why}`)}
    </EmptyState>
  );
}

/** A video's frame with the button that opens it in the owner's player. */
export function VideoStill({ row }: VideoStillProps): JSX.Element {
  const src = videos.stillUrl(row);
  if (src === undefined) return <NoFrame row={row} />;
  return (
    <div class="viewer__video">
      <img
        key={src}
        src={src}
        alt={t("video.frame", { name: row.name })}
        draggable={false}
        onError={() => videos.frameFailed(row, src)}
      />
      <Button variant="primary" icon="external" onClick={() => void shellcalls.openFile(row.id)}>
        {t("viewer.openExternal")}
      </Button>
    </div>
  );
}
