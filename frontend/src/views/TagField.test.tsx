// The tag field's T (board 158): only the field that takes T says so and
// takes the cursor on it; every other tag field types a T.

import { render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("the tag field", () => {
  it("says T and takes the cursor on it only where it takes T", async () => {
    await startedApp();
    const tagging = await import("../tagging");
    const { TagField } = await import("./TagField");
    render(
      <>
        <TagField label="The viewer's tags" on={new Set()} onAdd={() => undefined} takesT />
        <TagField label="A face's name" on={new Set()} onAdd={() => undefined} />
      </>,
    );
    const viewer = screen.getByRole("textbox", { name: "The viewer's tags" });
    const face = screen.getByRole("textbox", { name: "A face's name" });
    expect(screen.getAllByText("T")).toHaveLength(1);
    face.focus();
    tagging.fieldWanted.value++;
    await vi.waitFor(() => expect(document.activeElement).toBe(viewer));
  });
});
