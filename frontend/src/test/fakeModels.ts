// The models in the fake API. The model manager (boards 9, 17, 45, 46):
// the catalogue with what is installed, kept in memory as a test sets it,
// answering the calls as the Go side does; models.changed and
// describe.progress are sent by the test. The models' work (WP11b): the
// governor's overrides and the card's reading (boards 6 and 7), the backlog
// per model, the models' names, the photo tagger's folder rules and the
// models on a file (board 48), how tags are scored (board 38) and the images
// for a tag (board 27).

import { vi } from "vitest";
import type {
  FaceScoring,
  BackgroundState,
  CaptionCalibration,
  CatalogueCheck,
  DescribeProgress,
  DownloadedLicence,
  FileRow,
  GPUReading,
  LicenceText,
  Model,
  ModelFilesLeft,
  ModelName,
  ModelOnFile,
  ModelProgress,
  ModelsChanged,
  ModelsMove,
  ModelsState,
  RoleMode,
  RoleRule,
  RoleRuleChange,
  TagMatches,
  TagScoringState,
  VideoDownload,
} from "../api";

/** Recognising by face with no face model and no tag switched on. */
export const noFaceScoring = (): FaceScoring => ({
  detector: "",
  recogniser: "",
  minFaces: 5,
  looked: 0,
  withFaces: 0,
  faces: 0,
  waiting: 0,
  due: 0,
  toRead: 0,
  suggestsAt: 1,
  tags: [],
});

/** What the models' part sends as background.state: the heavy hold and the override, with the run past the holds and the hold it runs past if given; the rest as it runs. */
export type HeavyState = Pick<BackgroundState, "light" | "heavy" | "heavyReason" | "override" | "untilMs"> &
  Partial<Pick<BackgroundState, "overrideHolds" | "overriddenReason">>;

/** What the fake answers, set by a test. */
export interface ModelsData {
  state: ModelsState;
  /** Licence texts by entry and part ("id/part"); one not in it is read from its address. */
  texts: Map<string, LicenceText>;
  downloaded: DownloadedLicence[];
  /** What a removal leaves to remove by hand. */
  left: string[];
  /** How "Check for new models" ends: off, as while the catalogue has no address, unless a test says otherwise. */
  check: CatalogueCheck;
  /** The files with answers, by tag type. */
  answered: Record<string, number>;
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
  calibration: CaptionCalibration;
  /** The ffmpeg the app downloads for the videos (board 255). */
  video: VideoDownload;
  /** The images found for each tag; a tag missing refuses with this reason. */
  matches: Map<number, TagMatches>;
  /** Why "Find images" refuses a tag that has no matches set. */
  refuseFind: string;
}

const MB = 1024 * 1024;
const MINUTE = 60_000;

/** The models' names a test sees first. */
const NAMES: readonly [string, string][] = [
  ["siglip2-so400m", "SigLIP 2 so400m/16, 384 px"],
  ["pixai-v0.9", "PixAI tagger v0.9"],
  ["joytag", "JoyTag"],
];

/** A catalogue entry as the Go side sends it, with what a test does not give. */
export const modelOf = (m: Partial<Model> & Pick<Model, "id">): Model => ({
  kind: "model",
  name: m.id,
  shortName: "",
  roles: ["tagger:image"],
  default: false,
  supported: true,
  served: false,
  sizeBytes: 1300 * MB,
  vramMb: 4096,
  licences: [
    {
      part: "model",
      spdx: "Apache-2.0",
      summary: "models.licence.apache2",
      cardUrl: "https://example.org/card",
      source: "org/model at 0123456",
      licenceUrl: "https://www.apache.org/licenses/LICENSE-2.0",
      note: "",
      from: "",
    },
  ],
  about: `${m.name ?? m.id}, as the catalogue describes it.`,
  homepage: "https://example.org/card",
  manual: "Both files are from the model's own repository.",
  folder: `D:\\Apps\\reflib\\models\\models\\${m.id}`,
  files: [
    {
      name: "model.onnx",
      size: 1290 * MB,
      url: `https://huggingface.co/${m.id}/model.onnx`,
      sha256: "a".repeat(64),
      found: "missing",
    },
    {
      name: "selected_tags.csv",
      size: 300_000,
      url: `https://huggingface.co/${m.id}/tags.csv`,
      sha256: "b".repeat(64),
      found: "missing",
    },
  ],
  inPlace: "none",
  inTheWay: "",
  licenceKey: `key-${m.id}`,
  accepted: false,
  state: "",
  detail: "",
  done: 0,
  total: m.sizeBytes ?? 1300 * MB,
  active: [],
  pending: [],
  verified: "downloaded",
  unverified: "",
  ...m,
});

