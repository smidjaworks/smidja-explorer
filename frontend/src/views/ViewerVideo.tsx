// A video on the viewer's stage (board 256, ADR 0082 §2): played by the web
// engine from /file/, its thumbnail until it is, with the player's bar under
// it; or why it does not play here. Nothing plays by itself.

import type { JSX } from "preact";
import { useEffect, useLayoutEffect, useRef } from "preact/hooks";
import type { FileRow } from "../api";
import { t } from "../i18n";
import { fileUrl } from "../picture";
import * as pf from "../picturefailure";
import * as player from "../player";
import * as shellcalls from "../shellcalls";
import { Button, EmptyState } from "../ui";
import * as v from "../viewer";
import { stillUrl } from "../videos";
import { VideoBar } from "./VideoBar";

export interface VideoStageProps {
  row: FileRow;
}

/** Why a video does not play: its file is gone or cannot be read, with Try again; else its format, with Open with the default program. */
function Unplayable({ row }: VideoStageProps): JSX.Element {
  const url = fileUrl(row.id);
  useEffect(() => void pf.ask(row.id), [row.id]);
  const why = pf.reasonOf(row.id);
  if (why === "gone" || why === "unreadable")
    return (
      <EmptyState
        plain
        icon="film"
        title={t(`viewer.failed.${why}.title`)}
        action={t("done.tryAgain")}
        onAction={() => {
          pf.tryAgain(row.id, url);
          player.failed.value = 0;
        }}
      >
        {t(`viewer.failed.${why}`)}
      </EmptyState>
    );
  return (
    <EmptyState
      plain
      icon="film"
      title={t("player.cannot.title")}
      action={t("viewer.openExternal")}
      onAction={() => void shellcalls.openFile(row.id)}
    >
      {t("player.cannot")}
    </EmptyState>
  );
}

/** The video element, and what it says handed to the player. */
function Screen({ row }: VideoStageProps): JSX.Element {
  const el = useRef<HTMLVideoElement>(null);
  useLayoutEffect(() => {
    const video = el.current!;
    player.attach(video, row.id, row.videoMs / 1000);
    return () => player.detach(video);
  }, []);
  const poster = stillUrl(row);
  return (
    <video
      ref={el}
      src={fileUrl(row.id)}
      {...(poster === undefined ? {} : { poster })}
      preload="metadata"
      aria-label={row.name}
      onClick={player.toggle}
      onLoadedMetadata={(e) => player.opened(e.currentTarget)}
      onTimeUpdate={(e) => player.moving(e.currentTarget)}
      onPlay={(e) => player.turned(e.currentTarget)}
      onPause={(e) => player.turned(e.currentTarget)}
      onEnded={(e) => player.turned(e.currentTarget)}
      onError={(e) => player.fail(e.currentTarget)}
    />
  );
}

/** Play over the still of a video not played yet, Play again over the last picture of one that ended. */
function StartButton(): JSX.Element | null {
  const again = player.ended.value;
  if (player.playing.value || (player.started.value && !again)) return null;
  return (
    <div class="viewer__video-start">
      <Button variant={again ? "quiet" : "primary"} icon="play" onClick={player.toggle}>
        {t(again ? "player.again" : "player.play")}
      </Button>
    </div>
  );
}

/** A video with its bar; in full screen the bar is the overlay's (FullScreenBar). */
export function VideoStage({ row }: VideoStageProps): JSX.Element {
  if (player.failed.value === row.id) return <Unplayable row={row} />;
  return (
    <div class="viewer__video">
      <div class="viewer__video-picture">
        <Screen key={row.id} row={row} />
        <StartButton />
      </div>
      {v.fullScreen.value ? null : <VideoBar />}
    </div>
  );
}
