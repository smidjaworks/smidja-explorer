// The descriptions and the model server of the fake API (ADR 0008, 0059;
// boards 83, 84, 85): each file's description as a test sets it, what
// Describe now answers, the server's block, and descriptions.changed sent
// as the Go side does; the Descriptions tab's rows and counts, the asks and
// the whole-library switch (boards 96, 97).

import { vi } from "vitest";
import type {
  DescribeAsk,
  DescribeAsked,
  DescribeLibrary,
  DescribePlan,
  DescribeScope,
  DescribeNow,
  Description,
  DescriptionCounts,
  DescriptionDTO,
  DescriptionGroup,
  DescriptionGroupPage,
  DescriptionQuery,
  DescriptionRow,
  DescriptionState,
  DescriptionTags,
  ServerStatus,
  TagLike,
} from "../api";
import * as descriptionsApi from "../api/descriptions";
import { rejection } from "./rejection";

/** What the fake answers, set by a test. */
export interface DescribeData {
  /** Each file's description; a file not in it has none, with no description model in use. */
  descriptions: Map<number, DescriptionDTO>;
  /** What Describe now asks first, "" for nothing: "game" or "battery". */
  ask: string;
  /** The Descriptions tab's rows, as every query finds them (the fake filters only by Show). */
  rows: DescriptionRow[];
  /** The tab's counts. */
  counts: DescriptionCounts;
  /** What Plan answers. */
  plan: DescribePlan;
  /** The asks. */
  asks: DescribeAsk[];
  /** The whole-library switch. */
  library: DescribeLibrary;
  /** The model server's block. */
  server: ServerStatus;
  /** What the owner's server's check finds: its models, or why it could not tell. */
  check: { listed: string[]; reason: string };
  /** Tags like this sentence, whatever the sentence (board 111). */
  likeTags: TagLike[];
  /** The tags each file's description suggests (board 111). */
  suggestedTags: Map<number, DescriptionTags>;
  /** The description groups (board 241), each with its files; null refuses them as without the text model. */
  groups: { group: DescriptionGroup; files: number[] }[] | null;
  /** Their likeness, as Tighter and Looser leave it. */
  groupsTau: number;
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
  edited: false,
  earlier: { text: "", fields: [], model: "", prompt: 0, madeMs: 0, current: false },
});

const noCounts = (): DescriptionCounts => ({
  images: 0,
  described: 0,
  earlier: 0,
  failed: 0,
  none: 0,
  edited: 0,
  models: [],
  model: "",
  meaning: false,
});

const empty = (): DescribeData => ({
  descriptions: new Map(),
  ask: "",
  rows: [],
  counts: noCounts(),
  plan: { pictures: 0, described: 0, seconds: 0, name: "" },
  asks: [],
  library: { on: false, described: 0, images: 0, seconds: 0, reason: "" },
  server: { rev: 0, kind: "app", address: "", keySet: false, program: "", listed: [], reason: "", models: [] },
  check: { listed: [], reason: "" },
  likeTags: [],
  suggestedTags: new Map(),
  groups: [],
  groupsTau: 0.8,
});

/** The description groups' calls (board 241). */
function groupSpies(data: DescribeData) {
  const page = (offset: number, limit: number): DescriptionGroupPage => {
    const all = data.groups ?? [];
    return {
      groups: all.slice(offset, offset + limit).map((g) => g.group),
      total: all.length,
      files: all.reduce((n, g) => n + g.files.length, 0),
      tau: data.groupsTau,
      minTau: 0.4,
      maxTau: 0.99,
    };
  };
  const move = (by: number) => async (): Promise<number> => {
    await Promise.resolve();
    data.groupsTau = Math.round((data.groupsTau + by) * 100) / 100;
    return data.groupsTau;
  };
  return {
    descriptionGroups: vi.fn(async (_order: string, offset: number, limit: number): Promise<DescriptionGroupPage> => {
      await Promise.resolve();
      if (data.groups === null) throw rejection("unavailable", "no_text_model");
      return page(offset, limit);
    }),
    descriptionGroupsTighter: vi.fn(move(0.03)),
    descriptionGroupsLooser: vi.fn(move(-0.03)),
    onDescriptionGroupsChanged: vi.fn(
      (_fn: () => void): (() => void) =>
        () =>
          undefined,
    ),
  };
}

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
    ...tabSpies(data, changed),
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