/** The GPU pack as the catalogue offers it: three parts under three licences. */
export const packOf = (m: Partial<Model> = {}): Model =>
  modelOf({
    id: "gpu-pack",
    kind: "runtime",
    name: "GPU runtime pack",
    roles: ["runtime"],
    sizeBytes: 1900 * MB,
    vramMb: 0,
    licences: [
      {
        part: "onnxruntime",
        spdx: "MIT",
        summary: "models.licence.mit",
        cardUrl: "https://example.org/ort",
        source: "NuGet",
        licenceUrl: "https://spdx.org/licenses/MIT.html",
        note: "",
        from: "",
      },
      {
        part: "cuda",
        spdx: "LicenseRef-NVIDIA-CUDA-EULA",
        summary: "models.licence.nvidiaCuda",
        cardUrl: "https://example.org/cuda",
        source: "NVIDIA",
        licenceUrl: "https://docs.nvidia.com/cuda/eula/index.html",
        note: "",
        from: "",
      },
      {
        part: "cudnn",
        spdx: "LicenseRef-NVIDIA-cuDNN-SLA",
        summary: "models.licence.nvidiaCudnn",
        cardUrl: "https://example.org/cudnn",
        source: "NVIDIA",
        licenceUrl: "https://docs.nvidia.com/deeplearning/cudnn/sla/",
        note: "",
        from: "",
      },
    ],
    ...m,
  });

/** The screen with these entries, a usable folder and a usable card. */
export const modelsStateOf = (models: Model[]): ModelsState => ({
  folder: { path: "D:\\Apps\\reflib\\models", default: true, state: "", freeBytes: 212 * 1024 * MB },
  features: { on: true, reason: "", card: "NVIDIA GeForce RTX 3080 Ti", driver: "581.29", vcMissing: [] },
  catalogueVersion: 1,
  updates: { on: false, url: "", custom: false, checkedMs: 0 },
  models,
});

const empty = (): ModelsData => ({
  state: modelsStateOf([]),
  texts: new Map(),
  downloaded: [],
  left: [],
  check: { status: "off", reason: "", detail: "", fetched: false, version: 1, checkedMs: 0 },
  answered: {},
  gpu: { readable: true, source: "nvml", othersPct: 34, othersEncPct: 0, memFreeMb: 2150, memTotalMb: 12288 },
  running: ["blender.exe", "Photoshop.exe", "chrome.exe"],
  names: new Map(NAMES),
  rules: [],
  paths: new Map(),
  change: { due: 0, dropped: 0 },
  onFile: new Map(),
  scoring: { embedder: "", minExamples: 5, tags: [], faces: noFaceScoring() },
  video: {
    id: "ffmpeg",
    name: "ffmpeg 8.1.3 for videos",
    version: "8.1.3",
    sizeBytes: 78 * 1024 * 1024,
    diskBytes: 161 * 1024 * 1024,
    licenceKey: "key-ffmpeg",
    page: "https://github.com/FFmpeg-Builds/FFmpeg-Builds",
    dir: "J:\\Models\\ffmpeg\\8.1.3",
    state: "",
    detail: "",
    done: 0,
    total: 78 * 1024 * 1024,
    update: null,
  },
  calibration: { using: "", answers: 0, needed: 50, fittedOn: 0, fittedMs: 0 },
  matches: new Map(),
  refuseFind: "tag_not_described",
});

type Reject = (code: string, reason: string) => Error;

