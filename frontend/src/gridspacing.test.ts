// The app's spacing (board 154): Comfortable until changed, Compact the
// density tokens' smaller values, kept in the settings, read at the start,
// and on the page for the stylesheets that read the tokens.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function started() {
  const { api } = await freshApi();
  const spacing = await import("./gridspacing");
  return { api, spacing };
}

describe("gridspacing", () => {
  it("is Comfortable until changed, and Compact reads the density tokens' smaller values", async () => {
    const { spacing } = await started();
    const ui = await import("./ui/density");
    expect(spacing.spacing.value).toBe("comfortable");
    expect([spacing.underName(), spacing.gridGap(), spacing.nameLine(), spacing.nameAlone()]).toEqual([
      12,
      12,
      26,
      false,
    ]);
    expect(ui.densityOf("row")).toBe(32);
    spacing.setSpacing("compact");
    expect([spacing.underName(), spacing.gridGap(), spacing.nameLine(), spacing.nameAlone()]).toEqual([4, 4, 18, true]);
    expect([ui.densityOf("row"), ui.densityOf("panel-gap"), ui.densityOf("setting-gap")]).toEqual([26, 8, 8]);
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
