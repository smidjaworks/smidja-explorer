// The picture grids' spacing (board 154): Comfortable until changed, Compact
// the grid spacing tokens' smaller values, kept in the settings, read at the
// start, and on the page for the stylesheets that read the tokens.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function started() {
  const { api } = await freshApi();
  const spacing = await import("./gridspacing");
  return { api, spacing };
}

describe("gridspacing", () => {
  it("is Comfortable until changed, and Compact reads the grid spacing tokens' smaller values", async () => {
    const { spacing } = await started();
    expect(spacing.spacing.value).toBe("comfortable");
    expect([spacing.underName(), spacing.gridGap(), spacing.nameLine(), spacing.nameAlone()]).toEqual([
      16,
      12,
      26,
      false,
    ]);
    spacing.setSpacing("compact");
    expect([spacing.underName(), spacing.gridGap(), spacing.nameLine(), spacing.nameAlone()]).toEqual([4, 4, 18, true]);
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
