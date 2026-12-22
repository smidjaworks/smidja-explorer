// The packages of the UI tests that are many small files, each made one file: every test file
// runs in a worker of its own, and each of those loads them again. happy-dom alone is 600
// files, about half a second of reading and resolving a worker against a tenth from one file.
// vitest.config.ts calls this; the bundles lie in node_modules/.cache, named after the
// versions they were made of, so they are made once and again after an update.

import { existsSync, readFileSync, renameSync, rmSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { build } from "vite";

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const cache = join(root, "node_modules", ".cache", "testbundles");

/** The version of an installed package. */
function version(name) {
  return JSON.parse(readFileSync(join(root, "node_modules", name, "package.json"), "utf8")).version;
}

/**
 * One package as one file, and the path of that file. Preact stays outside it: the tests and
 * the components they draw must hold the same Preact. Classes keep their names: the testing
 * library knows an element by its constructor's.
 */
async function bundled(name, versions) {
  const file = `${name.replace(/\W+/g, "-").replace(/^-/, "")}-${versions.join("-")}.mjs`;
  const path = join(cache, file);
  if (existsSync(path)) return path;
  // Made under a name of this process, then renamed: two runs at once never read half a file.
  const made = join(cache, `making-${process.pid}`);
  await build({
    configFile: false,
    root,
    logLevel: "warn",
    ssr: { noExternal: true, external: ["preact", "preact/hooks", "preact/test-utils"] },
    build: {
      ssr: fileURLToPath(import.meta.resolve(name)),
      outDir: made,
      emptyOutDir: true,
      minify: false,
      rolldownOptions: { output: { entryFileNames: file, codeSplitting: false, keepNames: true } },
    },
  });
  try {
    renameSync(join(made, file), path);
  } catch (err) {
    if (!existsSync(path)) throw err; // another run made it first, and a worker of it holds it
  }
  rmSync(made, { recursive: true, force: true });
  return path;
}

/** The bundles the tests load: the DOM, and the testing library with the DOM queries under it. */
export async function testBundles() {
  const dom = await bundled("happy-dom", [version("happy-dom")]);
  const library = await bundled("@testing-library/preact", [
    version("@testing-library/preact"),
    version("@testing-library/dom"),
  ]);
  return { dom, library };
}
