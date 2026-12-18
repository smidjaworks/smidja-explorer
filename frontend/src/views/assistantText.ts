// The words of Settings › Assistants and the sent lists (boards 105, 106):
// a call's result from Go's code and values, the parts of a file that were
// sent, and who is connected. Go sends codes; every sentence is in the
// catalogue.

import type { AssistantCall, AssistantState } from "../api";
import { formatList, formatTime, t, textFor } from "../i18n";

/** The parts of a file sent, in words: "name and folder, tags". */
export function partsText(parts: readonly string[]): string {
  return formatList(parts.map((p) => textFor(`assistants.part.${p}`) ?? p));
}

/** The tools whose result counts what they list, not files. */
const countedTools = new Set(["list_tags", "list_collections"]);

/** The values a call's result is worded with. */
function valuesOf(call: AssistantCall): Record<string, string | number> {
  const parts = (call.values["parts"] ?? "").split(",").filter((p) => p !== "");
  return {
    ...call.values,
    count: countedTools.has(call.tool) ? Number(call.values["count"] ?? 0) : call.files,
    files: call.files,
    total: Number(call.values["total"] ?? 0),
    tags: call.values["tags"] ?? "",
    parts: partsText(["facts", ...parts]),
  };
}

/** How a call went, as the table's last column says it: "40 of 212 files", "Refused: read only". */
export function resultText(call: AssistantCall): string {
  if (call.result !== "ok") return textFor(`assistants.result.${call.result}`, call.values) ?? call.result;
  return textFor(`assistants.result.ok.${call.tool}`, valuesOf(call)) ?? t("assistants.result.ok");
}

/** The tool of a call: its own name, or Connect for a session refused before any tool. */
export const toolText = (call: AssistantCall): string => call.tool || t("assistants.result.connect");

/** Whether the row of a call has a warn bar: a refusal or a failure. */
export const isRefused = (call: AssistantCall): boolean => call.result !== "ok";

/** The status beside Access: its words, its detail and its tone. */
export function statusOf(s: AssistantState): { text: string; detail?: string; tone: "ok" | "idle" } {
  if (s.access === "off") return { text: t("assistants.status.off"), tone: "idle" };
  const first = s.connected[0];
  if (first === undefined)
    return { text: t("assistants.status.notConnected"), detail: t("assistants.status.none"), tone: "idle" };
  const detail = t("assistants.status.since", { client: first.name, time: formatTime(first.sinceMs) });
  return { text: t("assistants.status.connected"), detail, tone: "ok" };
}

/** The banner of a program refused while off: who and when. */
export function attemptText(s: AssistantState): string | null {
  if (s.refused.atMs === 0 || s.access !== "off") return null;
  const client = s.refused.client || t("assistants.attempt.unknown");
  return t("assistants.attempt", { client, time: formatTime(s.refused.atMs) });
}
