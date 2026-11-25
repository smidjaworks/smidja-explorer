// The section "Data and thumbnails" of the settings, over a fake API: the
// data folder with its size, and the button that opens it.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("Settings, data folder", () => {
  it("shows where the data folder is and opens it", async () => {
    const { api } = await startedApp();
    const set = await import("../settings");
    const { Settings } = await import("./Settings");
    set.show();
    render(<Settings />);
    fireEvent.click(await screen.findByRole("button", { name: "Data and thumbnails" }));
    await screen.findByText(/C:\\Users\\me\\AppData\\Local\\reflib · 2/);
    fireEvent.click(screen.getByRole("button", { name: "Open" }));
    await vi.waitFor(() => expect(api.openDataFolder).toHaveBeenCalled());
  });
});
