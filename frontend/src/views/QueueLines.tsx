// The Queue's cards (board 61): one JobCard per kind of background work,
// in board 6's groups in the order the work flows, three to a row on a wide
// window; the models' one pause on their heading; Upkeep folded to its
// heading while all of it is up to date. The only markup written here is
// layout.

import { Fragment, type JSX } from "preact";
import type * as api from "../api";
import { t } from "../i18n";
import * as jobs from "../jobs";
import * as lines from "../queuelines";
import { Heading, JobCard } from "../ui";
import { cardOf } from "./jobCards";
import { lastText } from "./linesText";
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

/** Upkeep folded: all up to date, and when it last finished. */
function foldedNote(group: readonly api.JobStatus[]): string {
  const last = lastText(lines.lastOf(group));
  return last ? t("lines.upkeep.folded", { last }) : t("lines.upkeep.foldedNever");
}

export interface CardGroupProps {
  group: lines.Group;
}

/** A group: its level 4 heading with its note, then its cards; folded, the heading alone says when Upkeep last finished. */
function CardGroup({ group }: CardGroupProps): JSX.Element {
  const note = group.folded ? foldedNote(group.lines) : t(`lines.group.${group.id}.note`);
  return (
    <div class="queue__group">
      <Heading
        level={4}
        title={t(`lines.group.${group.id}`)}
        note={note}
        {...(group.id === "models" ? modelsAction() : {})}
      />
      {group.folded ? null : (
        <div class="queue__cards">
          {group.lines.map((l) => (
            <JobCard key={lines.failKey(l)} {...cardOf(l)} />
          ))}
        </div>
      )}
    </div>
  );
}