/** The Descriptions tab's calls and the asks' (boards 96, 97). */
function tabSpies(data: DescribeData, changed: (files: number[]) => void) {
  const inGroup = (q: DescriptionQuery, file: number): boolean =>
    q.group === 0 || (data.groups ?? []).some((g) => g.group.id === q.group && g.files.includes(file));
  const rowsOf = (q: DescriptionQuery): DescriptionRow[] =>
    data.rows.filter(
      (r) => r.state === (q.state || "described") && r.text.includes(q.meaning ? "" : q.text) && inGroup(q, r.file),
    );
  return {
    ...groupSpies(data),
    descriptionList: vi.fn(async (q: DescriptionQuery, offset: number, limit: number) => {
      await Promise.resolve();
      const all = rowsOf(q);
      return { rows: all.slice(offset, offset + limit), total: all.length };
    }),
    descriptionFiles: vi.fn(async (q: DescriptionQuery): Promise<number[]> => {
      await Promise.resolve();
      return rowsOf(q).map((r) => r.file);
    }),
    descriptionRowsOf: vi.fn(async (_q: DescriptionQuery, files: readonly number[]): Promise<DescriptionRow[]> => {
      await Promise.resolve();
      return files.flatMap((file) => data.rows.find((r) => r.file === file) ?? []);
    }),
    descriptionCounts: vi.fn(async (): Promise<DescriptionCounts> => {
      await Promise.resolve();
      return data.counts;
    }),
    readDescription: vi.fn(async (file: number): Promise<Description> => {
      await Promise.resolve();
      return describeConstants.descriptionOf(data.descriptions.get(file) ?? noDescription());
    }),
    editDescription: vi.fn(async (file: number, text: string): Promise<void> => {
      await Promise.resolve();
      const was = data.descriptions.get(file) ?? noDescription();
      const earlier = { ...was, fields: was.fields ?? [] };
      data.descriptions.set(file, { ...was, text, edited: true, earlier, madeMs: Date.now() });
      changed([file]);
    }),
    likeTags: vi.fn(async (_sentence: string): Promise<TagLike[]> => {
      await Promise.resolve();
      return data.likeTags;
    }),
    suggestedTags: vi.fn(async (file: number): Promise<DescriptionTags> => {
      await Promise.resolve();
      return data.suggestedTags.get(file) ?? { tags: [], marks: [] };
    }),
    removeDescription: vi.fn(async (file: number): Promise<void> => {
      await Promise.resolve();
      const was = data.descriptions.get(file);
      if (was?.edited) data.descriptions.set(file, { ...was, ...was.earlier, edited: false });
      changed([file]);
    }),
    describePlan: vi.fn(async (_scope: DescribeScope): Promise<DescribePlan> => {
      await Promise.resolve();
      return data.plan;
    }),
    describeAsk: vi.fn(async (scope: DescribeScope): Promise<DescribeAsked> => {
      await Promise.resolve();
      if (data.ask !== "" && !scope.pastHolds && scope.kind === "files")
        return { id: 0, queued: 0, already: 0, name: "", ask: data.ask };
      const queued = scope.again ? data.plan.pictures : data.plan.pictures - data.plan.described;
      return { id: 1, queued, already: data.plan.described, name: data.plan.name, ask: "" };
    }),
    describeAsks: vi.fn(async (): Promise<DescribeAsk[]> => {
      await Promise.resolve();
      return data.asks;
    }),
    cancelAsk: vi.fn(async (id: number): Promise<void> => {
      await Promise.resolve();
      data.asks = data.asks.filter((a) => a.id !== id);
    }),
    describeLibrary: vi.fn(async (): Promise<DescribeLibrary> => {
      await Promise.resolve();
      return data.library;
    }),
    setDescribeLibrary: vi.fn(async (on: boolean): Promise<void> => {
      await Promise.resolve();
      data.library = { ...data.library, on };
    }),
  };
}

/** The pure helpers of api/descriptions.ts, as they are. */
export const descriptionsConstants = {
  scopeOf: descriptionsApi.scopeOf,
  descriptionPageOf: (p: { rows: DescriptionRow[] | null; total: number }) => ({ rows: p.rows ?? [], total: p.total }),
};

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
  "not_asked",
];

/** The constants and pure helpers of the descriptions, as api/describe.ts has them. */
export const describeConstants = {
  descriptionOf: (d: DescriptionDTO): Description => ({
    ...d,
    fields: d.fields ?? [],
    state: STATES.find((s) => s === d.state) ?? "none",
    earlier: { ...d.earlier, fields: d.earlier.fields ?? [] },
  }),
};
