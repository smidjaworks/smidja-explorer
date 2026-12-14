// The description groups (ADR 0080, board 241) over a fake API: Tighter and
// Looser move the likeness and stop at its bounds, the order reads the
// groups from the first, descgroups.changed is read only while the tab is
// shown, and no text model is a reason, not a failure.

import { describe, expect, it, vi } from "vitest";
import type { DescriptionGroup } from "./api";
import { startedApp } from "./test/app";
import { dupRow } from "./test/fakeDuplicates";
import { flush } from "./test/flush";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

type Fake = Awaited<ReturnType<typeof startedApp>>["fake"];

/** A group of n files from id, named by its first. */
function group(id: number, n: number): { group: DescriptionGroup; files: number[] } {
  const files = Array.from({ length: n }, (_, i) => id + i);
  const [show = 0, ...others] = files;
  return {
    group: {
      id,
      size: n,
      show: dupRow(show, `img${show}.png`),
      others: others.map((f) => dupRow(f, `img${f}.png`)),
      alike: 0.86,
      model: "t",
      modelName: "t",
      tau: 0.8,
      text: `group ${id}`,
    },
    files,
  };
}

/** The app started with two groups, the groups module read once. */
async function started(before: (fake: Fake) => void = () => undefined) {
  const app = await startedApp();
  app.fake.descriptions.groups = [group(1, 3), group(10, 2)];
  before(app.fake);
  const dg = await import("./descriptiongroups");
  await dg.load();
  return { ...app, dg };
}

describe("the description groups", () => {
  it("reads the groups, how many files they hold and the likeness with its bounds", async () => {
    const { dg } = await started();
    expect(dg.groups.value?.map((g) => g.id)).toEqual([1, 10]);
    expect(dg.total.value).toBe(2);
    expect(dg.filesInGroups.value).toBe(5);
    expect(dg.tau.value).toBe(0.8);
    expect(dg.bounds.value).toEqual({ min: 0.4, max: 0.99 });
    expect(dg.failed.value).toBe("");
  });

  it("says no text model in place of the groups", async () => {
    const { dg } = await started((fake) => (fake.descriptions.groups = null));
    expect(dg.failed.value).toBe("no_text_model");
    expect(dg.groups.value).toEqual([]);
    expect(dg.total.value).toBe(0);
    expect(dg.loadFailed.value).toBeNull();
  });

  it("moves the likeness a step with Tighter and Looser, one press at a time", async () => {
    const { api, dg } = await started();
    const first = dg.tighter();
    const second = dg.tighter(); // while the first moves: nothing
    expect(dg.moving.value).toBe(true);
    await Promise.all([first, second]);
    expect(api.descriptionGroupsTighter).toHaveBeenCalledTimes(1);
    expect(dg.tau.value).toBe(0.83);
    expect(dg.moving.value).toBe(false);
    await dg.looser();
    expect(dg.tau.value).toBe(0.8);
  });

  it("stops at the bounds", async () => {
    const { api, fake, dg } = await started((f) => (f.descriptions.groupsTau = 0.99));
    expect(dg.atTightest()).toBe(true);
    await dg.tighter();
    expect(api.descriptionGroupsTighter).not.toHaveBeenCalled();
    fake.descriptions.groupsTau = 0.4;
    await dg.load();
    expect(dg.atLoosest()).toBe(true);
    await dg.looser();
    expect(api.descriptionGroupsLooser).not.toHaveBeenCalled();
  });

  it("reads the groups from the first in another order, and not again in the same", async () => {
    const { api, dg } = await started();
    vi.mocked(api.descriptionGroups).mockClear();
    await dg.setOrder(dg.order.value);
    expect(api.descriptionGroups).not.toHaveBeenCalled();
    const reading = dg.setOrder("alike");
    expect(dg.groups.value).toBeNull();
    await reading;
    expect(api.descriptionGroups).toHaveBeenCalledWith("alike", 0, dg.PAGE);
    expect(dg.groups.value?.map((g) => g.id)).toEqual([1, 10]);
  });

  it("reads the groups again on descgroups.changed only while the Descriptions tab is shown", async () => {
    const { api, dg } = await started();
    vi.mocked(api.descriptionGroups).mockClear();
    dg.changed();
    expect(api.descriptionGroups).not.toHaveBeenCalled();
    (await import("./tabs")).openDescriptions();
    await flush();
    vi.mocked(api.descriptionGroups).mockClear(); // what opening the tab read
    dg.changed();
    await vi.waitFor(() => expect(api.descriptionGroups).toHaveBeenCalled());
  });
});
