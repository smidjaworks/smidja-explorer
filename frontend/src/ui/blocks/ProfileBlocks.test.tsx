import { fireEvent, render, screen, waitFor } from "@testing-library/preact";
import { useState } from "preact/hooks";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import { drawBlocks, testHost, testTagInput, themeClasses } from "../../test/blockhost";
import type { BlockEnv } from "./env";
import type { ChooserAt } from "./host";
import { FileValueField, FolderValueField, TagValueField } from "./LibraryFields";
import type { Block, FormField } from "./types";
import { ViewBlocks } from "./ViewBlocks";

describe("files", () => {
  it("draws the files shown as small tiles in the viewer and says how many are not shown", () => {
    const { container } = drawBlocks([{ type: "files", refs: [101, 102, 999], size: "medium", hidden: 2 }]);
    expect(container.querySelector(".xb-tiles--small")).not.toBeNull();
    expect(container.querySelectorAll(".ap-tile")).toHaveLength(2);
    expect(container.querySelector(".ap-tile__name")).toBeNull();
    expect(container.textContent).toContain("3 files are not shown");
  });

  it("names the tiles in a tab at medium, and opens one with a double click, Enter or Space", () => {
    const host = testHost("tab");
    const { container } = drawBlocks([{ type: "files", refs: [101, 102], size: "medium" }], host);
    expect(container.querySelector(".xb-tiles--medium .ap-tile__name")?.textContent).toBe("knight_01.jpg");
    fireEvent.dblClick(container.querySelector(".ap-tile")!);
    expect(host.openFile).toHaveBeenCalledWith(101);
    fireEvent.keyDown(screen.getByRole("button", { name: "knight_02.jpg" }), { key: "Enter" });
    expect(host.openFile).toHaveBeenCalledWith(102);
    host.openFile.mockClear();
    fireEvent.keyDown(screen.getByRole("button", { name: "knight_01.jpg" }), { key: " " });
    expect(host.openFile).toHaveBeenCalledWith(101);
  });

  it("ticks files with select many and sends them with every press", () => {
    const host = testHost("tab");
    drawBlocks(
      [
        { type: "files", refs: [101, 102], select: "many", open: false },
        { type: "actions", items: [{ id: "tag", label: "Tag them" }] },
      ],
      host,
    );
    const tick = screen.getByRole("checkbox", { name: "Pick knight_02.jpg" });
    // Space on the tick ticks once, through its click; Enter on it opens nothing.
    fireEvent.keyDown(tick, { key: " " });
    fireEvent.click(tick);
    fireEvent.keyDown(screen.getByRole("group", { name: "knight_01.jpg" }), { key: " " });
    fireEvent.click(screen.getByRole("button", { name: "Tag them" }));
    expect(host.press).toHaveBeenCalledWith({ action: "tag", values: { files: [102, 101] }, key: "tag" });
    fireEvent.keyDown(tick, { key: "Enter" });
    fireEvent.keyDown(screen.getByRole("group", { name: "knight_01.jpg" }), { key: "Enter" });
    expect(host.openFile).not.toHaveBeenCalled();
    expect(screen.queryByRole("button", { name: "knight_01.jpg" })).toBeNull();
  });

  it("opens from a tile with ticks when the block opens, never from its tick", () => {
    const host = testHost("tab");
    drawBlocks([{ type: "files", refs: [101], select: "many" }], host);
    fireEvent.keyDown(screen.getByRole("checkbox", { name: "Pick knight_01.jpg" }), { key: "Enter" });
    expect(host.openFile).not.toHaveBeenCalled();
    fireEvent.keyDown(screen.getByRole("group", { name: "knight_01.jpg" }), { key: "Enter" });
    expect(host.openFile).toHaveBeenCalledWith(101);
  });

  it("drops a tick a patch took away, so it is not sent", () => {
    const host = testHost("tab");
    const actions: Block = { type: "actions", items: [{ id: "tag", label: "Tag them" }] };
    const { rerender } = render(
      <ViewBlocks blocks={[{ type: "files", refs: [101, 102], select: "many" }, actions]} host={host} />,
    );
    fireEvent.click(screen.getByRole("checkbox", { name: "Pick knight_01.jpg" }));
    fireEvent.click(screen.getByRole("checkbox", { name: "Pick knight_02.jpg" }));
    rerender(<ViewBlocks blocks={[{ type: "files", refs: [102], select: "many" }, actions]} host={host} />);
    fireEvent.click(screen.getByRole("button", { name: "Tag them" }));
    expect(host.press).toHaveBeenLastCalledWith({ action: "tag", values: { files: [102] }, key: "tag" });
  });

  it("is the same in both themes", () => {
    const seen = themeClasses([{ type: "files", refs: [101] }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper).toContain("ap-tile");
    expect(seen.inlineColour).toBe(false);
  });
});

describe("tags", () => {
  it("draws a library tag as its tag, another as suggested, with confidences; a press sends the action", () => {
    const host = testHost();
    const { container } = drawBlocks(
      [{ type: "tags", names: ["cat", "sleeping"], confidence: [0.94, 0.81], action: "add-tag" }],
      host,
    );
    expect(container.querySelectorAll(".ap-chip--suggested")).toHaveLength(2);
    expect(container.textContent).toContain("94");
    fireEvent.click(screen.getByRole("button", { name: "sleeping" }));
    expect(host.press).toHaveBeenCalledWith({
      action: "add-tag",
      values: { tag: "sleeping" },
      key: "add-tag@sleeping",
    });
  });

  it("sends nothing while a chip's or a swatch's press waits", () => {
    const host = testHost("viewer", { busy: new Set(["add-tag@cat", "pick@#6b7f93"]) });
    drawBlocks(
      [
        { type: "tags", names: ["cat"], action: "add-tag" },
        { type: "swatches", colours: [{ hex: "#6b7f93" }], action: "pick" },
      ],
      host,
    );
    fireEvent.click(screen.getByRole("button", { name: "cat" }));
    fireEvent.click(screen.getByTitle("#6b7f93"));
    expect(host.press).not.toHaveBeenCalled();
  });

  it("without an action opens a library tag's files, and a plain chip does nothing", () => {
    const host = testHost();
    const { container } = drawBlocks([{ type: "tags", names: ["cat", "unknown"] }], host);
    expect(container.querySelector(".ap-chip--tag")?.textContent).toContain("cat");
    fireEvent.click(screen.getByRole("button", { name: "Show files tagged cat" }));
    expect(host.openTag).toHaveBeenCalledWith("cat");
    expect(screen.queryByRole("button", { name: /unknown/ })).toBeNull();
  });

  it("is the same in both themes", () => {
    const seen = themeClasses([{ type: "tags", names: ["cat"] }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper).toContain("ap-chip");
  });
});

describe("swatches", () => {
  const block: Block = {
    type: "swatches",
    strip: true,
    colours: [
      { hex: "#6b7f93", share: 0.52 },
      { hex: "#8c7767", share: 0.31, label: "Warm grey" },
    ],
  };

  it("draws each colour with its code and share, and the strip; a press searches by it", () => {
    const host = testHost();
    const { container } = drawBlocks([block], host);
    expect(container.querySelector(".ap-strip")).not.toBeNull();
    expect(container.textContent).toContain("#6b7f93");
    fireEvent.click(screen.getByTitle("Search by #6b7f93"));
    expect(host.searchColour).toHaveBeenCalledWith("#6b7f93");
    expect(screen.getByTitle("Warm grey")).toBeTruthy();
  });

  it("with an action sends the colour", () => {
    const host = testHost();
    drawBlocks([{ type: "swatches", action: "pick", colours: [{ hex: "#e9e4dc" }] }], host);
    fireEvent.click(screen.getByTitle("#e9e4dc"));
    expect(host.press).toHaveBeenCalledWith({ action: "pick", values: { colour: "#e9e4dc" }, key: "pick@#e9e4dc" });
  });

  it("is the same in both themes; the colour is the one value from data", () => {
    const seen = themeClasses([{ type: "swatches", colours: [{ hex: "#6b7f93" }] }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper).toContain("ap-swatch");
  });
});

/** The env the fields are drawn with, from a test host. */
function fieldEnv(more: Parameters<typeof testHost>[1] = {}): BlockEnv {
  return {
    ...testHost("dialog", more),
    nested: false,
    drawInner: () => <></>,
    folded: (_id: string, start: boolean) => start,
    setFold: () => undefined,
    pickedFiles: [],
    pickFiles: () => undefined,
    pickedItems: [],
    pickItems: () => undefined,
    forms: {
      value: () => undefined,
      change: () => undefined,
      error: () => undefined,
      submit: () => null,
      loose: () => null,
      focus: null,
      focused: () => undefined,
    },
  };
}

/** A field kept by a parent, as the form will keep it. */
function Kept<V>({ start, draw }: { start: V; draw: (value: V, set: (v: V) => void) => JSX.Element }): JSX.Element {
  const [value, set] = useState<V>(start);
  return draw(value, set);
}

describe("library fields", () => {
  const tagField: FormField = { name: "tags", kind: "tag", label: "Tag what is found with", max: 2 };

  it("adds the names the app's tag field gives, a library tag the view never named too, up to max", () => {
    const env = fieldEnv({ tagInput: testTagInput });
    const onChange = vi.fn<(v: readonly string[]) => void>();
    const { rerender } = render(<TagValueField field={tagField} value={["to check"]} onChange={onChange} env={env} />);
    const box = screen.getByRole<HTMLInputElement>("textbox", { name: "Tag what is found with" });
    box.value = "dog";
    fireEvent.keyDown(box, { key: "Enter" });
    expect(onChange).toHaveBeenCalledWith(["to check", "dog"]);
    rerender(<TagValueField field={tagField} value={["to check", "dog"]} onChange={onChange} env={env} />);
    box.value = "cat";
    fireEvent.keyDown(box, { key: "Enter" });
    expect(onChange).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: "Remove to check" }));
    expect(onChange).toHaveBeenLastCalledWith(["dog"]);
  });

  it("keeps a tag field read only without the app's tag field, with its error", () => {
    render(
      <TagValueField field={tagField} value={["cat"]} onChange={() => undefined} error="Too many." env={fieldEnv()} />,
    );
    expect(screen.getByText("Too many.")).toBeTruthy();
    expect(screen.getByText("cat")).toBeTruthy();
  });

  it("draws a disabled tag field as a disabled Field, its chips not removable, never the app's tag field", () => {
    const env = fieldEnv({ tagInput: testTagInput });
    const { container } = render(
      <TagValueField field={{ ...tagField, disabled: true }} value={["cat"]} onChange={() => undefined} env={env} />,
    );
    const box = container.querySelector("input");
    expect(box?.disabled).toBe(true);
    expect(box?.readOnly).toBe(false);
    expect(screen.queryByRole("button", { name: "Remove cat" })).toBeNull();
  });

  it("chooses a folder through the app's chooser, held to the extension's folders", async () => {
    const chooseFolder = vi
      .fn<(at: ChooserAt, current: string) => Promise<string | null>>()
      .mockResolvedValue("Refs/anatomy");
    const env = fieldEnv({ chooseFolder });
    render(
      <Kept<string>
        start=""
        draw={(value, set) => (
          <FolderValueField
            form="rule"
            field={{ name: "folder", kind: "folder", label: "Folder" }}
            value={value}
            onChange={set}
            env={env}
          />
        )}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Choose a folder" }));
    expect(chooseFolder).toHaveBeenCalledWith({ form: "rule", field: "folder", label: "Folder", clearable: false }, "");
    await waitFor(() => expect(screen.getByRole("button", { name: "Refs/anatomy" })).toBeTruthy());
    expect(screen.getByRole("group", { name: "Folder" })).toBeTruthy();
    // Optional and holding a value: its chooser offers Clear, and a clear empties it.
    chooseFolder.mockResolvedValue("");
    fireEvent.click(screen.getByRole("button", { name: "Refs/anatomy" }));
    expect(chooseFolder).toHaveBeenLastCalledWith(
      { form: "rule", field: "folder", label: "Folder", clearable: true },
      "Refs/anatomy",
    );
    await waitFor(() => expect(screen.getByRole("button", { name: "Choose a folder" })).toBeTruthy());
  });

  it("chooses a file of the library and shows its name; an error under it", async () => {
    const chooseFile = vi
      .fn<(at: ChooserAt, current: number | undefined) => Promise<number | undefined | null>>()
      .mockResolvedValue(102);
    const env = fieldEnv({ chooseFile });
    render(
      <Kept<number | undefined>
        start={undefined}
        draw={(value, set) => (
          <FileValueField
            form="rule"
            field={{ name: "file", kind: "file", label: "Picture" }}
            value={value}
            onChange={set}
            error="Choose a picture."
            env={env}
          />
        )}
      />,
    );
    const group = screen.getByRole("group", { name: "Picture" });
    expect(document.getElementById(group.getAttribute("aria-describedby") ?? "")?.textContent).toBe(
      "Choose a picture.",
    );
    fireEvent.click(screen.getByRole("button", { name: "Choose a file" }));
    await waitFor(() => expect(screen.getByRole("button", { name: "knight_02.jpg" })).toBeTruthy());
    expect(chooseFile).toHaveBeenCalledWith(
      { form: "rule", field: "file", label: "Picture", clearable: false },
      undefined,
    );
  });

  it("offers no Clear for a required field that holds a value", () => {
    const chooseFile = vi.fn<(at: ChooserAt, current: number | undefined) => Promise<number | undefined | null>>();
    const env = fieldEnv({ chooseFile: chooseFile.mockResolvedValue(null) });
    const field: FormField = { name: "file", kind: "file", label: "Picture", required: true };
    render(<FileValueField form="rule" field={field} value={7} onChange={() => undefined} env={env} />);
    fireEvent.click(screen.getByRole("button"));
    expect(chooseFile).toHaveBeenCalledWith({ form: "rule", field: "file", label: "Picture", clearable: false }, 7);
  });

  it("says a field not chosen yet in mute with the view's placeholder, and a chosen file's folder as its hint", () => {
    const file = (ref: number): { name: string; folder: string } | undefined =>
      ref === 7 ? { name: "hand-study-03.jpg", folder: "Refs/anatomy/hands" } : undefined;
    const env = fieldEnv({ file, chooseFile: () => Promise.resolve(null) });
    const field: FormField = { name: "like", kind: "file", label: "Like this picture", placeholder: "Any picture" };
    const { rerender } = render(
      <FileValueField form="rule" field={field} value={undefined} onChange={() => undefined} env={env} />,
    );
    const empty = screen.getByRole("button", { name: "Any picture" });
    expect(empty.querySelector(".ap-picker__value")?.className).toBe("ap-picker__value is-empty");
    expect(empty.title).toBe("");
    rerender(<FileValueField form="rule" field={field} value={7} onChange={() => undefined} env={env} />);
    const chosen = screen.getByRole("button", { name: "hand-study-03.jpg" });
    expect(chosen.querySelector(".ap-picker__value")?.className).toContain("ap-mono");
    expect(chosen.title).toBe("Refs/anatomy/hands/hand-study-03.jpg");
    expect(screen.getByText("In Refs/anatomy/hands")).toBeTruthy();
  });

  it("draws a library tag added with create as its tag, a new name as suggested", () => {
    const env = fieldEnv({ tagInput: testTagInput });
    const field: FormField = { ...tagField, create: true, max: 5 };
    render(
      <Kept<readonly string[]>
        start={[]}
        draw={(value, set) => <TagValueField field={field} value={value} onChange={set} env={env} />}
      />,
    );
    const box = screen.getByRole<HTMLInputElement>("textbox", { name: "Tag what is found with" });
    box.value = "dog";
    fireEvent.keyDown(box, { key: "Enter" });
    expect(screen.getByText("dog").closest(".ap-chip")?.classList.contains("ap-chip--tag")).toBe(true);
  });

  it("says when a chooser fails, and is disabled where the place has none", async () => {
    const chooseFolder = vi
      .fn<(at: ChooserAt, current: string) => Promise<string | null>>()
      .mockRejectedValue(new Error("gone"));
    const field: FormField = { name: "folder", kind: "folder", label: "Folder" };
    const { unmount } = render(
      <FolderValueField
        form="rule"
        field={field}
        value=""
        onChange={() => undefined}
        env={fieldEnv({ chooseFolder })}
      />,
    );
    const picker = screen.getByRole("button", { name: "Choose a folder" });
    // It opens the app's chooser, a dialog: no menu popup to announce.
    expect(picker.hasAttribute("aria-haspopup")).toBe(false);
    expect(picker.hasAttribute("aria-expanded")).toBe(false);
    fireEvent.click(picker);
    await waitFor(() => expect(screen.getByText("The chooser could not be opened. Try again.")).toBeTruthy());
    unmount();
    render(<FolderValueField form="rule" field={field} value="" onChange={() => undefined} env={fieldEnv()} />);
    expect(screen.getByRole("button", { name: "Choose a folder" })).toHaveProperty("disabled", true);
  });
});
