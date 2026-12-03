// The UI's calls to Go: the descriptions and the model server they are made
// on (ADR 0008, 0059; boards 83, 84, 85). Only the files of this folder
// talk to Go (ADR 0019).

import { DescriptionsChanged as DescriptionsChangedEvent } from "../../bindings/events";
import type {
  DescribeNow,
  DescriptionDTO,
  DescriptionField,
  ServedModel,
  ServerStatus as ServerStatusDTO,
} from "../../bindings/reflib/internal/api/models";
import * as DescribeService from "../../bindings/reflib/internal/app/describeservice";
import * as ServerService from "../../bindings/reflib/internal/app/serverservice";
import { on } from "./internal";

export type { DescribeNow, DescriptionDTO, DescriptionField, ServedModel };

/** The states of a file's description (board 83), in the Queue's words. */
export const DESCRIPTION_STATES = [
  "none",
  "pending",
  "working",
  "held",
  "paused",
  "waiting",
  "failed",
  "done",
  "no_model",
] as const;
export type DescriptionState = (typeof DESCRIPTION_STATES)[number];

/** A file's description: the text, its fields under it, who made it and when, whether the model in use made it, and how far the description model is with the file. */
export interface Description extends Omit<DescriptionDTO, "fields" | "state"> {
  fields: DescriptionField[];
  state: DescriptionState;
}

/** A state Go sent as one of the known; "none" for one this UI does not know. */
const stateOf = (code: string): DescriptionState => DESCRIPTION_STATES.find((s) => s === code) ?? "none";

/** A description with its list never null. */
export const descriptionOf = (d: DescriptionDTO): Description => ({
  ...d,
  fields: d.fields ?? [],
  state: stateOf(d.state),
});

/** Go refuses "Describe now" with this while no description model is in use. */
export const REASON_NO_DESCRIPTION_MODEL = "no_description_model";

/** Puts the files first in the description model's line; during a full-screen program or on battery Go asks first (ask), and with pastHolds runs past it until they are described. */
export const describeNow = (files: readonly number[], pastHolds: boolean): Promise<DescribeNow> =>
  DescribeService.Now([...files], pastHolds);

/** Calls back with the files whose descriptions were written; all says too many to name. Returns the function that stops it. */
export const onDescriptionsChanged = (fn: (files: number[], all: boolean) => void): (() => void) =>
  on(DescriptionsChangedEvent, (d) => fn(d.ids ?? [], d.reset));

// ---- the model server (board 84) ----

/** Go refuses an address of the owner's server with these: not on this computer, or not a server's address. */
export const REASON_NOT_LOOPBACK = "not_loopback";
export const REASON_SERVER_ADDRESS = "server_address";

/** The model server's codes a description or a model's line waits or stops on (board 85). */
export const REASON_SERVER_DOWN = "server_down";
export const REASON_SERVER_STARTS = "server_starts";
export const REASON_ENDED_TWICE = "ended_twice";
export const REASON_NO_PROGRAM = "no_program";

/** Who runs the model server: the app (llama-server), or the owner's own. */
export type ServerKind = "app" | "own";

/** The model server's block: who runs it, the owner's address, the models its last check listed and why it could not tell, and each model in a role on it. */
export interface ServerStatus extends Omit<ServerStatusDTO, "kind" | "listed" | "models"> {
  kind: ServerKind;
  listed: string[];
  models: ServedModel[];
}

const serverOf = (s: ServerStatusDTO): ServerStatus => ({
  ...s,
  kind: s.kind === "own" ? "own" : "app",
  listed: s.listed ?? [],
  models: s.models ?? [],
});

/** The model server's block now. */
export const server = (): Promise<ServerStatus> => ServerService.Server().then(serverOf);

/** Makes the owner's server at the address the one the models run on, "" for the app's again; an address not on this computer is refused (not_loopback). */
export const setServer = (address: string): Promise<ServerStatus> => ServerService.SetServer(address).then(serverOf);

/** Asks the owner's server its list of models. */
export const checkServer = (): Promise<ServerStatus> => ServerService.CheckServer().then(serverOf);

/** Lets a server that ended by itself twice start again ("Start again"). */
export const startServerAgain = (): Promise<void> => ServerService.StartServerAgain();
