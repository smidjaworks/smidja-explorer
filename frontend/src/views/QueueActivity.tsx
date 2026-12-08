// Recent activity (board 6, rule 12): the last 20 passes that ended in
// this run, newest first: the time, the line's name, what it did in words.

import type { JSX } from "preact";
import type { Activity } from "../api";
import { formatTime, t } from "../i18n";
import * as lines from "../queuelines";
import { Heading, Table, useWaited, type TableColumn, type TableRow } from "../ui";
import { passName, passText, passTone } from "./linesText";

/** When it ended, the line's name and what it did (board 68): a plain table, newest first, nothing sorts. */
const columns = (): readonly TableColumn<"ended" | "work" | "what">[] => [
  { key: "ended", label: t("lines.activity.ended"), width: "var(--column-short)", align: "end", mono: true },
  { key: "work", label: t("lines.activity.work"), width: "minmax(0, 1.4fr)" },
  { key: "what", label: t("lines.activity.what"), width: "minmax(0, 2fr)" },
];

/** One pass and its place in the list, which tells two passes that ended in the same millisecond apart. */
interface Ended {
  pass: Activity;
  at: number;
}

/** One pass as a row; what happened in its tone's colour when it failed, stopped or passed a check. */
function passRow({ pass: a, at }: Ended): TableRow {
  const tone = passTone(a);
  const what = tone ? { text: passText(a), tone } : passText(a);
  return { key: `${a.endMs}-${a.kind}-${a.model}-${at}`, cells: [formatTime(a.endMs), passName(a), what] };
}

/** The rows' places while the first read comes, past the wait (board 110). */
const PLACES = 3;

/** The passes that ended since the app started; before the first read, past the wait, their places. */
export function QueueActivity(): JSX.Element {
  const ended = lines.passes.value;
  const reading = !lines.passesRead.value;
  const waited = useWaited(reading);
  return (
    <section class="panel queue__activity" aria-label={t("lines.activity.title")} data-section="activity">
      <Heading title={t("lines.activity.title")} meta={t("lines.activity.meta")}>
        {t("lines.activity.body")}
      </Heading>
      <Table
        aria-label={t("lines.activity.title")}
        columns={columns()}
        rows={ended.map((pass, at): Ended => ({ pass, at }))}
        draw={passRow}
        empty={{ title: t("lines.activity.none") }}
        {...(reading ? { loading: waited ? PLACES : 0 } : {})}
      />
    </section>
  );
}
