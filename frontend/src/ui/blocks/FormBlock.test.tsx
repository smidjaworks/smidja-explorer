import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { drawBlocks, testHost, testTagInput, expectSystemLook, type LookCase } from "../../test/blockhost";
import { useForms, type FormsAccess } from "./forms";
import { checkField, readNumber, sentValue, startValue } from "./formvalues";
import type { Block, FormBlock, FormField } from "./types";
import { ViewBlocks } from "./ViewBlocks";

const RULE: FormBlock = {
  type: "form",
  id: "rule",
  fields: [
    { name: "name", kind: "text", label: "Name", required: true },
    { name: "min", kind: "number", label: "Least similarity", min: 50, max: 100 },
    {
      name: "watch",
      kind: "segmented",
      label: "What it looks at",
      value: "folder",
      options: [
        { value: "folder", label: "In a folder" },
        { value: "tags", label: "Has tags" },
      ],
    },
    { name: "sub", kind: "checkbox", label: "Include its subfolders", value: true },
    { name: "size", kind: "slider", label: "Only pictures at least", min: 0, max: 4000, step: 100, unit: "px" },
    { name: "note", kind: "textarea", label: "Note" },
  ],
  submit: { id: "save", label: "Save rule", variant: "primary" },
  cancel: { id: "cancel", label: "Cancel" },
};

const type = (label: string, text: string): void => {
  fireEvent.input(screen.getByLabelText(label), { target: { value: text } });
};

