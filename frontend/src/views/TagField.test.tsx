// The tag field's keys: T (board 158), which only the field that takes T says
// and takes the cursor on, every other tag field typing a T; and Enter, which
// an input method keeps while it composes, and after which one types on.

import { fireEvent, render, screen } from "@testing-library/preact";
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

  it("leaves Enter to an input method that composes", async () => {
    const { api } = await startedApp();
    const { TagField } = await import("./TagField");
    const onAdd = vi.fn();
    render(<TagField on={new Set()} onAdd={onAdd} />);
    const field = screen.getByRole("textbox", { name: "Add a tag" });
    fireEvent.input(field, { target: { value: "申鶴" } });
    await screen.findByRole("menuitem", { name: /申鶴/ });
    api.completeTag.mockClear();
    fireEvent.keyDown(field, { key: "Enter", isComposing: true });
    expect(api.completeTag).not.toHaveBeenCalled();
    fireEvent.keyDown(field, { key: "Enter" });
    await vi.waitFor(() => expect(onAdd).toHaveBeenCalledWith("申鶴"));
  });

  it("keeps what is typed while Enter waits for Go, and empties when nothing was", async () => {
    const { api } = await startedApp();
    const { TagField } = await import("./TagField");
    const onAdd = vi.fn();
    render(<TagField on={new Set()} onAdd={onAdd} />);
    const field = screen.getByRole<HTMLInputElement>("textbox", { name: "Add a tag" });
    fireEvent.input(field, { target: { value: "rim light" } });
    await screen.findByRole("menuitem", { name: /rim light/ });
    const answer = await api.completeTag("rim light");
    let answered = (): void => undefined;
    api.completeTag.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          answered = () => resolve(answer);
        }),
    );
    fireEvent.keyDown(field, { key: "Enter" });
    fireEvent.input(field, { target: { value: "ha" } });
    answered();
    await vi.waitFor(() => expect(onAdd).toHaveBeenCalledWith("rim light"));
    await screen.findByRole("menuitem", { name: /“ha”/ });
    expect(field.value).toBe("ha");
    fireEvent.keyDown(field, { key: "Enter" });
    await vi.waitFor(() => expect(onAdd).toHaveBeenCalledWith("ha"));
    await vi.waitFor(() => expect(field.value).toBe(""));
  });
});
