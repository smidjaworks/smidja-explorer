// The fake's part of phase 4's screens (WP11b): the governor's overrides
// and the card's reading (boards 6 and 7), the backlog per model, the
// models' names, the photo tagger's folder rules and the models on a file
// (board 48), how tags are scored (board 38) and the images for a tag
// (board 27). A test steers it through the controls of fakeApi.

import { vi } from "vitest";
import type {
  BackgroundState,
  DescribeProgress,
  FileRow,
  GPUReading,
  ModelOnFile,
  RoleMode,
  RoleRule,
  RoleRuleChange,
  TagMatches,
  TagScoringState,
} from "../api";
import type { ApiError } from "../apiError";

/** What the models' part sends as background.state: the heavy hold and the override; the rest as it runs. */
export type HeavyState = Pick<BackgroundState, "light" | "heavy" | "heavyReason" | "override" | "untilMs">;

/** The data a test sets. */
export interface ModelData {
  /** What GPU() answers. */
  gpu: GPUReading;
  /** What RunningPrograms() answers. */
  running: string[];
  /** The models' names by ID. */
  names: Map<string, string>;
  /** The folders' rules, by folder. */
  rules: RoleRule[];
  /** The paths of folders a rule can be set on, by ID. */
  paths: Map<number, string>;
  /** What a change of rules answers. */
  change: RoleRuleChange;
  /** The models of each file. */
  onFile: Map<number, ModelOnFile[]>;
  /** How tags are scored. */
  scoring: TagScoringState;
  /** The images found for each tag; a tag missing refuses with this reason. */
  matches: Map<number, TagMatches>;
  /** Why "Find images" refuses a tag that has no matches set. */
  refuseFind: string;
}

const MINUTE = 60_000;

/** A refusal as the Go side sends it. */
function refusal(reason: string): Error {
  const cause: ApiError = { code: "invalid", reason, message: `fake ${reason}` };
  return new Error(cause.message, { cause });
}

/** The models' names a test sees first. */
const NAMES: readonly [string, string][] = [
  ["siglip2-so400m", "SigLIP 2 so400m/16, 384 px"],
  ["pixai-v0.9", "PixAI tagger v0.9"],
  ["joytag", "JoyTag"],
];

function initial(): ModelData {
  return {
    gpu: { readable: true, source: "nvml", othersPct: 34, othersEncPct: 0, memFreeMb: 2150, memTotalMb: 12288 },
    running: ["blender.exe", "Photoshop.exe", "chrome.exe"],
    names: new Map(NAMES),
    rules: [],
    paths: new Map(),
    change: { due: 0, dropped: 0 },
    onFile: new Map(),
    scoring: { embedder: "", minExamples: 5, tags: [] },
    matches: new Map(),
    refuseFind: "tag_not_described",
  };
}

/** The part: its spies, the data the tests set, and the events it sends. */
export function fakeModels(sendHeavy: (state: HeavyState) => void) {
  let data = initial();
  const describe = new Set<(now: DescribeProgress) => void>();
  const idle: HeavyState = { light: "run", heavy: "run", heavyReason: "", override: "", untilMs: 0 };
  /** Sets the rule of folders as the Go side does: "" takes it off. */
  const setRule = (dirs: readonly number[], role: string, mode: RoleMode): RoleRuleChange => {
    const rest = data.rules.filter((r) => !(dirs.includes(r.dir) && r.role === role));
    const added = mode === "" ? [] : dirs.map((dir) => ({ dir, path: data.paths.get(dir) ?? "", role, mode }));
    data.rules = [...rest, ...added];
    return data.change;
  };
  const spies = {
    runNow: vi.fn(async (minutes = 120): Promise<void> =>
      sendHeavy({ ...idle, override: "run_now", untilMs: Date.now() + minutes * MINUTE }),
    ),
    endRunNow: vi.fn(async (): Promise<void> => sendHeavy(idle)),
    pauseFor: vi.fn(async (minutes = 60): Promise<void> =>
      sendHeavy({
        ...idle,
        light: "paused",
        heavy: "paused",
        override: "pause",
        untilMs: Date.now() + minutes * MINUTE,
      }),
    ),
    endPause: vi.fn(async (): Promise<void> => sendHeavy(idle)),
    gpuReading: vi.fn(async (): Promise<GPUReading> => ({ ...data.gpu })),
    runningPrograms: vi.fn(async (): Promise<string[]> => [...data.running]),
    describeProgress: vi.fn(async (): Promise<DescribeProgress> => ({ rev: 0, paused: false, models: [] })),
    onDescribeProgress: vi.fn((fn: (now: DescribeProgress) => void): (() => void) => {
      describe.add(fn);
      return () => describe.delete(fn);
    }),
    modelNames: vi.fn(async (): Promise<Map<string, string>> => new Map(data.names)),
    roleRules: vi.fn(async (): Promise<RoleRule[]> => [...data.rules]),
    setRoleRule: vi.fn(async (dirs: readonly number[], role: string, mode: RoleMode) => setRule(dirs, role, mode)),
    fileModels: vi.fn(async (file: number): Promise<ModelOnFile[]> => [...(data.onFile.get(file) ?? [])]),
    tagScoring: vi.fn(async (): Promise<TagScoringState> => ({ ...data.scoring })),
    findImages: vi.fn(async (tag: number): Promise<TagMatches> => {
      const found = data.matches.get(tag);
      if (!found) throw refusal(data.refuseFind);
      return found;
    }),
  };
  return {
    spies,
    data: (): ModelData => data,
    /** Sends describe.progress to whoever listens. */
    sendDescribe: (now: DescribeProgress): void => describe.forEach((fn) => fn(now)),
    reset: (): void => {
      data = initial();
      describe.clear();
    },
  };
}

/** Images found for a tag, from rows of the fake disk, each with its score. */
export const matchesOf = (
  files: readonly FileRow[],
  similarity: readonly number[],
  from = "description",
  embedded = 412,
  images = 412,
): TagMatches => ({ files, similarity, from, embedded, images });
