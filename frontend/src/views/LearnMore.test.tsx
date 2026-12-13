// Learn more (board 138, D5): one button, which opens the guide at the
// article guidelinks.ts names for a Settings section or a tool tab.

import { fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { GuidePlace } from "../tabs";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const openGuide = vi.hoisted(() => vi.fn<(place?: GuidePlace) => void>());
vi.mock("../tabs", async (original) => ({ ...(await original<typeof import("../tabs")>()), openGuide }));

describe("Learn more", () => {
  beforeEach(() => openGuide.mockClear());

  it("is a plain button that opens the guide at its article", async () => {
    const { LearnMore } = await import("./LearnMore");
    render(<LearnMore place={{ id: "guide.undo" }} />);
    const button = screen.getByRole("button", { name: "Learn more" });
    expect(button.className).toContain("ap-btn--plain");
    expect(button.className).toContain("ap-btn--xs");
    fireEvent.click(button);
    expect(openGuide).toHaveBeenCalledWith({ id: "guide.undo" });
  });

  it("opens a Settings section's own article, or A tour of Settings for a section without one", async () => {
    const { SectionGuide } = await import("./LearnMore");
    const own = render(<SectionGuide section="assistants" />);
    fireEvent.click(screen.getByRole("button", { name: "Learn more" }));
    expect(openGuide).toHaveBeenLastCalledWith({ id: "guide.assistants" });
    own.unmount();
    render(<SectionGuide section="appearance" />);
    fireEvent.click(screen.getByRole("button", { name: "Learn more" }));
    expect(openGuide).toHaveBeenLastCalledWith({ id: "guide.settings" });
  });

  it("is the action of a tool tab's empty state, at the tab's article", async () => {
    const { learnMoreOf } = await import("./LearnMore");
    const { action, onAction } = learnMoreOf("sequences");
    expect(action).toBe("Learn more");
    onAction();
    expect(openGuide).toHaveBeenCalledWith({ id: "guide.finding-sequences" });
  });
});
