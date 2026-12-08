import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { modelsStateOf } from "../test/fakeModels";

vi.mock("../tabs", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../tabs")>()),
  openModels: vi.fn(),
}));

describe("a tab that needs a card (board 175)", () => {
  it("says there is no NVIDIA card and opens Models", async () => {
    const models = await import("../models");
    const tabs = await import("../tabs");
    const st = modelsStateOf([]);
    models.state.value = { ...st, features: { ...st.features, on: false, reason: "no_nvidia" } };
    const { NeedsModel } = await import("./ToolTab");
    render(
      <NeedsModel title="Needs the model" cardTitle="Needs a graphics card" panel={false}>
        Get the model.
      </NeedsModel>,
    );
    expect(screen.getByText("Needs a graphics card")).toBeTruthy();
    expect(screen.getByText("Model features are off on this computer: it has no NVIDIA graphics card.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Open Models" }));
    expect(tabs.openModels).toHaveBeenCalled();
  });
});
