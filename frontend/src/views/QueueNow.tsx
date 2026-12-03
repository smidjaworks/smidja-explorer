// Now (board 95): under the summary strip, one Card per process that reads
// files, the thumbnails then each model in the order of the roles: what it
// does in one word with its batch and what asked, the pictures it has in
// hand (a model's batch whole, the thumbnails' sample of eight), the
// seconds they have been there, or the last file when nothing is in hand.
// A double click on a picture opens it in the viewer. The only markup
// written here is layout.

import type { JSX } from "preact";
import type * as api from "../api";
import { t } from "../i18n";
import { thumbUrl } from "../picture";
import * as s from "../state";
import { Card, GridTile, Heading, Status } from "../ui";
import * as work from "../worknow";
import { footText, laneNote, laneStatus, laneTitle, secondsText } from "./nowText";

/** The processes that read files, and what each has in hand this second. */
export function QueueNow(): JSX.Element {
  return (
    <section class="panel queue__now" aria-label={t("now.title")}>
      <Heading title={t("now.title")} meta={t("now.meta")}>
        {t("now.body")}
      </Heading>
      <div class="queue__cards">
        {work.lanes.value.map((lane) => (
          <LaneCard key={lane.key} lane={lane} />
        ))}
      </div>
    </section>
  );
}

export interface LaneCardProps {
  lane: api.Lane;
}

/** One process: its Status, its pictures in hand, and the line under them. */
function LaneCard({ lane }: LaneCardProps): JSX.Element {
  const status = laneStatus(lane, s.worker.value?.state);
  return (
    <Card title={laneTitle(lane)} note={laneNote(lane)}>
      <Status tone={status.tone} detail={status.detail} {...(status.stopped ? { icon: "alert" as const } : {})}>
        {status.word}
      </Status>
      {lane.files.length > 0 ? <LaneFiles lane={lane} /> : null}
      <p class="queue__mute">{footText(lane, status.stopped)}</p>
    </Card>
  );
}

/** The pictures in hand: named with their seconds on the model server, which takes one at a time; small and plain for a batch. */
function LaneFiles({ lane }: LaneCardProps): JSX.Element {
  const named = lane.where === "server";
  const now = work.clock.value;
  return (
    <div class={named ? "queue__now-named" : "queue__now-small"}>
      {lane.files.map((f) => (
        <GridTile
          key={f.file}
          src={thumbUrl(f.file, "")}
          alt={f.name}
          title={f.name}
          ratio={named ? "3 / 4" : "1 / 1"}
          {...(named ? { name: f.name, label: secondsText(f.sentMs, now) } : {})}
          onDblClick={() => void work.openFile(f)}
        />
      ))}
    </div>
  );
}
