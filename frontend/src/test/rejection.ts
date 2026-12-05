// What a call the fake API refuses throws, shared by the fake's parts.

import type { ApiError } from "../api";

/** What a rejected call throws: an error whose cause is the Go side's APIError. */
export function rejection(code: string, reason: string, values?: Record<string, string>): Error {
  const cause: ApiError = { code, reason, message: `fake ${reason}`, ...(values ? { values } : {}) };
  return new Error(cause.message, { cause });
}
