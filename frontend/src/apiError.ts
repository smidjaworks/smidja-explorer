// What a rejected call carries, and how it is read out of whatever was
// thrown. Pure, and apart from api.ts so that it can be used without the
// Wails runtime; api.ts hands it on, and screens import it from there.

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
