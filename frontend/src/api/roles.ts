// The UI's calls to Go: phase 4 screens, part 2 (WP11b).
// Only the files of this folder talk to Go (ADR 0019).

import { DescribeProgress as DescribeProgressEvent } from "../../bindings/events";
import type {
  FaceBox,
  DescribeProgress as DescribeProgressDTO,
  FileRow,
  GPUReading,
  ModelOnFile,
  ModelProgress,
  RoleRule as RoleRuleDTO,
  RoleRuleChange,
  TagMatches as TagMatchesDTO,
  FaceScoring as FaceScoringDTO,
  TagFaceScoring as TagFaceScoringDTO,
  TagScoring,
  TagScoringState as TagScoringStateDTO,
} from "../../bindings/reflib/internal/api/models";
import * as JobService from "../../bindings/reflib/internal/app/jobservice";
import * as RoleService from "../../bindings/reflib/internal/app/roleservice";
import * as TagService from "../../bindings/reflib/internal/app/tagservice";
import * as ModelService from "../../bindings/reflib/internal/app/feature/modelmanager/service";
import { on } from "./internal";
import type { Stoppable } from "./core";

// The governor's overrides and its readings (boards 6 and 7), the backlog per model, the photo tagger's
// folder rules and the models on a file (board 48), how tags are scored (board 38), and "Find images for
// this tag" (board 27).

/** A listed program holds them: the reason is this and the program's name. */
export const REASON_PROGRAM = "program:";
/** The owner's overrides (BackgroundState.override). */
export const OVERRIDE_RUN_NOW = "run_now";
export const OVERRIDE_PAUSE = "pause";
/** The longest "Run now" lasts, in minutes. */
export const RUN_NOW_MINUTES = 120;
/** "Pause for an hour", in minutes. */
export const PAUSE_MINUTES = 60;
/** When the models work (Settings.backgroundMode). */
export type BackgroundMode = "auto" | "scheduled" | "manual";
export const BACKGROUND_MODES: readonly BackgroundMode[] = ["auto", "scheduled", "manual"];

/** Lets the models run for up to two hours whatever the card, the list and the hours say. */
export const runNow = (minutes: number = RUN_NOW_MINUTES): Promise<void> => JobService.RunNow(minutes);
/** "Run now" until the run-now limit, with all work also on battery and past a full-screen program until then (ADR 0021). */
export const runNowPastHolds = (): Promise<void> => JobService.RunNowPastHolds();
/** Ends "Run now" and a run past the battery and a full-screen program. */
export const endRunNow = (): Promise<void> => JobService.RunNow(0);
/** Holds all background work for an hour. */
export const pauseFor = (minutes: number = PAUSE_MINUTES): Promise<void> => JobService.PauseFor(minutes);
/** Ends "Pause for an hour". */
export const endPause = (): Promise<void> => JobService.PauseFor(0);

export type { GPUReading, RoleRuleChange, TagScoring };
/** The last reading of the graphics card. */
export const gpuReading = (): Promise<GPUReading> => JobService.GPU();
/** The programs running now, by file name: what "Add a program" offers. */
export const runningPrograms = (): Promise<string[]> => JobService.RunningPrograms().then((p) => p ?? []);

/** How far each model's backlog is: the jobs in each state, and the files done since the app started. */
export interface DescribeProgress {
  rev: number;
  paused: boolean;
  models: readonly ModelProgress[];
}
const describeOf = (d: DescribeProgressDTO): DescribeProgress => ({
  rev: d.rev,
  paused: d.paused,
  models: d.models ?? [],
});
export const describeProgress = (): Promise<DescribeProgress> => JobService.Describe().then(describeOf);
/** Calls back on every describe.progress event. Returns the function that stops it. */
export const onDescribeProgress = (fn: (now: DescribeProgress) => void): (() => void) =>
  on(DescribeProgressEvent, (d) => fn(describeOf(d)));

