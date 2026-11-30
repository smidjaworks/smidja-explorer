// The model manager of the fake API (boards 9, 17, 45, 46): the catalogue
// with what is installed, kept in memory as a test sets it, answering the
// calls as the Go side does; models.changed and describe.progress are sent
// by the test.

import { vi } from "vitest";
import type {
  CatalogueCheck,
  DownloadedLicence,
  LicenceText,
  Model,
  ModelFilesLeft,
  ModelProgress,
  ModelsChanged,
  ModelsMove,
  ModelsState,
} from "../api";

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
}

const MB = 1024 * 1024;

/** A catalogue entry as the Go side sends it, with what a test does not give. */
export const modelOf = (m: Partial<Model> & Pick<Model, "id">): Model => ({
  kind: "model",
  name: m.id,
  roles: ["tagger:image"],
  default: false,
  supported: true,
  sizeBytes: 1300 * MB,
  vramMb: 4096,
  licences: [
    {
      part: "model",
      spdx: "Apache-2.0",
      summary: "models.licence.apache2",
      cardUrl: "https://example.org/card",
      source: "org/model at 0123456",
      note: "",
    },
  ],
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
        note: "",
      },
      {
        part: "cuda",
        spdx: "LicenseRef-NVIDIA-CUDA-EULA",
        summary: "models.licence.nvidiaCuda",
        cardUrl: "https://example.org/cuda",
        source: "NVIDIA",
        note: "",
      },
      {
        part: "cudnn",
        spdx: "LicenseRef-NVIDIA-cuDNN-SLA",
        summary: "models.licence.nvidiaCudnn",
        cardUrl: "https://example.org/cudnn",
        source: "NVIDIA",
        note: "",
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
});

type Reject = (code: string, reason: string) => Error;

/** The model calls, each a spy, over data a test sets. */
export function fakeModels(act: () => Promise<void>, reject: Reject) {
  const data = empty();
  const changes = new Set<(e: ModelsChanged) => void>();
  const progresses = new Set<(p: ModelProgress[]) => void>();
  const set = (id: string, change: Partial<Model>): void => {
    data.state = { ...data.state, models: data.state.models.map((m) => (m.id === id ? { ...m, ...change } : m)) };
  };
  /** As Go's queue: a download waits while another runs. */
  const queued = (): string =>
    data.state.models.some((m) => m.state === "downloading") ? "queued" : "downloading";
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
    moveModelsFolder: vi.fn(async (path: string): Promise<ModelsMove> => {
      await act();
      data.state = { ...data.state, folder: { ...data.state.folder, path, default: false } };
      return { path, left: [...data.left], trashed: data.left.length > 0 ? 0 : 2 };
    }),
    revealModelsFolder: vi.fn(async (): Promise<void> => act()),
    checkForModels: vi.fn(async (): Promise<CatalogueCheck> => {
      await act();
      return { ...data.check };
    }),
    downloadedLicences: vi.fn(async (): Promise<DownloadedLicence[]> => [...data.downloaded]),
    answeredFiles: vi.fn(async (): Promise<Record<string, number>> => ({ ...data.answered })),
    onModelsChanged: vi.fn((fn: (e: ModelsChanged) => void): (() => void) => {
      changes.add(fn);
      return () => changes.delete(fn);
    }),
    onModelProgress: vi.fn((fn: (p: ModelProgress[]) => void): (() => void) => {
      progresses.add(fn);
      return () => progresses.delete(fn);
    }),
  };
  const reset = (): void => {
    Object.assign(data, empty());
    changes.clear();
    progresses.clear();
  };
  return {
    spies,
    data,
    reset,
    changed: (e: ModelsChanged): void => changes.forEach((fn) => fn(e)),
    progress: (p: ModelProgress[]): void => progresses.forEach((fn) => fn(p)),
  };
}
