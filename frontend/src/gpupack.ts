// The GPU pack and whether the model features can run (board 46): the
// reason they are off, the pack's entry, and whether a model's download
// must ask for the pack first. CUDA only: without a usable NVIDIA card
// the models do not run at all (ADR 0047 §16).

import type { Features, Model } from "./api";

/** Why the model features are off, or "on". */
export type FeatureLook = "on" | "noCard" | "noReading" | "driverOld" | "cardOld" | "vcRuntime";

const REASONS: Readonly<Record<string, FeatureLook>> = {
  no_nvidia: "noCard",
  no_gpu_reading: "noReading",
  driver_old: "driverOld",
  card_old: "cardOld",
  vc_runtime_missing: "vcRuntime",
};

/** How the features read: on, or why they are off. An unknown reason reads as no usable card. */
export function featureLook(f: Features): FeatureLook {
  if (f.on) return "on";
  return REASONS[f.reason] ?? "noReading";
}

/** The GPU pack's role, and llama-server's: the two runtimes the catalogue offers (ADR 0047 §16, 0059 §2). */
export const PACK_ROLE = "runtime";
export const SERVER_ROLE = "runtime:llama-server";

/** A runtime's entry: the one installed, else the one the catalogue offers. */
function runtimeOf(list: readonly Model[], role: string): Model | undefined {
  const runtimes = list.filter((m) => m.kind === "runtime" && m.roles.includes(role));
  return runtimes.find((m) => m.state !== "") ?? runtimes.find((m) => m.supported);
}

/** The GPU pack's entry: the one installed, else the one the catalogue offers. */
export const packOf = (list: readonly Model[]): Model | undefined => runtimeOf(list, PACK_ROLE);

/** llama-server's entry, which the description and text models run in: the one installed, else the one offered. */
export const serverOf = (list: readonly Model[]): Model | undefined => runtimeOf(list, SERVER_ROLE);

/** Whether a served model's download asks for llama-server first: it is offered and not installed. */
export function serverNeeded(list: readonly Model[]): boolean {
  const llama = serverOf(list);
  return llama !== undefined && llama.state === "";
}

/** Whether a ready pack is installed: models can be checked and run. */
export const packReady = (list: readonly Model[]): boolean => packOf(list)?.state === "ready";

/** Whether a model's download asks for the pack first: the pack is offered and not installed. */
export function packNeeded(list: readonly Model[]): boolean {
  const pack = packOf(list);
  return pack !== undefined && pack.state === "";
}

/** Whether the pack is under way: downloading, paused, checked, or failed, so its row is shown. */
export function packBusy(list: readonly Model[]): boolean {
  const state = packOf(list)?.state ?? "";
  return state !== "" && state !== "ready";
}
