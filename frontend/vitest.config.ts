// The unit tests of the UI. They lie beside the code as *.test.ts(x) and run in
// a DOM without layout (happy-dom); src/test/layout.ts gives a box its size.
// The build does not read this file: vite.config.ts is its own.

import { defineConfig } from "vitest/config";
import preact from "@preact/preset-vite";
import { testBundles } from "./scripts/testbundles.mjs";

// One time zone for every run, set before the workers start so they all
// share it: one whose clocks change, so the days are tested across a change
// (src/days.test.ts) whatever the machine's zone.
process.env["TZ"] = "Europe/Prague";

// The test files that touch no DOM, nor does what they import: they run in plain
// node, without a happy-dom window built for each. A file that needs the DOM
// stays out of this list and runs in happy-dom.
const noDom = [
  "src/apiError.test.ts",
  "src/arranged.test.ts",
  "src/dategroups.test.ts",
  "src/days.test.ts",
  "src/entries.test.ts",
  "src/extensioncanvas.test.ts",
  "src/extensioncommands.test.ts",
  "src/extensionplace.test.ts",
  "src/extensionstate.test.ts",
  "src/extensionupdates.test.ts",
  "src/facecrop.test.ts",
  "src/facemove.test.ts",
  "src/faceplace.test.ts",
  "src/fileread.test.ts",
  "src/folderpath.test.ts",
  "src/gpupack.test.ts",
  "src/history.test.ts",
  "src/i18n/catalogue.test.ts",
  "src/i18n/cs.test.ts",
  "src/i18n/format.test.ts",
  "src/i18n/keynames.test.ts",
  "src/i18n/language.test.ts",
  "src/i18n/message.test.ts",
  "src/i18n/types.test.ts",
  "src/integrity.test.ts",
  "src/itemorder.test.ts",
  "src/keyhelp.test.ts",
  "src/keymap.pinned.test.ts",
  "src/kinds.test.ts",
  "src/latest.test.ts",
  "src/marketstate.test.ts",
  "src/menus.test.ts",
  "src/modelrest.test.ts",
  "src/modelrows.test.ts",
  "src/modelsource.test.ts",
  "src/newname.test.ts",
  "src/notice.test.ts",
  "src/noticetext.test.ts",
  "src/onscreen.test.ts",
  "src/order.test.ts",
  "src/picture.test.ts",
  "src/poll.test.ts",
  "src/releasenotes.test.ts",
  "src/relisting.test.ts",
  "src/reviewTicks.test.ts",
  "src/reviewcounts.test.ts",
  "src/scope.test.ts",
  "src/searchterms.test.ts",
  "src/selection.test.ts",
  "src/sets.test.ts",
  "src/shipped.test.ts",
  "src/standin.test.ts",
  "src/storage.test.ts",
  "src/tagcontext.test.ts",
  "src/transferto.test.ts",
  "src/transform.test.ts",
  "src/tree.test.ts",
  "src/treekeys.test.ts",
  "src/ui/blocks/bridge.test.ts",
  "src/ui/chartLayout.test.ts",
  "src/ui/chooserKeys.test.ts",
  "src/ui/cx.test.ts",
  "src/ui/widths.test.ts",
  "src/views/extensionText.test.ts",
  "src/views/kindText.test.ts",
  "src/views/segments.test.ts",
  "src/views/sourceText.test.ts",
  "src/views/stepText.test.ts",
  "src/wanted.test.ts",
  "src/workertone.test.ts",
];

// happy-dom and the testing library, each as one file: read from their many small files they were
// the largest part of what a test file costs, since every one loads them again.
const bundles = await testBundles();

export default defineConfig({
  resolve: { alias: { "@testing-library/preact": bundles.library } },
  plugins: [preact()],
  // i18n/guidewords.test.ts reads the guide's articles as text (?raw) from docs/guide, above this folder:
  // a file read so must lie inside what the server may serve.
  server: { fs: { allow: [".."] } },
  test: {
    environment: "./src/test/dom.ts",
    environmentOptions: { happyDomFrom: bundles.dom },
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
    // counts only this test's calls; spies made with vi.spyOn are put back after each. An answer given
    // to a mock stays: the fake API's reset (src/test/fakeApi.ts) puts its own back.
    clearMocks: true,
    restoreMocks: true,
    // style.css and the design system's components.css are read as text by tests (pagedrag.test.ts,
    // ui/Status.test.tsx), and so are its tokens (ui/tokens.test.ts); every other stylesheet stays out of the run.
    css: { include: [/style\.css/, /ui\/components\.css/, /ui\/tokens\.css/] },
    // npm run test:coverage: which lines of the UI's code the tests ran, to coverage/ (not kept in git).
    coverage: {
      provider: "v8",
      include: ["src/**/*.{ts,tsx}"],
      exclude: ["src/**/*.test.{ts,tsx}", "src/test/**", "src/**/*.gen.ts"],
      reporter: ["text-summary", "html", "json-summary"],
      // A failing test still leaves the report of what the others ran.
      reportOnFailure: true,
    },
    projects: [
      // Each project names its own files: a project that extends this config adds its lists to these.
      { extends: true, test: { name: "dom", include: ["src/**/*.test.{ts,tsx}"], exclude: noDom } },
      { extends: true, test: { name: "node", environment: "node", include: noDom } },
    ],
  },
});
