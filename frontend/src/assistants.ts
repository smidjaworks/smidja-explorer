// Settings › Assistants (MCP) and Settings › Privacy (ADR 0028, boards 105
// and 106): what Go says of the MCP server, read when a section opens and
// followed through assistant.changed, the never-send rules, and the words
// the sections make from Go's codes. Go checks every rule; this only shows
// them and sends the owner's changes.

import { signal } from "@preact/signals";
import * as api from "./api";
import type {
  AssistantAccess,
  AssistantCall,
  AssistantConnect,
  AssistantState,
  AssistantTool,
  NeverSend,
  SentSummary,
} from "./api";
import { failure } from "./apiError";
import * as set from "./settings";
import { openSettings } from "./tabs";

/** The section's state; null until it is read. */
export const state = signal<AssistantState | null>(null);
/** The latest calls, newest first. */
export const calls = signal<AssistantCall[]>([]);
/** Where rl.exe is, for the snippets; null until it is read. */
export const connect = signal<AssistantConnect | null>(null);
/** The never-send rules; null until they are read. */
export const rules = signal<NeverSend | null>(null);
/** What was sent to each program lately; null until it is read. */
export const sent = signal<SentSummary | null>(null);

const reading = failure();
const refusal = failure();
/** Why the section could not be read; null when it was. */
export const failed = reading.error;
/** Why the last change was refused; null when none was. */
export const refused = refusal.error;
export const dismiss = refusal.dismiss;

/** Reads Settings › Assistants. */
export async function load(): Promise<void> {
  await Promise.all([
    reading.read(state, api.assistantState),
    reading.read(calls, api.assistantCalls),
    reading.read(connect, api.assistantConnect),
    reading.read(rules, api.neverSend),
  ]);
}

/** Reads Settings › Privacy. */
export async function loadPrivacy(): Promise<void> {
  await Promise.all([reading.read(rules, api.neverSend), reading.read(sent, api.sentSummary)]);
}

/** Follows assistant.changed: the state, and the calls after each one. Returns the function that stops it. */
export function listen(): () => void {
  return api.onAssistantChanged((next) => {
    if (state.value === null || next.rev > state.value.rev) state.value = next;
    void reading.read(calls, api.assistantCalls);
  });
}

/** Runs a change; a refusal is shown in the section. */
const change = (run: () => Promise<unknown>, then?: () => unknown): Promise<boolean> => refusal.run(run, then);

export const setAccess = (access: AssistantAccess): Promise<boolean> =>
  change(() => api.setAssistantAccess(access), load);
export const setTool = (tool: string, on: boolean): Promise<boolean> =>
  change(() => api.setAssistantTool(tool, on), load);
export const revealCalls = (): Promise<boolean> => change(api.revealAssistantCalls);
export const copy = (text: string): Promise<boolean> => change(() => api.copySnippet(text));

/** Asks for a folder with the dialog of the system and never sends it. A cancelled dialog changes nothing. */
export async function addFolder(title: string): Promise<void> {
  const path = await api.pickFolder(title).catch((err: unknown) => {
    refusal.fail(err);
    return "";
  });
  if (path) await change(() => api.addNeverSendFolder(path), loadPrivacy);
}
export const removeFolder = (path: string): Promise<boolean> =>
  change(() => api.removeNeverSendFolder(path), loadPrivacy);
export const addTag = (tag: number): Promise<boolean> => change(() => api.addNeverSendTag(tag), loadPrivacy);
export const removeTag = (tag: number): Promise<boolean> => change(() => api.removeNeverSendTag(tag), loadPrivacy);

/** Whether assistants are on: the Settings row's note (board 106). */
export const isOn = (s: AssistantState | null): boolean => s !== null && s.access !== "off";

/** Whether a tool's box is ticked: its own switch, and a tag tool only while Read and tag. */
export const toolOn = (s: AssistantState, tool: AssistantTool): boolean =>
  !s.off.includes(tool.name) && (!tool.write || s.access === "tag");

/** How many tools are on now. */
export const toolsOn = (s: AssistantState): number => s.tools.filter((tool) => toolOn(s, tool)).length;

/** Claude Desktop's settings for the server: the text of its snippet. */
export function desktopSnippet(c: AssistantConnect): string {
  return JSON.stringify({ mcpServers: { [c.name]: { command: c.program, args: [c.arg] } } }, null, 2);
}

/** Claude Code's command that adds the server. */
export const codeSnippet = (c: AssistantConnect): string => `claude mcp add ${c.name} -- "${c.program}" ${c.arg}`;

/** Shows Settings › Assistants: the tray's assistants line. */
export function openAssistants(): void {
  set.section.value = "assistants";
  openSettings();
}

/** Shows Settings › Privacy: Open Privacy in Assistants. */
export function openPrivacy(): void {
  set.section.value = "privacy";
}
