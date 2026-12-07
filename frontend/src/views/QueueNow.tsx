// Now (board 95): under the summary strip, one Card per process that reads
// files, the thumbnails then each model in the order of the roles: what it
// does in one word with its batch and what asked, the pictures it has in
// hand in one row of at most eight (the thumbnails' sample, a batch's
// first), the model server's file with its seconds, or the last file when
// nothing is in hand. Each card keeps one height whatever it has in hand,
// so the Queue never gains or loses a scroll bar by it. A double click on
// a picture opens it in the viewer. The only markup written here is layout.

import type { JSX } from "preact";
import type * as api from "../api";
import { t } from "../i18n";
import { thumbUrl } from "../picture";
import * as boot from "../boot";
import { Card, GridTile, Heading, Status } from "../ui";
import * as work from "../worknow";
import { footText, laneNote, laneStatus, laneTitle, secondsText } from "./nowText";

/** The processes that read files, and what each has in hand this second. */
export function QueueNow(): JSX.Element {
  return (
    <section class="panel queue__now" aria-label={t("now.title")} data-section="now">
      <Heading title={t("now.title")} meta={t("now.meta")}>
        {t("now.body")}
      </Heading>
      <div class="queue__cards">
        {work.lanesShown().map((lane) => (
          <LaneCard key={lane.key} lane={lane} />
        ))}
      </div>
    </section>
  );
}

export interface LaneCardProps {
  lane: api.Lane;
}

/** The most pictures a card shows in hand: one row, the thumbnails' sample and a batch's first. */
export const IN_HAND = 8;

/** One process: its Status, its pictures in hand, and the line under them, each of a fixed height. */
function LaneCard({ lane }: LaneCardProps): JSX.Element {
  const status = laneStatus(lane, boot.worker.value?.state);
  return (
    <Card title={laneTitle(lane)} note={laneNote(lane)}>
      <span class="queue__now-line">
        <Status tone={status.tone} detail={status.detail} {...(status.stopped ? { icon: "alert" as const } : {})}>
          {status.word}
        </Status>
      </span>
      <LaneFiles lane={lane} />
      <p class="queue__mute queue__now-line">{footText(lane, status.stopped, work.clock.value)}</p>
    </Card>
  );
}

/** The pictures in hand, at most eight in one row whose height is kept with none; each named in its tooltip, with its seconds on the model server. */
function LaneFiles({ lane }: LaneCardProps): JSX.Element {
  const now = work.clock.value;
  const server = lane.where === "server";
  return (
    <div class="queue__now-strip">
      {lane.files.slice(0, IN_HAND).map((f) => (
        <GridTile
          key={f.file}
          src={thumbUrl(f.file, "")}
          alt={f.name}
          title={server ? t("now.tile", { name: f.name, seconds: secondsText(f.sentMs, now) }) : f.name}
          ratio="1 / 1"
          onDblClick={() => void work.openFile(f)}
        />
      ))}
    </div>
  );
}
