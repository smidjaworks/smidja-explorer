import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Field } from "./Field";

function type(box: HTMLInputElement | HTMLTextAreaElement, text: string): void {
  box.value = text;
  fireEvent.input(box);
}

describe("Field", () => {
  it("reports the typed text through onChange", () => {
    const onChange = vi.fn<(value: string) => void>();
    render(<Field label="Name" value="" onChange={onChange} />);
    const box = screen.getByLabelText<HTMLInputElement>("Name");
    type(box, "c");
    type(box, "cat");
    expect(onChange.mock.calls).toEqual([["c"], ["cat"]]);
  });

  it("reports the text of a note field the same way", () => {
    const onChange = vi.fn<(value: string) => void>();
    render(<Field label="Note" multiline value="" onChange={onChange} />);
    const box = screen.getByLabelText<HTMLTextAreaElement>("Note");
    expect(box.tagName).toBe("TEXTAREA");
    type(box, "two\nlines");
    expect(onChange.mock.calls).toEqual([["two\nlines"]]);
  });

  it("is read only while its text is still being read, and takes typing after", () => {
    const onChange = vi.fn<(value: string) => void>();
    const view = render(<Field label="Note" multiline value="" readOnly onChange={onChange} />);
    expect(screen.getByLabelText<HTMLTextAreaElement>("Note").readOnly).toBe(true);
    view.rerender(<Field label="Note" multiline value="stored" onChange={onChange} />);
    expect(screen.getByLabelText<HTMLTextAreaElement>("Note").readOnly).toBe(false);
  });

  it("shows the parent's text when it is controlled", () => {
    const onChange = vi.fn<(value: string) => void>();
    const view = render(<Field label="Name" value="one" onChange={onChange} />);
    expect(screen.getByLabelText<HTMLInputElement>("Name").value).toBe("one");
    view.rerender(<Field label="Name" value="two" onChange={onChange} />);
    expect(screen.getByLabelText<HTMLInputElement>("Name").value).toBe("two");
  });

  it("starts with value and then keeps its own text without onChange", () => {
    render(<Field label="Name" value="start" />);
    const box = screen.getByLabelText<HTMLInputElement>("Name");
    expect(box.value).toBe("start");
    type(box, "typed");
    expect(box.value).toBe("typed");
  });

  it("is named by its label, else by aria-label, else by the placeholder", () => {
    render(
      <>
        <Field label="Name" aria-label="Ignored" />
        <Field aria-label="Address" placeholder="C:\" />
        <Field placeholder="Search" search />
      </>,
    );
    expect(screen.getByRole("textbox", { name: "Name" }).getAttribute("aria-label")).toBeNull();
    expect(screen.getByRole("textbox", { name: "Address" })).toBeTruthy();
    expect(screen.getByRole("textbox", { name: "Search" })).toBeTruthy();
  });

  it("marks the box invalid and shows the reason", () => {
    render(<Field label="Path" error="No such folder" />);
    expect(screen.getByRole("textbox").getAttribute("aria-invalid")).toBe("true");
    expect(screen.getByText("No such folder")).toBeTruthy();
  });

  it("is not marked invalid without an error", () => {
    render(<Field label="Path" />);
    expect(screen.getByRole("textbox").getAttribute("aria-invalid")).toBeNull();
  });

  it("shows a hint under the field, tied to it but not part of its name; an error takes its place", () => {
    const view = render(<Field label="Note" hint="Saved as you type." value="" onChange={() => undefined} />);
    const box = screen.getByRole("textbox", { name: "Note" });
    const hint = screen.getByText("Saved as you type.");
    expect(box.getAttribute("aria-describedby")).toBe(hint.id);
    view.unmount();
    render(<Field label="Name" hint="Any name." error="A name cannot be empty." value="" onChange={() => undefined} />);
    expect(screen.queryByText("Any name.")).toBeNull();
    const error = screen.getByText("A name cannot be empty.");
    expect(screen.getByRole("textbox", { name: "Name" }).getAttribute("aria-describedby")).toBe(error.id);
  });

  it("floats its message over what is below when asked, still tied to the box", () => {
    const view = render(<Field aria-label="Search" error="No tag is named knight." below="float" />);
    const error = screen.getByText("No tag is named knight.");
    expect(error.parentElement?.classList.contains("ap-field--float")).toBe(true);
    expect(screen.getByRole("textbox", { name: "Search" }).getAttribute("aria-describedby")).toBe(error.id);
    view.unmount();
    render(<Field aria-label="Search" hint="Read in part." />);
    expect(screen.getByText("Read in part.").parentElement?.classList.contains("ap-field--float")).toBe(false);
  });

  it("hides a secret's characters as they are typed", () => {
    const { container } = render(<Field aria-label="Key" secret value="abc" onChange={() => undefined} />);
    expect(container.querySelector("input")?.getAttribute("type")).toBe("password");
  });

  it("takes only a number's characters when numeric, and opens the number keyboard", () => {
    const onChange = vi.fn<(value: string) => void>();
    render(<Field label="Count" numeric value="" onChange={onChange} />);
    const box = screen.getByLabelText<HTMLInputElement>("Count");
    expect(box.getAttribute("inputmode")).toBe("decimal");
    type(box, "-1,5");
    type(box, "1x");
    type(box, "1.2.3");
    expect(onChange.mock.calls).toEqual([["-1,5"]]);
  });

  it("goes back to its last number when a letter is typed without onChange", () => {
    render(<Field label="Count" numeric value="4" />);
    const box = screen.getByLabelText<HTMLInputElement>("Count");
    type(box, "42");
    type(box, "42a");
    expect(box.value).toBe("42");
  });

  it("is disabled when asked, apart from read only", () => {
    render(<Field label="Timeout" value="30" disabled />);
    const box = screen.getByLabelText<HTMLInputElement>("Timeout");
    expect(box.disabled).toBe(true);
    expect(box.readOnly).toBe(false);
  });

  it("stops at maxLength and gives a note field its rows", () => {
    render(
      <>
        <Field label="Name" maxLength={20} />
        <Field label="Message" multiline rows={6} />
      </>,
    );
    // Counted as code points by the field itself, not by the input's UTF-16 maxlength.
    expect(screen.getByLabelText<HTMLInputElement>("Name").maxLength).toBe(-1);
    const note = screen.getByLabelText<HTMLTextAreaElement>("Message");
    expect(note.getAttribute("rows")).toBe("6");
    const well = note.parentElement;
    expect(well?.classList.contains("ap-field__well--rows")).toBe(true);
    expect(well?.style.getPropertyValue("--ap-rows")).toBe("6");
  });

  it("counts maxLength in code points and cuts a longer paste", () => {
    const onChange = vi.fn<(value: string) => void>();
    render(<Field label="Name" value="" maxLength={3} onChange={onChange} />);
    const box = screen.getByLabelText<HTMLInputElement>("Name");
    type(box, "😀😀😀");
    type(box, "abcdef");
    expect(onChange.mock.calls).toEqual([["😀😀😀"], ["abc"]]);
    expect(box.value).toBe("abc");
  });

  it("keeps the keys an input method composes with from whatever holds it", () => {
    const held = vi.fn<(key: string) => void>();
    render(
      <div onKeyDown={(e) => held(e.key)}>
        <Field label="Name" />
        <Field label="Note" multiline />
      </div>,
    );
    for (const box of screen.getAllByRole("textbox")) {
      fireEvent.keyDown(box, { key: "Enter", isComposing: true });
      fireEvent.keyDown(box, { key: "Escape", isComposing: true });
      expect(held).not.toHaveBeenCalled();
      fireEvent.keyDown(box, { key: "Enter" });
      expect(held).toHaveBeenCalledOnce();
      held.mockClear();
    }
  });

  it("draws another control under its label, a group described by its error", () => {
    render(<Field label="Folder" error="Choose a folder." control={<button type="button">Choose</button>} />);
    const group = screen.getByRole("group", { name: "Folder" });
    expect(group.getAttribute("aria-invalid")).toBe("true");
    const line = document.getElementById(group.getAttribute("aria-describedby") ?? "");
    expect(line?.textContent).toBe("Choose a folder.");
    expect(group.getAttribute("aria-label")).toBeNull();
    expect(screen.queryByRole("textbox")).toBeNull();
  });
});
