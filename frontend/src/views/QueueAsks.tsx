// "Asked for" in the Queue (board 97): under the models' cards while
// anything is asked, a Table of each ask in the order it is described:
// what, when asked, done, time left, its state, and Cancel; a folder kept
// open for its new pictures has Stop. A finished ask stays as Done until
// the app closes.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type * as api from "../api";
import * as ask from "../describeask";
import { formatDuration, formatNumber, formatTime, t } from "../i18n";
import * as lines from "../queuelines";
import { Button, Heading, Status, Table, type TableColumn, type TableRow, type Tone } from "../ui";

type Column = "what" | "asked" | "done" | "left" | "state" | "act";

/** What, Asked, Done, Time left, State, and the button, as board 97 draws them. */
const columns = (): TableColumn<Column>[] => [
  { key: "what", label: t("asks.col.what"), width: "minmax(0, 1.6fr)" },
  { key: "asked", label: t("asks.col.asked"), width: "var(--column-short)", align: "end", mono: true },
  { key: "done", label: t("asks.col.done"), width: "var(--column-word)", align: "end", mono: true },
  { key: "left", label: t("asks.col.left"), width: "var(--column-short)", align: "end", mono: true },
  { key: "state", label: t("asks.col.state"), width: "minmax(0, 1fr)" },
  { key: "act", label: "", width: "var(--column-short)" },
];

/** "412 pictures you picked", "D:\Refs\Armor and its subfolders, and new pictures", "Tagged "rim light"". */
export function whatOf(a: api.DescribeAsk): string {
  const scope = a.scope;
  if (scope.kind === "tag") return t("asks.what.tag", { name: a.name });
  if (scope.kind === "dir") {
    const key = scope.below ? (scope.follow ? "asks.what.dirBelowFollow" : "asks.what.dirBelow") : "asks.what.dir";
    return t(scope.follow && !scope.below ? "asks.what.dirFollow" : key, { path: a.name });
  }
  return t("asks.what.files", { count: a.total });
}

/** The state as a Status: working, waiting its turn, done (with failures), or watching the folder. */
function stateOf(a: api.DescribeAsk): { tone: Tone; text: string } {
  if (a.state === "working") return { tone: "ok", text: t("asks.state.working") };
  if (a.state === "waiting") return { tone: "idle", text: t("asks.state.waiting") };
  if (a.state === "following") return { tone: "idle", text: t("asks.state.following") };
  if (a.failed > 0) return { tone: "warn", text: t("asks.state.doneFailed", { count: a.failed }) };
  return { tone: "ok", text: t("asks.state.done") };
}

/** One ask as a row; a done one has no button. */
function drawAsk(a: api.DescribeAsk): TableRow {
  const state = stateOf(a);
  const open = a.state !== "done";
  const label = a.scope.follow ? t("asks.stop") : t("asks.cancel");
  const button = open ? (
    <Button size="xs" variant="plain" onClick={() => void ask.cancelAsk(a.id)}>
      {label}
    </Button>
  ) : (
    ""
  );
  return {
    key: a.id,
    cells: [
      whatOf(a),
      formatTime(a.askedMs),
      t("asks.done", { done: formatNumber(a.done), total: formatNumber(a.total) }),
      open && a.seconds > 0 ? formatDuration(a.seconds * 1000, "left") : "",
      { text: <Status tone={state.tone}>{state.text}</Status> },
      { text: button },
    ],
    ...(open ? {} : { muted: true }),
  };
}

/** What the description model's line says now, for reading the asks again as it moves. */
function lineKey(): string {
  const l = lines.lines.value.find((x) => x.role === "captioner:image");
  return l ? `${l.state}:${l.done}:${l.total}:${l.now.code}` : "";
}

/** "Asked for" under the models' cards, while anything is asked; nothing otherwise. */
export function QueueAsks(): JSX.Element | null {
  const key = lineKey();
  useEffect(() => void ask.readAsks(), [key]);
  const list = ask.asks.value ?? [];
  if (list.length === 0) return null;
  const open = list.filter((a) => a.state !== "done").length;
  return (
    <div class="queue__group">
      <Heading level={4} title={t("asks.title")} count={formatNumber(open)} note={t("asks.note")} />
      <Table aria-label={t("asks.title")} columns={columns()} rows={list} draw={drawAsk} />
    </div>
  );
}
