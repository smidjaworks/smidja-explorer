// The grids' spacing (board 154): Comfortable until changed, Compact 4 px
// under a name where Comfortable has 12, kept in the settings, read at the
// start, and on the page for the grids the stylesheet lays out.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function started() {
  const { api } = await freshApi();
  const spacing = await import("./gridspacing");
  return { api, spacing };
}

describe("gridspacing", () => {
  it("is Comfortable until changed: 12 under a name, 4 in Compact", async () => {
    const { spacing } = await started();
    expect(spacing.spacing.value).toBe("comfortable");
    expect(spacing.underName()).toBe(12);
    spacing.setSpacing("compact");
    expect(spacing.underName()).toBe(4);
  });

  it("keeps the spacing chosen, marks the page, and keeps nothing for the one already shown", async () => {
    const { api, spacing } = await started();
    spacing.setSpacing("compact");
    expect(document.documentElement.dataset["spacing"]).toBe("compact");
    await vi.waitFor(() => expect(api.saveGridSpacing).toHaveBeenLastCalledWith("compact"));
    spacing.setSpacing("compact");
    expect(api.saveGridSpacing).toHaveBeenCalledTimes(1);
  });

  it("starts with the spacing the last run kept, and the default for none or one not offered", async () => {
    const { api, spacing } = await started();
    await api.saveGridSpacing("compact");
    spacing.startSpacing(await api.boot());
    expect(spacing.spacing.value).toBe("compact");
    expect(document.documentElement.dataset["spacing"]).toBe("compact");
    spacing.startSpacing(null);
    expect(spacing.spacing.value).toBe("comfortable");
    expect(spacing.spacingOf("roomy")).toBeUndefined();
  });
});
