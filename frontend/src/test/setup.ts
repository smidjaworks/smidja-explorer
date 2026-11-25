// Runs before every test file: what one test drew is removed before the next.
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