describe("form", () => {
  it("draws each kind and sends its values by name, typed as the schema's", () => {
    const host = testHost("dialog");
    drawBlocks([RULE], host);
    type("Name", "Anatomy folder");
    type("Least similarity", "80");
    fireEvent.click(screen.getByRole("radio", { name: "Has tags" }));
    fireEvent.click(screen.getByRole("checkbox", { name: "Include its subfolders" }));
    expect(screen.getByText("0 px")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Save rule" }));
    expect(host.press).toHaveBeenCalledWith({
      action: "save",
      values: { name: "Anatomy folder", min: 80, watch: "tags", sub: false, size: 0 },
      key: "save",
    });
  });

  it("checks required and limits first: nothing sent, the errors under the fields, the first focused", () => {
    const host = testHost("dialog");
    drawBlocks([RULE], host);
    type("Least similarity", "120");
    fireEvent.click(screen.getByRole("button", { name: "Save rule" }));
    expect(host.press).not.toHaveBeenCalled();
    expect(screen.getByText("Fill this in.")).toBeTruthy();
    expect(screen.getByText("Enter a number from 50 to 100.")).toBeTruthy();
    expect(document.activeElement).toBe(screen.getByLabelText("Name"));
    type("Name", "A");
    expect(screen.queryByText("Fill this in.")).toBeNull();
  });

  it("draws a disabled field disabled, a number field numbers only, a textarea's rows, a text's limit", () => {
    const form: FormBlock = {
      type: "form",
      id: "limits",
      fields: [
        { name: "name", kind: "text", label: "Name", maxLength: 20 },
        { name: "n", kind: "number", label: "Count" },
        { name: "off", kind: "number", label: "Timeout", disabled: true },
        { name: "note", kind: "textarea", label: "Note", rows: 6 },
        { name: "q", kind: "slider", label: "Quality", disabled: true },
      ],
    };
    drawBlocks([form], testHost("dialog"));
    type("Name", "🐱".repeat(25));
    // Counted in characters as the check counts them: an emoji is one.
    expect([...screen.getByLabelText<HTMLInputElement>("Name").value]).toHaveLength(20);
    const count = screen.getByLabelText<HTMLInputElement>("Count");
    expect(count.getAttribute("inputmode")).toBe("decimal");
    type("Count", "12");
    type("Count", "12a");
    expect(count.value).toBe("12");
    expect(screen.getByLabelText<HTMLInputElement>("Timeout").disabled).toBe(true);
    expect(screen.getByLabelText("Note").getAttribute("rows")).toBe("6");
    const slider = screen.getByRole("slider", { name: "Quality" });
    expect(slider).toHaveProperty("disabled", true);
    expect(slider.closest("label")?.classList.contains("ap-slider--fill")).toBe(true);
  });

  it("sends the submit on Enter in a single-line field and on Ctrl+Enter in a textarea", () => {
    const host = testHost("dialog");
    drawBlocks([RULE], host);
    type("Name", "A");
    fireEvent.keyDown(screen.getByLabelText("Note"), { key: "Enter" });
    expect(host.press).not.toHaveBeenCalled();
    fireEvent.keyDown(screen.getByLabelText("Note"), { key: "Enter", ctrlKey: true });
    expect(host.press).toHaveBeenCalledTimes(1);
    fireEvent.keyDown(screen.getByLabelText("Name"), { key: "Enter" });
    expect(host.press).toHaveBeenCalledTimes(2);
  });

  it("keeps the values across a patch while the form's id stays; a new view drops them", () => {
    const host = testHost("tab");
    const { rerender } = render(<ViewBlocks blocks={[RULE]} host={host} />);
    type("Name", "Kept");
    const patched: FormBlock = { ...RULE, fields: [{ name: "name", kind: "text", label: "Name" }] };
    rerender(<ViewBlocks blocks={[patched]} host={host} />);
    expect(screen.getByLabelText("Name")).toHaveProperty("value", "Kept");
    rerender(<ViewBlocks blocks={[patched]} host={host} viewCount={1} />);
    expect(screen.getByLabelText("Name")).toHaveProperty("value", "");
  });

  it("clears a file field's starting value: none sent, kept so across a patch, missing when required", async () => {
    const file: FormField = { name: "like", kind: "file", label: "Like", value: 101 };
    const form: FormBlock = { type: "form", id: "f", fields: [file], submit: { id: "save", label: "Save" } };
    const host = testHost("dialog", { chooseFile: () => Promise.resolve(undefined) }); // Clear in the chooser
    const { rerender } = render(<ViewBlocks blocks={[form]} host={host} />);
    fireEvent.click(screen.getByRole("button", { name: "knight_01.jpg" }));
    await waitFor(() => expect(screen.getByRole("button", { name: "Choose a file" })).toBeTruthy());
    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(host.press).toHaveBeenLastCalledWith({ action: "save", values: {}, key: "save" });
    rerender(<ViewBlocks blocks={[{ ...form, fields: [{ ...file, required: true }] }]} host={host} />);
    expect(screen.getByRole("button", { name: "Choose a file" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(host.press).toHaveBeenCalledTimes(1);
    expect(screen.getByText("Fill this in.")).toBeTruthy();
  });

  it("shows the reply's errors under their fields, a control's too, the group described by it", () => {
    const host = testHost("dialog");
    const { rerender } = render(<ViewBlocks blocks={[RULE]} host={host} />);
    rerender(
      <ViewBlocks
        blocks={[RULE]}
        host={host}
        errors={{ "rule.name": "A rule named so exists.", "rule.watch": "Not for this folder." }}
      />,
    );
    expect(screen.getByText("A rule named so exists.")).toBeTruthy();
    const group = screen.getByRole("group", { name: "What it looks at" });
    expect(group.getAttribute("aria-invalid")).toBe("true");
    expect(document.getElementById(group.getAttribute("aria-describedby") ?? "")?.textContent).toBe(
      "Not for this folder.",
    );
    expect(document.activeElement).toBe(screen.getByLabelText("Name"));
  });

  it("sends a form without a submit with the primary button of actions, by form and field", () => {
    const host = testHost("tab");
    const loose: Block = {
      type: "form",
      id: "opts",
      fields: [{ name: "q", kind: "text", label: "Query", value: "cat" }],
    };
    const actions: Block = {
      type: "actions",
      items: [
        { id: "go", label: "Go", variant: "primary" },
        { id: "later", label: "Later" },
      ],
    };
    drawBlocks([loose, actions], host);
    fireEvent.click(screen.getByRole("button", { name: "Go" }));
    expect(host.press).toHaveBeenCalledWith({ action: "go", values: { "opts.q": "cat" }, key: "go" });
    fireEvent.click(screen.getByRole("button", { name: "Later" }));
    expect(host.press).toHaveBeenLastCalledWith({ action: "later", values: {}, key: "later" });
  });

  it("lets the other buttons go while a loose field fails; the primary opens the folded section and focuses it", () => {
    const host = testHost("tab");
    const section: Block = {
      type: "section",
      id: "more",
      title: "More",
      open: false,
      blocks: [{ type: "form", id: "opts", fields: [{ name: "q", kind: "text", label: "Query", required: true }] }],
    };
    const actions: Block = {
      type: "actions",
      items: [
        { id: "go", label: "Go", variant: "primary" },
        { id: "later", label: "Later" },
      ],
    };
    drawBlocks([section, actions], host);
    fireEvent.click(screen.getByRole("button", { name: "Later" }));
    expect(host.press).toHaveBeenCalledWith({ action: "later", values: {}, key: "later" });
    expect(screen.queryByLabelText("Query")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Go" }));
    expect(host.press).toHaveBeenCalledTimes(1);
    expect(document.activeElement).toBe(screen.getByLabelText("Query"));
    expect(screen.getByText("Fill this in.")).toBeTruthy();
  });

  it("sends at once from a switch that sends, with its new value; a select picks from its menu", () => {
    const host = testHost("viewer", { tagInput: testTagInput });
    const form: Block = {
      type: "form",
      id: "f",
      fields: [
        { name: "mode", kind: "select", label: "Mode", options: [{ value: "a", label: "Fast" }] },
        { name: "all", kind: "switch", label: "Whole folder", sends: true },
        { name: "tags", kind: "tag", label: "Tags", value: ["cat"] },
      ],
      submit: { id: "run", label: "Run" },
    };
    drawBlocks([form], host);
    fireEvent.click(within(screen.getByRole("group", { name: "Mode" })).getByRole("button"));
    fireEvent.click(screen.getByRole("menuitemradio", { name: "Fast" }));
    fireEvent.click(screen.getByRole("switch", { name: "Whole folder" }));
    expect(host.press).toHaveBeenCalledWith({
      action: "run",
      values: { mode: "a", all: true, tags: ["cat"] },
      key: "run",
    });
  });

  it("keeps both of two changes made before the next draw", () => {
    let forms: FormsAccess | null = null;
    function Probe(): null {
      forms = useForms([RULE], undefined, 0);
      return null;
    }
    render(<Probe />);
    act(() => {
      forms!.change("rule", "name", "A");
      forms!.change("rule", "note", "B");
    });
    expect(forms!.submit(RULE)).toMatchObject({ name: "A", note: "B" });
  });
});

describe("form values", () => {
  const num: FormField = { name: "n", kind: "number", label: "N", min: 0, step: 5 };

  it("reads numbers with a point or a comma, and sends a number field's text as a number", () => {
    expect(readNumber(" 2,5 ")).toBe(2.5);
    expect(readNumber("x")).toBeUndefined();
    expect(sentValue(num, "10")).toBe(10);
    expect(sentValue(num, "")).toBeUndefined();
    expect(startValue({ ...num, value: 15 })).toBe("15");
  });

  it("checks steps, lengths, options and the most tags", () => {
    expect(checkField(num, "7")).toEqual({ code: "step", step: 5 });
    expect(checkField(num, "-5")).toEqual({ code: "atLeast", min: 0 });
    expect(checkField({ name: "t", kind: "text", label: "T", maxLength: 2 }, "abc")).toEqual({
      code: "length",
      count: 2,
    });
    const pick: FormField = { name: "s", kind: "select", label: "S", options: [{ value: "a", label: "A" }] };
    expect(checkField(pick, "b")).toEqual({ code: "option" });
    expect(checkField({ name: "g", kind: "tag", label: "G", max: 1 }, ["a", "b"])).toEqual({ code: "tags", count: 1 });
    expect(checkField({ ...num, required: true, disabled: true }, "")).toBeNull();
  });
});

describe("the system's look", () => {
  it.each<LookCase>([{ name: "form", block: RULE, want: "xb-form" }])(
    "$name draws with the system's classes and types no colour of its own",
    (look) => {
      expectSystemLook(look);
    },
  );
});
