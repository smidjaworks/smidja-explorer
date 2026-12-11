// The UI's calls to Go: Settings › Assistants (MCP) and Settings › Privacy's
// never-send rules and sent list (ADR 0028, boards 105 and 106).
// Only the files of this folder talk to Go (ADR 0019).

import { AssistantChanged } from "../../bindings/events";
import type {
  AssistantAttempt,
  AssistantCall as AssistantCallDTO,
  AssistantClient,
  AssistantConnect,
  AssistantState as AssistantStateDTO,
  AssistantTool,
  NeverSend as NeverSendDTO,
  NeverSendFolder,
  NeverSendTag,
  SentHost,
  SentRequest,
  SentLine,
  SentSummary as SentSummaryDTO,
} from "../../bindings/reflib/internal/api/models";
import * as AssistantService from "../../bindings/reflib/internal/app/assistantservice";
import * as PrivacyService from "../../bindings/reflib/internal/app/privacyservice";
import { on } from "./internal";

export type {
  AssistantAttempt,
  AssistantClient,
  AssistantConnect,
  AssistantTool,
  NeverSendFolder,
  NeverSendTag,
  SentHost,
  SentRequest,
  SentLine,
};

/** What assistants may do: nothing, read, or read and tag. */
export type AssistantAccess = "off" | "read" | "tag";
export const ASSISTANT_ACCESS: readonly AssistantAccess[] = ["off", "read", "tag"];
const accessOf = (a: string): AssistantAccess => ASSISTANT_ACCESS.find((x) => x === a) ?? "off";

/** The section's state: access, the tools switched off, every tool, who is connected, the last refused attempt. */
export interface AssistantState extends Omit<AssistantStateDTO, "access" | "off" | "tools" | "connected"> {
  access: AssistantAccess;
  off: string[];
  tools: AssistantTool[];
  connected: AssistantClient[];
}
const stateOf = (s: AssistantStateDTO): AssistantState => ({
  ...s,
  access: accessOf(s.access),
  off: s.off ?? [],
  tools: s.tools ?? [],
  connected: s.connected ?? [],
});

/** One of the latest calls: when, which program, which tool, how many files, how it went. */
export interface AssistantCall extends Omit<AssistantCallDTO, "values"> {
  values: Record<string, string>;
}
const callOf = (c: AssistantCallDTO): AssistantCall => {
  const values: Record<string, string> = {};
  for (const [k, v] of Object.entries(c.values ?? {})) if (v !== undefined) values[k] = v;
  return { ...c, values };
};

export const assistantState = (): Promise<AssistantState> => AssistantService.State().then(stateOf);
export const setAssistantAccess = (access: AssistantAccess): Promise<void> => AssistantService.SetAccess(access);
export const setAssistantTool = (tool: string, on: boolean): Promise<void> => AssistantService.SetTool(tool, on);
/** The latest 20 calls, newest first. */
export const assistantCalls = (): Promise<AssistantCall[]> =>
  AssistantService.Calls().then((calls) => (calls ?? []).map(callOf));
/** The path of smidja.exe beside the running app, for the snippets. */
export const assistantConnect = (): Promise<AssistantConnect> => AssistantService.Connect();
/** Shows logs\mcp.jsonl in Explorer. */
export const revealAssistantCalls = (): Promise<void> => AssistantService.RevealCalls();
/** Closes the banner of the last attempt refused while off. */
export const dismissAssistantRefused = (): Promise<void> => AssistantService.DismissRefused();
/** Puts a snippet on the clipboard. */
export const copySnippet = (text: string): Promise<void> => AssistantService.CopyText(text);
/** Calls back when access, a tool, a connection or a call changed. */
export const onAssistantChanged = (fn: (s: AssistantState) => void): (() => void) =>
  on(AssistantChanged, (s) => fn(stateOf(s)));

/** The never-send rules, each with its files, and how many files they keep from an assistant. */
export interface NeverSend extends Omit<NeverSendDTO, "folders" | "tags"> {
  folders: NeverSendFolder[];
  tags: NeverSendTag[];
}
export const neverSend = (): Promise<NeverSend> =>
  PrivacyService.NeverSend().then((n) => ({ ...n, folders: n.folders ?? [], tags: n.tags ?? [] }));
export const addNeverSendFolder = (path: string): Promise<void> => PrivacyService.AddNeverSendFolder(path);
export const removeNeverSendFolder = (path: string): Promise<void> => PrivacyService.RemoveNeverSendFolder(path);
export const addNeverSendTag = (tag: number): Promise<void> => PrivacyService.AddNeverSendTag(tag);
export const removeNeverSendTag = (tag: number): Promise<void> => PrivacyService.RemoveNeverSendTag(tag);

/** The files sent to each program in the last days. */
export interface SentSummary extends Omit<SentSummaryDTO, "hosts" | "requests"> {
  hosts: SentHost[];
  /** The update checks and downloads, newest first (board 120, D14). */
  requests: SentRequest[];
}
export const sentSummary = (): Promise<SentSummary> =>
  PrivacyService.SentSummary().then((s) => ({ ...s, hosts: s.hosts ?? [], requests: s.requests ?? [] }));
