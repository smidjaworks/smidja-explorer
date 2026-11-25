// The licences on the page "About and diagnostics", over a fake API: the
// components by part, each with its version and licence, and the text when
// a row is opened.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("the licences", () => {
  it("lists each component under its part, with its version and licence", async () => {
    const { api } = await startedApp();
    const { LicencesCard } = await import("./Licences");
    render(<LicencesCard />);
    const app = await screen.findByRole("region", { name: "This app" });
    expect(within(app).getByText("Reference library")).toBeTruthy();
    const worker = screen.getByRole("region", { name: "The worker and libvips" });
    expect(within(worker).getByText("8.18.7")).toBeTruthy();
    expect(within(worker).getByText("LGPL-2.1-or-later")).toBeTruthy();
    expect(screen.getByRole("region", { name: "The interface" })).toBeTruthy();
    expect(screen.queryByRole("region", { name: "Fonts" })).toBeNull();
    expect(api.licences).toHaveBeenCalledTimes(1);
  });

  it("shows a licence's text in its row", async () => {
    await startedApp();
    const { LicencesCard } = await import("./Licences");
    const { container } = render(<LicencesCard />);
    fireEvent.click(await screen.findByText("libvips"));
    const open = container.querySelector("details[open]");
    expect(open?.textContent).toContain("GNU LESSER GENERAL PUBLIC LICENSE");
  });

  it("reads the list once", async () => {
    const { api } = await startedApp();
    const { LicencesCard } = await import("./Licences");
    const first = render(<LicencesCard />);
    await screen.findByText("libvips");
    first.unmount();
    render(<LicencesCard />);
    await screen.findByText("libvips");
    expect(api.licences.mock.calls.length).toBeLessThanOrEqual(1);
  });
});
