// The descriptions and the model server of the fake API (ADR 0008, 0059;
// boards 83, 84, 85): each file's description as a test sets it, what
// Describe now answers, the server's block, and descriptions.changed sent
// as the Go side does.

import { vi } from "vitest";
import type { DescribeNow, Description, DescriptionDTO, DescriptionState, ServerStatus } from "../api";

/** What the fake answers, set by a test. */
export interface DescribeData {
  /** Each file's description; a file not in it has none, with no description model in use. */
  descriptions: Map<number, DescriptionDTO>;
  /** What Describe now asks first, "" for nothing: "game" or "battery". */
  ask: string;
  /** The model server's block. */
  server: ServerStatus;
  /** What the owner's server's check finds: its models, or why it could not tell. */
  check: { listed: string[]; reason: string };
}

/** No description, no description model in use. */
export const noDescription = (): DescriptionDTO => ({
  text: "",
  fields: [],
  model: "",
  prompt: 0,
  madeMs: 0,
  current: false,
  state: "no_model",
  reason: "",
});

const empty = (): DescribeData => ({
  descriptions: new Map(),
  ask: "",
  server: { rev: 0, kind: "app", address: "", keySet: false, program: "", listed: [], reason: "", models: [] },
  check: { listed: [], reason: "" },
});

/** Whether an address is on this computer, as Go checks it. */
const loopback = (address: string): boolean => /^(127\.0\.0\.1|localhost|\[::1\])(:\d+)?$/.test(address);

/** The descriptions and the model server of the fake. */
export function fakeDescribe(reject: (reason: string, values?: Record<string, string>) => Error) {
  const data: DescribeData = empty();
  const listeners = new Set<(files: number[], all: boolean) => void>();
  const changed = (files: number[], all = false): void => listeners.forEach((fn) => fn(files, all));
  const serverListeners = new Set<(st: ServerStatus) => void>();
  const spies = {
    describeNow: vi.fn(async (files: readonly number[], pastHolds: boolean): Promise<DescribeNow> => {
      await Promise.resolve();
      if (data.ask !== "" && !pastHolds) return { queued: 0, ask: data.ask };
      return { queued: files.length, ask: "" };
    }),
    onDescriptionsChanged: vi.fn((fn: (files: number[], all: boolean) => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
    server: vi.fn(async (): Promise<ServerStatus> => {
      await Promise.resolve();
      return data.server;
    }),
    setServer: vi.fn(async (address: string): Promise<ServerStatus> => {
      await Promise.resolve();
      const a = address.trim();
      if (a !== "" && !loopback(a)) throw reject("not_loopback", { address: a });
      data.server = { ...data.server, kind: a === "" ? "app" : "own", address: a, listed: [], reason: "" };
      return data.server;
    }),
    checkServer: vi.fn(async (): Promise<ServerStatus> => {
      await Promise.resolve();
      if (data.server.kind === "own") data.server = { ...data.server, ...data.check };
      return data.server;
    }),
    startServerAgain: vi.fn(async (): Promise<void> => {
      await Promise.resolve();
      data.server = { ...data.server, models: data.server.models.map((m) => ({ ...m, state: "stopped", reason: "" })) };
    }),
    setServerKey: vi.fn(async (key: string): Promise<ServerStatus> => {
      await Promise.resolve();
      data.server = { ...data.server, keySet: key.trim() !== "" };
      return data.server;
    }),
    stopServer: vi.fn(async (): Promise<ServerStatus> => {
      await Promise.resolve();
      const models = data.server.models.map((m) => ({
        ...m,
        state: "stopped" as const,
        pid: 0,
        stopped: "by_you" as const,
      }));
      data.server = { ...data.server, models };
      return data.server;
    }),
    startServer: vi.fn(async (): Promise<ServerStatus> => {
      await Promise.resolve();
      data.server = { ...data.server, models: data.server.models.map((m) => ({ ...m, state: "starting" as const })) };
      return data.server;
    }),
    onServerChanged: vi.fn((fn: (st: ServerStatus) => void): (() => void) => {
      serverListeners.add(fn);
      return () => serverListeners.delete(fn);
    }),
  };
  return {
    spies,
    data,
    changed,
    /** Sends server.changed with the block as the fake holds it. */
    serverChanged: (): void => serverListeners.forEach((fn) => fn(data.server)),
    of: (file: number): DescriptionDTO => data.descriptions.get(file) ?? noDescription(),
    reset: () => Object.assign(data, empty()),
  };
}

const STATES: readonly DescriptionState[] = [
  "none",
  "pending",
  "working",
  "held",
  "paused",
  "waiting",
  "failed",
  "done",
  "no_model",
];

/** The constants and pure helpers of the descriptions, as api/describe.ts has them. */
export const describeConstants = {
  DESCRIPTION_STATES: STATES,
  descriptionOf: (d: DescriptionDTO): Description => ({
    ...d,
    fields: d.fields ?? [],
    state: STATES.find((s) => s === d.state) ?? "none",
  }),
  REASON_NO_DESCRIPTION_MODEL: "no_description_model",
  REASON_NOT_LOOPBACK: "not_loopback",
  REASON_SERVER_ADDRESS: "server_address",
  REASON_SERVER_DOWN: "server_down",
  REASON_SERVER_STARTS: "server_starts",
  REASON_ENDED_TWICE: "ended_twice",
  REASON_NO_PROGRAM: "no_program",
};
