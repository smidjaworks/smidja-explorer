// Recent activity (board 6, rule 12): the last 20 passes that ended in
// this run, newest first: the time, the line's name, what it did in words.

import type { JSX } from "preact";
import { formatTime, t } from "../i18n";
import * as lines from "../queuelines";
import { Heading, ListRow } from "../ui";
import { passName, passText } from "./linesText";

/** The time, the name and the words, as the board draws them. */
const COLUMNS = "52px minmax(0, 1fr) minmax(0, 1.5fr)";

/** The passes that ended since the app started. */
export function QueueActivity(): JSX.Element {
  const ended = lines.passes.value;
  return (
    <section class="panel queue__activity" aria-label={t("lines.activity.title")}>
      <Heading title={t("lines.activity.title")} meta={t("lines.activity.meta")}>
        {t("lines.activity.body")}
      </Heading>
      {ended.length === 0 ? <p class="queue__mute">{t("lines.activity.none")}</p> : null}
      {ended.map((a, at) => (
        <ListRow
          key={`${a.endMs}-${a.kind}-${a.model}-${at}`}
          columns={COLUMNS}
          cells={[{ text: formatTime(a.endMs), mono: true }, passName(a), passText(a)]}
        />
      ))}
    </section>
  );
}
