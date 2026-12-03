// The model server's facts in the Queue (board 85), beside the Worker's,
// followed through server.changed while shown (board 110),
// and in the same form: a flush heading with its state, then who runs it,
// where, and how often it was started again. Shown only while a model
// runs on a server, or the owner's server is set.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type * as api from "../api";
import { t, textFor } from "../i18n";
import * as server from "../modelserver";
import { Heading, PropertyList, Status, type PropertyItem, type Tone } from "../ui";

/** The server's state in one Status: the first model's on it. */
function stateOf(st: api.ServerStatus): { tone: Tone; word: string } {
  if (st.kind === "own") return { tone: st.reason === "" ? "ok" : "danger", word: t("models.server.kind.own") };
  const m = st.models[0];
  if (m?.state === "failed") return { tone: "danger", word: t("models.server.failed") };
  if (m?.state === "running") return { tone: "ok", word: t("models.server.running") };
  return { tone: "idle", word: t("models.server.stopped") };
}

/** Who runs it, its address, its restarts and its last stop. */
function factsOf(st: api.ServerStatus): PropertyItem[] {
  const m = st.models[0];
  const address = st.kind === "own" ? st.address : (m?.address ?? "");
  const stop = m?.reason ? textFor(`description.server.${m.reason}`) : undefined;
  return [
    { label: t("queue.server.runBy"), value: t(`models.server.kind.${st.kind}`) },
    ...(address ? [{ label: t("models.server.fact.address"), value: address, mono: true }] : []),
    ...(st.kind === "app"
      ? [{ label: t("models.server.fact.restarted"), value: t("models.server.restarts", { count: m?.restarts ?? 0 }) }]
      : []),
    ...(stop ? [{ label: t("queue.worker.lastStop"), value: stop }] : []),
  ];
}

/** The Model server's facts, while it has any. */
export function QueueServer(): JSX.Element | null {
  useEffect(() => server.follow(), []); // each server.changed, not one read (board 110)
  const st = server.status.value;
  if (!st || (st.kind === "app" && st.models.length === 0)) return null;
  const look = stateOf(st);
  return (
    <div class="panel queue__worker">
      <Heading level={3} flush title={t("models.server.title")} end={<Status tone={look.tone}>{look.word}</Status>} />
      <PropertyList items={factsOf(st)} />
    </div>
  );
}
