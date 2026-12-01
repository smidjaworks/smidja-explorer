// Settings › Background work › Limits (board 61) over a fake API: the
// seven limits in their groups with their defaults and ranges, a value
// stored on Enter and marked changed, one out of range refused with the
// range, and "Back to the defaults" without a question.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function opened() {
  const app = await startedApp();
  (await import("../jobs")).start();
  await openSettingsAt("Background work");
  await screen.findByRole("heading", { name: "Limits" });
  return app;
}

/** The text in a field. */
function valueOf(label: string): string {
  const field = screen.getByLabelText(label);
  return field instanceof HTMLInputElement ? field.value : "";
}

/** Types into a field and presses Enter. */
function typeIn(label: string, text: string): void {
  const field = screen.getByLabelText(label);
  fireEvent.input(field, { target: { value: text } });
  const form = field.closest("form");
  if (!form) throw new Error("no form");
  fireEvent.submit(form);
}

describe("Settings, the limits", () => {
  it("lists the seven limits in four groups, each with its default and range", async () => {
    await opened();
    const part = document.querySelector<HTMLElement>(".limits");
    if (!part) throw new Error("no limits");
    for (const group of [
      "When the work steps aside and goes on",
      "The graphics card",
      "Run now and Resume now",
      "Models",
    ])
      expect(within(part).getByRole("heading", { name: group })).toBeTruthy();
    const labels = [
      "Quiet period, seconds",
      "Quiet below, % of the card",
      "Hold at, % of the card",
      "Hold at, % of the video encoder",
      "Measured over, seconds",
      "Run at most, minutes",
      "Memory left free, MB",
    ];
    for (const label of labels) expect(screen.getByLabelText(label)).toBeTruthy();
    expect(screen.getByText(/Default 1,024, from 0 to 16,384\./)).toBeTruthy();
    expect(valueOf("Quiet period, seconds")).toBe("120");
  });

  it("stores a value on Enter and says it changed; refuses one out of range with the range", async () => {
    const { api, fake } = await opened();
    typeIn("Hold at, % of the card", "25");
    await vi.waitFor(() => expect(fake.limits.values.gpuHoldPct).toBe(25));
    expect(await screen.findByText(/^Changed\. Other programs' mean use/)).toBeTruthy();
    typeIn("Measured over, seconds", "2");
    expect(await screen.findByText("From 4 to 120 seconds. Default 10.")).toBeTruthy();
    expect(fake.limits.values.gpuWindowSeconds).toBe(10);
    expect(api.setBackgroundLimits).toHaveBeenCalledTimes(2);
  });

  it("goes back to the defaults without asking", async () => {
    const { api, fake } = await opened();
    typeIn("Run at most, minutes", "240");
    await vi.waitFor(() => expect(fake.limits.values.runNowMinutes).toBe(240));
    typeIn("Measured over, seconds", "2");
    expect(await screen.findByText("From 4 to 120 seconds. Default 10.")).toBeTruthy();
    const limits = screen.getByRole("heading", { name: "Limits" }).closest(".ap-heading");
    if (!(limits instanceof HTMLElement)) throw new Error("no heading");
    fireEvent.click(within(limits).getByRole("button", { name: "Back to the defaults" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    await vi.waitFor(() => expect(api.resetBackgroundLimits).toHaveBeenCalled());
    await vi.waitFor(() => expect(valueOf("Run at most, minutes")).toBe("120"));
  });
});