/** The model calls, each a spy, over data a test sets; an override is sent as background.state through sendHeavy. */
export function fakeModels(act: () => Promise<void>, reject: Reject, sendHeavy: (state: HeavyState) => void) {
  const data = empty();
  const changes = new Set<(e: ModelsChanged) => void>();
  const progresses = new Set<(p: ModelProgress[]) => void>();
  const work = modelWork(data, reject, sendHeavy);
  const set = (id: string, change: Partial<Model>): void => {
    data.state = { ...data.state, models: data.state.models.map((m) => (m.id === id ? { ...m, ...change } : m)) };
  };
  /** As Go's queue: a download waits while another runs. */
  const queued = (): string => (data.state.models.some((m) => m.state === "downloading") ? "queued" : "downloading");
  const each = (change: (m: Model) => Partial<Model>): void => {
    data.state = { ...data.state, models: data.state.models.map((m) => ({ ...m, ...change(m) })) };
  };
  const spies = {
    models: vi.fn(async (): Promise<ModelsState> => structuredClone(data.state)),
    licenceText: vi.fn(async (id: string, part: string): Promise<LicenceText> => {
      return data.texts.get(`${id}/${part}`) ?? { text: "", url: `https://example.org/${part}` };
    }),
    downloadModel: vi.fn(async (id: string, key: string): Promise<void> => {
      await act();
      if (key !== `key-${id}`) throw reject("invalid", "licence_not_accepted");
      set(id, { state: queued(), accepted: true, done: 0 });
    }),
    pauseModel: vi.fn(async (id: string): Promise<void> => {
      await act();
      set(id, { state: "paused", detail: "" });
    }),
    resumeModel: vi.fn(async (id: string): Promise<void> => {
      await act();
      set(id, { state: queued(), detail: "" });
    }),
    retryModel: vi.fn(async (id: string): Promise<void> => {
      await act();
      set(id, { state: "downloading", detail: "" });
    }),
    removeModel: vi.fn(async (id: string): Promise<ModelFilesLeft> => {
      await act();
      set(id, { state: "", accepted: false, done: 0 });
      return { left: [...data.left], trashed: data.left.length > 0 ? 0 : 3 };
    }),
    videoPack: vi.fn(async (): Promise<VideoDownload> => ({ ...data.video })),
    cancelVideoPack: vi.fn(async (): Promise<void> => {
      await act();
      const { update } = data.video;
      data.video = update
        ? { ...data.video, update: { ...update, state: "", detail: "", done: 0 } }
        : { ...data.video, state: "", detail: "", done: 0 };
    }),
    selectModel: vi.fn(async (role: string, id: string): Promise<void> => {
      await act();
      const embedder = role.startsWith("embedder:") && data.state.models.some((m) => m.active.includes(role));
      each((m) =>
        embedder
          ? { pending: m.id === id ? [...m.pending, role] : m.pending.filter((r) => r !== role) }
          : { active: m.id === id ? [...m.active, role] : m.active.filter((r) => r !== role) },
      );
    }),
    cancelSwitch: vi.fn(async (role: string): Promise<void> => {
      await act();
      each((m) => ({ pending: m.pending.filter((r) => r !== role) }));
    }),
    checkModelsMove: vi.fn(async (_path: string): Promise<void> => act()),
    moveModelsFolder: vi.fn(async (path: string): Promise<ModelsMove> => {
      await act();
      data.state = { ...data.state, folder: { ...data.state.folder, path, default: false } };
      return { path, left: [...data.left], trashed: data.left.length > 0 ? 0 : 2 };
    }),
    revealModelsFolder: vi.fn(async (): Promise<void> => act()),
    showModelFiles: vi.fn(async (_id: string): Promise<void> => act()),
    checkForModels: vi.fn(async (): Promise<CatalogueCheck> => {
      await act();
      return { ...data.check };
    }),
    downloadedLicences: vi.fn(async (): Promise<DownloadedLicence[]> => [...data.downloaded]),
    answeredFiles: vi.fn(async (): Promise<Record<string, number>> => ({ ...data.answered })),
    captionCalibration: vi.fn(async (): Promise<CaptionCalibration> => ({ ...data.calibration })),
    onModelsChanged: vi.fn((fn: (e: ModelsChanged) => void): (() => void) => {
      changes.add(fn);
      return () => changes.delete(fn);
    }),
    onModelProgress: vi.fn((fn: (p: ModelProgress[]) => void): (() => void) => {
      progresses.add(fn);
      return () => progresses.delete(fn);
    }),
    ...work.spies,
  };
  const reset = (): void => {
    Object.assign(data, empty());
    changes.clear();
    progresses.clear();
    work.clear();
  };
  return {
    spies,
    data,
    reset,
    /** Sends describe.progress to whoever listens through onDescribeProgress. */
    sendDescribe: work.sendDescribe,
    changed: (e: ModelsChanged): void => changes.forEach((fn) => fn(e)),
    progress: (p: ModelProgress[]): void => progresses.forEach((fn) => fn(p)),
  };
}

/** The calls of the models' work (WP11b), each a spy, over the same data. */
function modelWork(data: ModelsData, reject: Reject, sendHeavy: (state: HeavyState) => void) {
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
    modelNames: vi.fn(
      async (): Promise<Map<string, ModelName>> =>
        new Map([...data.names].map(([id, name]) => [id, { name, short: name }])),
    ),
    roleRules: vi.fn(async (): Promise<RoleRule[]> => [...data.rules]),
    setRoleRule: vi.fn(async (dirs: readonly number[], role: string, mode: RoleMode) => setRule(dirs, role, mode)),
    fileModels: vi.fn(async (file: number): Promise<ModelOnFile[]> => [...(data.onFile.get(file) ?? [])]),
    tagScoring: vi.fn(async (): Promise<TagScoringState> => ({ ...data.scoring })),
    findImages: vi.fn(async (tag: number): Promise<TagMatches> => {
      const found = data.matches.get(tag);
      if (!found) throw reject("invalid", data.refuseFind);
      return found;
    }),
  };
  return {
    spies,
    sendDescribe: (now: DescribeProgress): void => describe.forEach((fn) => fn(now)),
    clear: (): void => describe.clear(),
  };
}
/** Images found for a tag, from rows of the fake disk, each with its score. */
export const matchesOf = (
  files: readonly FileRow[],
  similarity: readonly number[],
  from = "description",
  embedded = 412,
  images = 412,
): TagMatches => ({ files, similarity, from, faces: [], embedded, images, looking: 0 });
