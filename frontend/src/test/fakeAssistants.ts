// Settings › Assistants (MCP) and Privacy's never-send rules of the fake API
// (boards 105, 106): access off at first, the twelve tools, one call, the
// rules held in memory as the Go side keeps them.

import { vi } from "vitest";
import type { AssistantAccess, AssistantCall, AssistantConnect, AssistantState, NeverSend, SentSummary } from "../api";

const READS = [
  "library_info",
  "search",
  "get_file",
  "get_thumbnail",
  "list_tags",
  "get_tag",
  "find_similar",
  "list_suggestions",
];
const WRITES = ["add_tags", "remove_tags", "answer_suggestions", "request_description"];

/** The state at the start: off, every tool on, nobody connected. */
export function startState(): AssistantState {
  return {
    rev: 0,
    access: "off",
    off: [],
    tools: [...READS.map((name) => ({ name, write: false })), ...WRITES.map((name) => ({ name, write: true }))],
    connected: [],
    refused: { client: "", atMs: 0 },
  };
}

const CONNECT: AssistantConnect = {
  program: "C:\\Program Files\\reflib\\smidja.exe",
  name: "smidja-explorer",
  arg: "mcp",
  found: true,
};

/** One refused call, as the table shows it. */
const CALLS: AssistantCall[] = [
  {
    atMs: 1_764_770_700_000,
    client: "Claude Desktop",
    tool: "add_tags",
    files: 3,
    result: "unknown_tag",
    values: { name: "kitty" },
  },
];

export function fakeAssistants() {
  let state = startState();
  let rules: NeverSend = { folders: [], tags: [], files: 0 };
  const listeners = new Set<(s: AssistantState) => void>();
  const change = (next: Partial<AssistantState>): void => {
    state = { ...state, ...next, rev: state.rev + 1 };
    listeners.forEach((fn) => fn(state));
  };
  const spies = {
    assistantState: vi.fn(async (): Promise<AssistantState> => state),
    setAssistantAccess: vi.fn(async (access: AssistantAccess): Promise<void> => change({ access })),
    setAssistantTool: vi.fn(async (tool: string, on: boolean): Promise<void> =>
      change({ off: on ? state.off.filter((t) => t !== tool) : [...state.off, tool] }),
    ),
    assistantCalls: vi.fn(async (): Promise<AssistantCall[]> => CALLS),
    assistantConnect: vi.fn(async (): Promise<AssistantConnect> => CONNECT),
    revealAssistantCalls: vi.fn(async (): Promise<void> => undefined),
    dismissAssistantRefused: vi.fn(async (): Promise<void> => change({ refused: { client: "", atMs: 0 } })),
    copySnippet: vi.fn(async (_text: string): Promise<void> => undefined),
    onAssistantChanged: vi.fn((fn: (s: AssistantState) => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
    neverSend: vi.fn(async (): Promise<NeverSend> => rules),
    addNeverSendFolder: vi.fn(async (path: string): Promise<void> => {
      rules = {
        ...rules,
        folders: [...rules.folders, { path, shown: path, files: 1, missing: false }],
        files: rules.files + 1,
      };
    }),
    removeNeverSendFolder: vi.fn(async (path: string): Promise<void> => {
      rules = { ...rules, folders: rules.folders.filter((f) => f.path !== path) };
    }),
    addNeverSendTag: vi.fn(async (tag: number): Promise<void> => {
      rules = { ...rules, tags: [...rules.tags, { tag, name: `tag ${tag}`, kind: "general", files: 2 }] };
    }),
    removeNeverSendTag: vi.fn(async (tag: number): Promise<void> => {
      rules = { ...rules, tags: rules.tags.filter((t) => t.tag !== tag) };
    }),
    sentSummary: vi.fn(async (): Promise<SentSummary> => ({ days: 90, most: 2000, hosts: [], requests: [] })),
  };
  return {
    spies,
    /** A program tried to connect while off. */
    refusedAttempt: (client: string, atMs: number): void => change({ refused: { client, atMs } }),
    reset: (): void => {
      state = startState();
      rules = { folders: [], tags: [], files: 0 };
      listeners.clear();
    },
  };
}