/** A model's names: its whole name, and its short one for where it says where something came from (board 60). */
export interface ModelName {
  name: string;
  short: string;
}
/** The models of the catalogue and those installed, and the videos' ffmpeg, by ID, with the names the catalogue gives each. */
export async function modelNames(): Promise<Map<string, ModelName>> {
  const [state, video] = await Promise.all([ModelService.Models(), ModelService.VideoPack()]);
  const names = new Map((state.models ?? []).map((m) => [m.id, { name: m.name, short: m.shortName || m.name }]));
  return video.id === "" ? names : names.set(video.id, { name: video.name, short: video.name });
}

/** The main tagger's role, which reads every image. */
export const ROLE_TAGGER = "tagger:image";
/** The photo tagger's role, which reads only photos (board 48). */
export const ROLE_PHOTO = "tagger:image:photo";
/** A folder's rule for a role; "" is as found (the nearest folder above counts). */
export type RoleMode = "always" | "never" | "";
/** A library folder's rule for a role. */
export interface RoleRule extends Omit<RoleRuleDTO, "mode"> {
  mode: RoleMode;
}
const roleModeOf = (code: string): RoleMode => (code === "always" || code === "never" ? code : "");
/** Every folder's rule. */
export const roleRules = (): Promise<RoleRule[]> =>
  RoleService.RoleRules().then((list) => (list ?? []).map((r) => ({ ...r, mode: roleModeOf(r.mode) })));
/** Sets the rule of library folders for a role, one step of undo; what it made due or took off. */
export const setRoleRule = (dirs: readonly number[], role: string, mode: RoleMode): Promise<RoleRuleChange> =>
  RoleService.SetRoleRule([...dirs], role, mode);
/** What a model of a role did with a file. */
export type { ModelOnFile };
/** Each role's model and what it did with the file: "Taggers on this file". */
export const fileModels = (file: number): Promise<ModelOnFile[]> => RoleService.FileModels(file).then((m) => m ?? []);

/** How a tag recognised by face stands (board 146): a model is missing, its pictures are being looked at, it has too few example faces, or it has its rule. */
export type FaceState = "models" | "finding" | "few" | "matching";
/** One tag recognised by face: what its confirmed pictures gave, and its rule. */
export interface TagFaceScoring extends Omit<TagFaceScoringDTO, "state"> {
  state: FaceState;
}
/** How recognising by face stands: the face models, what the detector looked at, how many pictures it has still to look at (due) and the recogniser to read (toRead), and each tag with the switch on, by the numbers of its last fit. */
export interface FaceScoring extends Omit<FaceScoringDTO, "tags"> {
  tags: readonly TagFaceScoring[];
}
/** How every tag is scored by the classifier; no embedder means the column is not shown. faces is how the tags recognised by face stand. */
export interface TagScoringState extends Omit<TagScoringStateDTO, "tags" | "faces"> {
  tags: readonly TagScoring[];
  faces: FaceScoring;
}
const faceStateOf = (state: string): FaceState =>
  state === "finding" || state === "few" || state === "matching" ? state : "models";
export const tagScoring = (): Promise<TagScoringState> =>
  TagService.Scoring().then((s) => ({
    ...s,
    tags: s.tags ?? [],
    faces: { ...s.faces, tags: (s.faces.tags ?? []).map((x) => ({ ...x, state: faceStateOf(x.state) })) },
  }));
/** The images found for a tag, best first, and how much of the library has been read for it. */
export interface TagMatches extends Omit<TagMatchesDTO, "files" | "similarity" | "faces"> {
  files: readonly FileRow[];
  similarity: readonly number[];
  /** Ranked by faces: each file's face that matched, in the files' order; none otherwise. */
  faces: readonly FaceBox[];
}
/** Finds the library's images for a tag, by its faces, its rule or else its description; nothing is written. */
export const findImages = (tag: number, limit: number): Stoppable<TagMatches> =>
  TagService.FindImages(tag, limit).then((m) => ({
    ...m,
    files: m.files ?? [],
    similarity: m.similarity ?? [],
    faces: m.faces ?? [],
  }));
