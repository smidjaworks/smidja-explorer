// The Queue's cards (boards 61 and 94): one JobCard per kind of background
// work, in board 6's groups in the order the work flows, three to a row on
// a wide window; the models' one pause on their heading. Every group and
// every card is drawn at every moment, in the same place: a card changes
// only its words, its colour and its bar. The only markup written here is
// layout.

import { Fragment, type JSX } from "preact";
import { t } from "../i18n";
import * as jobs from "../jobs";
import * as lines from "../queuelines";
import { Heading, JobCard } from "../ui";
import { cardOf } from "./jobCards";
import { QueueAsks } from "./QueueAsks";

/** Every kind of background work, in its groups; under the models' cards, what was asked to be described (board 97). */
export function QueueLines(): JSX.Element {
  return (
    <section class="panel queue__lines" aria-label={t("lines.title")}>
      {lines.groups().map((g) => (
        <Fragment key={g.id}>
          <CardGroup group={g} />
          {g.id === "models" ? <QueueAsks /> : null}
        </Fragment>
      ))}
    </section>
  );
}

/** The models' heading button: their one pause, or Resume while it is on (Q1). */
function modelsAction(): { action: string; onAction: () => void } {
  return lines.modelsPaused()
    ? { action: t("lines.models.resume"), onAction: () => void jobs.resumeKind("describe") }
    : { action: t("lines.models.pause"), onAction: () => void jobs.pauseKind("describe") };
}

/** A group's note: Started elsewhere says when nothing in it runs (rule 3). */
function noteOf(group: lines.Group): string {
  if (group.id === "elsewhere" && group.lines.length === 0) return t("lines.group.elsewhere.none");
  return t(`lines.group.${group.id}.note`);
}

export interface CardGroupProps {
  group: lines.Group;
}

/** A group: its level 4 heading with its note, then its cards; Started elsewhere with nothing running says what would show there. */
function CardGroup({ group }: CardGroupProps): JSX.Element {
  return (
    <div class="queue__group">
      <Heading
        level={4}
        title={t(`lines.group.${group.id}`)}
        note={noteOf(group)}
        {...(group.id === "models" ? modelsAction() : {})}
      />
      {group.lines.length > 0 ? (
        <div class="queue__cards">
          {group.lines.map((l) => (
            <JobCard key={lines.cardKey(l)} {...cardOf(l)} />
          ))}
        </div>
      ) : (
        <p class="queue__mute">{t("lines.group.elsewhere.empty")}</p>
      )}
    </div>
  );
}
