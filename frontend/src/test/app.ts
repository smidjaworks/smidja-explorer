// How a test over the fake API begins: fresh modules over a new fake disk.
// The test file mocks the API with fakeApi() first; these then load it.

import { expect, vi } from "vitest";
import { controlsOf } from "./fakeApi";

type Api = typeof import("../api");

/** Fresh modules over a new fake disk: the API and the fake's controls. */
export async function freshApi() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  const fake = controlsOf(api);
  fake.reset();
  return { api, fake };
}

/**
 * Fresh modules with the state started and Pictures (folder 4) open. What
 * `before` does to the fake disk is there when the state first reads it.
 */
export async function startedApp(before?: (api: Api) => Promise<unknown>) {
  const { api, fake } = await freshApi();
  if (before) await before(api);
  const s = await import("../state");
  s.start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  return { api, fake, s };
}
