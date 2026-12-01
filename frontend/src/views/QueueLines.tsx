// The Queue's lines (board 6): every kind of background work, one line
// each, in their groups in two columns; Upkeep folded to one line while it
// is idle; "N failed" opens the failures of that line, Open the screen of
// work started elsewhere. The only markup written here is layout.

import type { JSX } from "preact";
import type * as api from "../api";
import * as exchange from "../exchange";
import { t } from "../i18n";
import * as queue from "../queue";
import * as lines from "../queuelines";
import { openCompare, openModels } from "../tabs";
import * as transfers from "../transfers";
import { Button, Progress, Heading, Status } from "../ui";
import { barOf, countText, lastText, lineName, nowText, stateText, stateTone } from "./linesText";

/** The groups in each column: the files and the models; what comes of them, upkeep and the rest. */
const COLUMNS: readonly (readonly lines.GroupId[])[] = [
  ["files", "models"],
  ["found", "upkeep", "elsewhere"],
];

/** Every line of background work, in its groups. */
export function QueueLines(): JSX.Element {
  const shown = lines.groups();
  return (
    <section class="panel queue__lines" aria-label={t("lines.title")}>
      {COLUMNS.map((ids, at) => (
        <div class="queue__column" key={at}>
          {shown
            .filter((g) => ids.includes(g.id))
            .map((g) => (
              <LineGroup key={g.id} group={g} />
            ))}
        </div>
      ))}
    </section>
  );
}

export interface LineGroupProps {
  group: lines.Group;
}

/** A group: its title and note, then its lines; folded, one line saying when it last finished. */
function LineGroup({ group }: LineGroupProps): JSX.Element {
  if (group.folded) return <FoldedUpkeep group={group.lines} />;
  return (
    <div class="queue__group">
      <div class="queue__group-head">
        <Heading level={3} title={t(`lines.group.${group.id}`)} />
        <span class="queue__mute">{t(`lines.group.${group.id}.note`)}</span>
      </div>
      {group.lines.map((l) => (
        <Line key={lines.failKey(l)} line={l} />
      ))}
    </div>
  );
}

export interface FoldedUpkeepProps {
  group: readonly api.JobStatus[];
}

/** Upkeep while all of it is up to date: one line (rule 2). */
function FoldedUpkeep({ group }: FoldedUpkeepProps): JSX.Element {
  return (
    <div class="queue__group">
      <div class="queue__line">
        <div class="queue__line-head">
          <span class="queue__line-name">{t("lines.upkeep")}</span>
          <Status tone="idle">{t("lines.state.idle")}</Status>
          <span class="queue__count queue__line-count">{lastText(lines.lastOf(group))}</span>
        </div>
      </div>
    </div>
  );
}

/** The screen of work started elsewhere, for Open (rule 10). */
function openerOf(kind: string): (() => void) | null {
  if (kind === "export" || kind === "import") return exchange.show;
  if (kind === "download") return openModels;
  if (kind === "compare") return openCompare;
  if (kind === "transfer") return () => void (transfers.listOpen.value = true);
  return null;
}

export interface LineProps {
  line: api.JobStatus;
}

/** One line: name, state, count, "N failed", Open; the bar; what it does now. */
function Line({ line }: LineProps): JSX.Element {
  const name = lineName(line);
  const bar = barOf(line);
  const now = nowText(line);
  const open = openerOf(line.kind);
  const tone = stateTone(line);
  return (
    <div class="queue__line">
      <div class="queue__line-head">
        <span class="queue__line-name">{name}</span>
        <Status tone={tone}>{stateText(line)}</Status>
        <span class="queue__count queue__line-count">{countText(line)}</span>
        {line.failed > 0 ? (
          <Button variant="danger" size="xs" onClick={() => void queue.showFailures(lines.failKey(line))}>
            {t("lines.failed", { count: line.failed })}
          </Button>
        ) : null}
        {open ? (
          <Button variant="quiet" size="xs" onClick={open}>
            {t("lines.open")}
          </Button>
        ) : null}
      </div>
      {bar ? (
        <Progress value={bar.value} max={bar.max} tone={tone === "warn" ? "warn" : "accent"} aria-label={name} />
      ) : null}
      {now ? <span class="queue__mute">{now}</span> : null}
    </div>
  );
}
