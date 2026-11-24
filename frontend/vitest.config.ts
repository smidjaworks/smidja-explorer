// The unit tests of the UI. They lie beside the code as *.test.ts(x) and run in
// a DOM without layout (happy-dom); src/test/layout.ts gives a box its size.
// The build does not read this file: vite.config.ts is its own.

import { defineConfig } from "vitest/config";
import preact from "@preact/preset-vite";

export default defineConfig({
  plugins: [preact()],
  test: {
    environment: "happy-dom",
    include: ["src/**/*.test.{ts,tsx}"],
    setupFiles: ["src/test/setup.ts"],
    // A test of a view imports the whole state first; under the full parallel
    // run that alone can pass the default 5 seconds.
    testTimeout: 20_000,
    restoreMocks: true,
  },
});
