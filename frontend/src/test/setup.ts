// Runs before every test file: what one test drew is removed before the next,
// and a test that took the fake clock gives it back (no file takes it in beforeAll).
// No test reaches the Go side: the Wails runtime is a stub whose calls fail,
// so importing it does not fetch anything (it asks for /wails/custom.js).

import { cleanup } from "@testing-library/preact";
import { afterEach, vi } from "vitest";

vi.mock("@wailsio/runtime", () => {
  const nothing = (): (() => void) => () => undefined;
  const stub = new Proxy<Record<string, unknown>>({}, { get: () => nothing });
  return {
    Call: { ByID: () => Promise.reject(new Error("a test has no Go side")) },
    CancellablePromise: Promise,
    Create: stub,
    Events: stub,
    Window: stub,
  };
});

afterEach(cleanup);
// Registered after cleanup, so it runs before it: hooks after a test run last first.
afterEach(() => {
  vi.useRealTimers();
});
