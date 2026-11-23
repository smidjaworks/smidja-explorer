// The only module that talks to Go (ADR 0019). Screens import from here,
// never from the generated bindings or from @wailsio/runtime.

import { Events } from "@wailsio/runtime";
import * as AppService from "../bindings/reflib/internal/app/appservice";
import { WorkerState as WorkerStateEvent } from "../bindings/events";
import type { BootInfo, WorkerState } from "../bindings/reflib/internal/api/models";

export type { BootInfo, WorkerState };

/** What a rejected call carries: the Go side's APIError. */
export interface ApiError {
  code: string;
  message: string;
}

/** Turns whatever a rejected call threw into an ApiError. */
export function toApiError(err: unknown): ApiError {
  const cause = (err as { cause?: unknown } | null)?.cause;
  if (cause && typeof cause === "object" && "code" in cause && "message" in cause) {
    return cause as ApiError;
  }
  return { code: "internal", message: err instanceof Error ? err.message : String(err) };
}

export function boot(): Promise<BootInfo> {
  return AppService.Boot();
}

export function diagnostics(): Promise<string> {
  return AppService.Diagnostics();
}

/** Calls back on every worker.state event. Returns the function that stops it. */
export function onWorkerState(fn: (state: WorkerState) => void): () => void {
  return Events.On(WorkerStateEvent, (event) => fn(event.data));
}
