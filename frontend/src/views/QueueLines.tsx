// The Queue's cards (boards 61 and 94): one JobCard per kind of background
// work, in board 6's groups in the order the work flows, three to a row on
// a wide window; the models' one pause on their heading, which is the mode
// "Only when I say" (board 135). Every group and
// every card is drawn at every moment, in the same place: a card changes
// only its words, its colour and its bar. The only markup written here is
// layout.

import { Fragment, type JSX } from "preact";
import { t } from "../i18n";
import * as jobs from "../jobs";
import * as lines from "../queuelines";
import * as nav from "../queuenav";
import * as boot from "../boot";
import { EmptyState, Heading, JobCard } from "../ui";
import { cardOf } from "./jobCards";
import { QueueAsks } from "./QueueAsks";

/** Every kind of background work, in its groups; under the models' cards, what was asked to be described (board 97). With Only what needs you, only the cards that wait on the owner, or a line saying none does (board 137). */
export function QueueLines(): JSX.Element {
  const groups = nav.shownGroups(boot.worker.value?.state);
  const only = nav.onlyNeeds.value;
  return (
    <section class="panel queue__lines" aria-label={t("lines.title")}>
      {only && groups.length === 0 ? (
        <EmptyState
          plain
          icon="check"
          title={t("queue.onlyNeeds.none")}
          action={t("queue.onlyNeeds.all")}
          onAction={() => (nav.onlyNeeds.value = false)}
        >
          {t("queue.onlyNeeds.none.text")}
        </EmptyState>
      ) : null}
      {groups.map((g) => (
        <Fragment key={g.id}>
          <CardGroup group={g} />
          {g.id === "models" && !only ? <QueueAsks /> : null}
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

/** A group's note: Started elsewhere says when nothing in it runs (rule 3); the models, paused, where that is set (board 135). */
function noteOf(group: lines.Group): string {
  if (group.id === "elsewhere" && group.lines.length === 0) return t("lines.group.elsewhere.none");
  if (group.id === "models" && lines.modelsPaused()) return t("lines.group.models.paused");
  return t(`lines.group.${group.id}.note`);
}

export interface CardGroupProps {
  group: lines.Group;
}

/** The fold of a group with nothing to say (board 110): the owner opens it; one with something to say is always open. */
function foldOf(group: lines.Group): { open?: boolean; onToggle?: (open: boolean) => void; toggleLabel?: string } {
  if (!nav.quiet(group)) return {};
  return {
    open: nav.isOpen(group),
    onToggle: (open) => nav.fold(group.id, open),
    toggleLabel: t("queue.fold", { name: t(`lines.group.${group.id}`) }),
  };
}

/** A group: its level 4 heading with its note, then its cards; Started elsewhere with nothing running says what would show there. Upkeep and Started elsewhere fold while quiet. */
function CardGroup({ group }: CardGroupProps): JSX.Element {
  const open = nav.isOpen(group);
  return (
    <div class="queue__group" data-section={group.id}>
      <Heading
        level={4}
        title={t(`lines.group.${group.id}`)}
        note={noteOf(group)}
        {...(group.id === "models" ? modelsAction() : {})}
        {...foldOf(group)}
      />
      {!open ? null : group.lines.length > 0 ? (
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
