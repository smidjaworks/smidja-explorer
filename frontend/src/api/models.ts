// The UI's calls to Go: the models and the GPU pack (boards 9, 17, 45, 46; ADR 0014, 0047).
// Only the files of this folder talk to Go (ADR 0019).

import { DescribeProgress as DescribeProgressEvent, ModelsChanged as ModelsChangedEvent } from "../../bindings/events";
import type {
  CaptionCalibration,
  CatalogueCheck,
  CatalogueUpdates,
  DownloadedLicence,
  Features as FeaturesDTO,
  Licence as LicenceDTO,
  LicenceText,
  Model as ModelDTO,
  ModelFile,
  ModelProgress,
  ModelsFolder,
  ModelsChanged,
  VideoDownload,
} from "../../bindings/reflib/internal/api/models";
import * as TagService from "../../bindings/reflib/internal/app/tagservice";
import * as ModelService from "../../bindings/reflib/internal/app/feature/modelmanager/service";
import { on } from "./internal";

export type {
  CaptionCalibration,
  CatalogueCheck,
  CatalogueUpdates,
  DownloadedLicence,
  LicenceDTO,
  LicenceText,
  ModelFile,
  ModelProgress,
  ModelsChanged,
  ModelsFolder,
  VideoDownload,
};
/** Whether the model features can run here, and why not. */
export interface Features extends Omit<FeaturesDTO, "vcMissing"> {
  vcMissing: string[];
}
/** A catalogue entry, or an installed model the catalogue no longer lists, with its state. */
export interface Model extends Omit<ModelDTO, "roles" | "licences" | "active" | "pending" | "files"> {
  roles: string[];
  licences: LicenceDTO[];
  /** Its downloads, for getting them by hand; each with what is in its place, by size, while it is not installed. */
  files: ModelFile[];
  /** The roles it holds, and those it is switched to once it has read every file. */
  active: string[];
  pending: string[];
}
/** The model manager's screen: the folder, the features and the catalogue with what is installed. */
export interface ModelsState {
  folder: ModelsFolder;
  features: Features;
  catalogueVersion: number;
  /** Where new models come from: nowhere until the project's repository is published. */
  updates: CatalogueUpdates;
  models: Model[];
}
/** How a move of the models folder or a removal ended: the old files sent to the bin, and those left. */
export interface ModelFilesLeft {
  left: string[];
  trashed: number;
}
/** A move of the models folder: where they are now, and what stayed behind. */
export interface ModelsMove extends ModelFilesLeft {
  path: string;
}

const modelOf = (m: ModelDTO): Model => ({
  ...m,
  roles: m.roles ?? [],
  licences: m.licences ?? [],
  files: m.files ?? [],
  active: m.active ?? [],
  pending: m.pending ?? [],
});

/** The model manager's screen. */
export async function models(): Promise<ModelsState> {
  const st = await ModelService.Models();
  return {
    ...st,
    features: { ...st.features, vcMissing: st.features.vcMissing ?? [] },
    models: (st.models ?? []).map(modelOf),
  };
}
/** The full text of one part of an entry's licences, or where to read it before the download. */
export const licenceText = (id: string, part: string): Promise<LicenceText> => ModelService.LicenceText(id, part);
/** Accepts the entry's licences, by the key shown with them, and starts its download. */
export const downloadModel = (id: string, licenceKey: string): Promise<void> => ModelService.Download(id, licenceKey);
/** Pauses a download, keeping what came. */
export const pauseModel = (id: string): Promise<void> => ModelService.Pause(id);
/** Goes on with a paused download. */
export const resumeModel = (id: string): Promise<void> => ModelService.Resume(id);
/** "Try again" or "Download again". */
export const retryModel = (id: string): Promise<void> => ModelService.Retry(id);
/** Takes a model or the pack out of the app: its files to the recycle bin, or listed when deleting is off. */
export const removeModel = (id: string): Promise<ModelFilesLeft> =>
  ModelService.Remove(id).then((r) => ({ trashed: r.trashed, left: r.left ?? [] }));
/** The ffmpeg the app downloads for the videos, offered or installed; downloadModel, resumeModel, retryModel and removeModel take its ID. */
export const videoPack = (): Promise<VideoDownload> => ModelService.VideoPack();
/** Gives up its download; nothing that came of it is kept. */
export const cancelVideoPack = (): Promise<void> => ModelService.CancelVideoPack();
/** Puts a ready model in a role; an embedder becomes active once it has read every file. */
export const selectModel = (role: string, id: string): Promise<void> => ModelService.Select(role, id);
/** Gives up a role's switch to its pending model: the active one stays. */
export const cancelSwitch = (role: string): Promise<void> => ModelService.CancelSwitch(role);
/** Refuses a folder the models cannot move to, before the move is asked about (board 160). */
export const checkModelsMove = (path: string): Promise<void> => ModelService.CheckMove(path);
/** A move of the models stopped on a file that could not be copied; the app's log says why. */
export const REASON_MODELS_MOVE_FAILED = "models_move_failed";
/** Makes path the models folder, taking the models along. */
export const moveModelsFolder = (path: string): Promise<ModelsMove> =>
  ModelService.MoveFolder(path).then((r) => ({ path: r.path, trashed: r.trashed, left: r.left ?? [] }));
/** Shows the models folder in Explorer. */
export const revealModelsFolder = (): Promise<void> => ModelService.RevealFolder();
/** Opens in Explorer the folder an entry's files go in by hand, made first when it is not there. */
export const showModelFiles = (id: string): Promise<void> => ModelService.ShowModelFiles(id);
/** "Check for new models": looks for a newer catalogue, off while it has no address; nothing downloads. */
export const checkForModels = (): Promise<CatalogueCheck> => ModelService.CheckForModels();
/** About › Licences' rows of what was downloaded, read from the models folder. */
export const downloadedLicences = (): Promise<DownloadedLicence[]> =>
  ModelService.DownloadedLicences().then((l) => l ?? []);
/** The files whose tags the owner confirmed or rejected, by tag type: what the comparison of taggers needs. */
export const answeredFiles = (): Promise<Record<string, number>> =>
  TagService.AnsweredFiles().then((c) => {
    const out: Record<string, number> = {};
    for (const [type, n] of Object.entries(c ?? {})) if (n !== undefined) out[type] = n;
    return out;
  });
/** What the tags from descriptions are scored by (board 134): your answers, the model's own scale, or the similarity. */
export const captionCalibration = (): Promise<CaptionCalibration> => TagService.CaptionCalibration();
/** Calls back on every models.changed event. Returns the function that stops it. */
export const onModelsChanged = (fn: (e: ModelsChanged) => void): (() => void) => on(ModelsChangedEvent, fn);
/** Calls back with how far each model in a role has read the library (describe.progress). Returns the function that stops it. */
export const onModelProgress = (fn: (models: ModelProgress[]) => void): (() => void) =>
  on(DescribeProgressEvent, (d) => fn(d.models ?? []));
