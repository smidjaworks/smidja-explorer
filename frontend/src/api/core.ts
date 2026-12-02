// What the files of this folder share and the screens see too.

export { failInto, toApiError, type ApiError, type ErrorValues, type FailureSink } from "../apiError";

/** A call that can be stopped while it runs: the Go side's context is then done. */
export interface Stoppable<T> extends Promise<T> {
  cancel(): void;
}
