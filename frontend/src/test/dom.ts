// The DOM the view tests run in: Vitest's own happy-dom environment, with happy-dom loaded
// from the one file scripts/testbundles.mjs makes of it (its path comes in the options, from
// vitest.config.ts), not from its 600.

import { populateGlobal, type Environment } from "vitest/runtime";

/** What Vitest's environment takes from the window beside what it takes from every DOM. */
const fromWindow = [
  "Request",
  "Response",
  "MessagePort",
  "fetch",
  "Headers",
  "AbortController",
  "AbortSignal",
  "URL",
  "URLSearchParams",
  "FormData",
];

/** What is used here of happy-dom. Its own types are left out: they declare the whole DOM a second time. */
type HappyDom = {
  GlobalWindow: new (options: { console: Console; url: string; settings: { disableErrorCapturing: boolean } }) => {
    close(): void;
    happyDOM: { abort(): Promise<void> };
  };
};

const dom: Environment = {
  name: "dom",
  viteEnvironment: "client",
  async setup(global: typeof globalThis, options: Record<string, unknown>) {
    const { GlobalWindow } = (await import(/* @vite-ignore */ String(options["happyDomFrom"]))) as HappyDom;
    const win = new GlobalWindow({
      console: global.console,
      url: "http://localhost:3000",
      settings: { disableErrorCapturing: true },
    });
    const { keys, originals } = populateGlobal(global, win, { bindFunctions: true, additionalKeys: fromWindow });
    return {
      async teardown(global: Record<string | symbol, unknown>) {
        await win.happyDOM.abort();
        win.close();
        for (const key of keys) Reflect.deleteProperty(global, key);
        originals.forEach((was, key) => Object.defineProperty(global, key, was));
      },
    };
  },
};

export default dom;
