// The unit tests of the UI. They lie beside the code as *.test.ts(x) and run in
// a DOM without layout (happy-dom); src/test/layout.ts gives a box its size.
// The build does not read this file: vite.config.ts is its own.

import { defineConfig } from "vitest/config";
import preact from "@preact/preset-vite";

// One time zone for every run, set before the workers start so they all
// share it: one whose clocks change, so the days are tested across a change
// (src/days.test.ts) whatever the machine's zone.
process.env["TZ"] = "Europe/Prague";

export default defineConfig({
  plugins: [preact()],
  // i18n/guidewords.test.ts reads the guide's articles as text (?raw) from docs/guide, above this folder:
  // a file read so must lie inside what the server may serve.
  server: { fs: { allow: [".."] } },
  test: {
    environment: "happy-dom",
    include: ["src/**/*.test.{ts,tsx}"],
    setupFiles: ["src/test/setup.ts"],
    // Each test file runs in a worker thread, not a child process. With forks
    // the main process starts one node.exe per file, and on Windows that spawn
    // is synchronous: profiled, it held the main thread for about 0.6 s per
    // file (most of the run), so the other workers waited on their module
    // fetches and a view test's first import passed 20 s under load. Threads
    // start in milliseconds; isolation per file stays as it was.
    pool: "threads",
    // A test of a view imports the whole state first; under the full parallel
    // run on a loaded machine that alone can pass the default 5 seconds.
    testTimeout: 20_000,
    // Every mock forgets its calls before each test, so a mock shared at the top of a file
    // counts only this test's calls; spies made with vi.spyOn are put back after each.
    clearMocks: true,
    restoreMocks: true,
    // style.css and the design system's components.css are read as text by tests (pagedrag.test.ts,
    // ui/Status.test.tsx), and so are its tokens (ui/tokens.test.ts); every other stylesheet stays out of the run.
    css: { include: [/style\.css/, /ui\/components\.css/, /ui\/tokens\.css/] },
  },
});
