// What a rejected call carries, and how it is read out of whatever was
// thrown. Pure, and apart from api/ so that it can be used without the
// Wails runtime; api/core.ts hands it on, and screens import it from there.
// `failure()` keeps why a screen's last call failed, to show.

import { signal, type Signal } from "@preact/signals";

/** The values an error's sentence needs: a path, a name, a count. */
export type ErrorValues = Readonly<Record<string, string | number>>;

/**
 * What a rejected call carries: the Go side's APIError. `code` is what a
 * screen branches on; `reason` says exactly what went wrong and, with
 * `values`, gives the sentence from the catalogue; `message` is the English
 * sentence, shown when the catalogue does not know the reason.
 */
export interface ApiError {
  code: string;
  reason?: string;
  message: string;
  values?: ErrorValues;
}

function isErrorValues(value: unknown): value is ErrorValues {
  if (typeof value !== "object" || value === null) return false;
  return Object.values(value).every((v) => typeof v === "string" || typeof v === "number");
}

function isApiError(value: unknown): value is ApiError {
  if (typeof value !== "object" || value === null || !("code" in value) || !("message" in value)) return false;
  if ("values" in value && !isErrorValues(value.values)) return false;
  if ("reason" in value && typeof value.reason !== "string") return false;
  return typeof value.code === "string" && typeof value.message === "string";
}

/** Turns whatever a rejected call threw into an ApiError. */
export function toApiError(err: unknown): ApiError {
  const cause: unknown = typeof err === "object" && err !== null && "cause" in err ? err.cause : undefined;
  if (isApiError(cause)) return cause;
  return { code: "internal", message: err instanceof Error ? err.message : String(err) };
}

/** Where a screen shows why something failed: a signal of its own, null while nothing has. */
export interface FailureSink {
  value: ApiError | null;
}

/** Runs a call; what it throws goes into `sink` as an ApiError. Resolves to whether it worked. */
export async function failInto(sink: FailureSink, call: () => Promise<unknown>): Promise<boolean> {
  try {
    await call();
    return true;
  } catch (err) {
    sink.value = toApiError(err);
    return false;
  }
}

/**
 * Why the last call of a screen failed, kept to show: an action's refusal,
 * which goes when the next action starts or the owner closes it, or a
 * read's failure, which goes once a read works.
 */
export interface Failure {
  /** Why it failed; null while nothing has. */
  readonly error: Signal<ApiError | null>;
  /** Runs an action, its last refusal let go first; `then` follows when it worked. Resolves to whether it did. */
  run(call: () => Promise<unknown>, then?: () => unknown): Promise<boolean>;
  /** Reads into a signal; a failure stays until a read works. Resolves to whether this one did. */
  read<T>(into: { value: T }, call: () => Promise<T>): Promise<boolean>;
  /** Keeps why a read made another way failed (through latest()), until `dismiss`. */
  fail(err: unknown): void;
  /** Lets the failure go: the note on it is closed, or a read worked. */
  dismiss(): void;
}

/** A new place for a screen's failures, empty. */
export function failure(): Failure {
  const error = signal<ApiError | null>(null);
  return {
    error,
    async run(call, then) {
      error.value = null;
      const ok = await failInto(error, call);
      if (ok) await then?.();
      return ok;
    },
    async read(into, call) {
      const ok = await failInto(error, async () => (into.value = await call()));
      if (ok) error.value = null;
      return ok;
    },
    fail(err) {
      error.value = toApiError(err);
    },
    dismiss() {
      error.value = null;
    },
  };
}
