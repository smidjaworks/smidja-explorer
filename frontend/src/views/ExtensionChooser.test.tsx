import { act, fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import type { ChooserPage, ChooserRow } from "../api";
import * as chooser from "../extensionchooser";
import type { ChooserFor } from "../extensionchooser";
import { ExtensionChooser } from "./ExtensionChooser";

vi.mock("../api", async (importOriginal) => {
  const { toApiError, failInto } = await import("../apiError");
  return {
    ...(await importOriginal<typeof import("../api")>()),
    toApiError,
    failInto,
    extensionChooseIn: vi.fn(),
    extensionChooserList: vi.fn(),
  };
});

const row = (more: Partial<ChooserRow> & Pick<ChooserRow, "key" | "name">): ChooserRow => ({
  kind: "folder",
  count: 0,
  file: 0,
  thumbV: "",
  detail: "",
  path: more.key,
  ...more,
});

const HANDS: ChooserPage = {
  pick: "file",
  scoped: true,
  held: true,
  folder: "Refs/hands",
  crumbs: ["Refs", "hands"],
  items: [
    row({ key: "Refs/hands/grip", name: "grip studies", count: 1284 }),
    row({
      key: ":1",
      name: "hand-study-01.jpg",
      kind: "file",
      file: 1,
      thumbV: "v1",
      path: "Refs/hands/hand-study-01.jpg",
    }),
    row({ key: ":2", name: "hand-study-02.jpg", kind: "file", file: 2, path: "Refs/hands/hand-study-02.jpg" }),
  ],
  folders: 1,
  files: 2,
  after: 0,
  value: "",
};

const FIELD: ChooserFor = {
  kept: () => "d1",
  form: "rule",
  field: "like",
  name: "Rule engine",
  label: "Like this picture",
  clearable: false,
};

/** Lets the answers Go has given in. */
const settled = (): Promise<void> => new Promise((resolve) => setTimeout(resolve, 0));

/** Opens a chooser and lets Go's first answer in; the chooser's answer is handed on in a box, so it is not awaited here. */
async function opened<T>(start: () => Promise<T>): Promise<{ answer: Promise<T> }> {
  const box: { answer?: Promise<T> } = {};
  await act(async () => {
    box.answer = start();
    await settled();
  });
  if (!box.answer) throw new Error("the chooser did not open");
  return { answer: box.answer };
}

const confirm = (): HTMLButtonElement => screen.getByRole<HTMLButtonElement>("button", { name: "Choose" });

beforeEach(() => {
  vi.mocked(api.extensionChooseIn).mockReset().mockResolvedValue(HANDS);
  vi.mocked(api.extensionChooserList).mockReset();
});

afterEach(() => {
  act(() => chooser.cancel());
});

describe("ExtensionChooser", () => {
  it("draws nothing while no chooser is open", () => {
    const { container } = render(<ExtensionChooser />);
    expect(container.innerHTML).toBe("");
  });

  it("is a dialog for the extension: the path from what it may see, the files' count, the rows, and what it is held to", async () => {
    render(<ExtensionChooser />);
    await opened(() => chooser.chooseFile(FIELD, undefined));
    const dialog = screen.getByRole("dialog", { name: "Choose a file" });
    expect(dialog.textContent).toContain("For Rule engine");
    const path = screen.getByRole("navigation", { name: "Where you are" });
    expect(path.textContent).toContain("Rule engine may see");
    expect(path.textContent).toContain("2 files");
    expect(screen.getByRole("group", { name: "Like this picture" })).toBeTruthy();
    expect(screen.getByRole("button", { name: /grip studies/ }).textContent).toContain("1,284");
    const thumb = screen.getByRole("button", { name: /hand-study-01/ }).querySelector("img");
    expect(thumb?.getAttribute("src")).toBe("/thumb/1?v=v1");
    expect(screen.getByRole("textbox", { name: "Find in hands" })).toBeTruthy();
    expect(dialog.textContent).toContain(
      "Only the folders Rule engine may see. Files your never-send rules hold back are not shown.",
    );
  });

  it("chooses a file: Choose is off until one is picked, and a folder picked leaves it off", async () => {
    render(<ExtensionChooser />);
    const { answer } = await opened(() => chooser.chooseFile(FIELD, undefined));
    expect(confirm().disabled).toBe(true);
    fireEvent.click(screen.getByRole("button", { name: /grip studies/ }));
    expect(confirm().disabled).toBe(true);
    fireEvent.click(screen.getByRole("button", { name: /hand-study-02/ }));
    expect(confirm().disabled).toBe(false);
    fireEvent.click(confirm());
    expect(await answer).toBe(2);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("has Clear at the start of its foot only for a field that may be cleared, and empties the field with it", async () => {
    render(<ExtensionChooser />);
    const plain = await opened(() => chooser.chooseFile(FIELD, 2));
    expect(screen.queryByRole("button", { name: "Clear" })).toBeNull();
    act(() => chooser.cancel());
    expect(await plain.answer).toBeNull();
    const { answer } = await opened(() => chooser.chooseFile({ ...FIELD, clearable: true }, 2));
    const names = screen.getAllByRole("button").map((b) => b.textContent);
    expect(names.indexOf("Clear")).toBeLessThan(names.indexOf("Cancel"));
    fireEvent.click(screen.getByRole("button", { name: "Clear" }));
    expect(await answer).toBeUndefined();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("opens a folder on a double click and chooses a file on one", async () => {
    render(<ExtensionChooser />);
    const { answer } = await opened(() => chooser.chooseFile(FIELD, undefined));
    vi.mocked(api.extensionChooserList).mockResolvedValue({ ...HANDS, folder: "Refs/hands/grip", items: [], files: 0 });
    await act(async () => {
      fireEvent.dblClick(screen.getByRole("button", { name: /grip studies/ }));
      await settled();
    });
    expect(api.extensionChooserList).toHaveBeenCalledWith(
      { dialog: "d1", form: "rule", field: "like" },
      { folder: "Refs/hands/grip", query: "", after: 0 },
    );
    expect(screen.getByText("No files here")).toBeTruthy();
    vi.mocked(api.extensionChooserList).mockResolvedValue(HANDS);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "hands" }));
      await settled();
    });
    fireEvent.dblClick(screen.getByRole("button", { name: /hand-study-01/ }));
    expect(await answer).toBe(1);
  });

  it("a folder field takes the open folder when none is picked; the library's top has no folder to take", async () => {
    const top: ChooserPage = {
      ...HANDS,
      pick: "folder",
      scoped: false,
      held: false,
      folder: "",
      crumbs: [],
      items: [row({ key: "Refs", name: "Refs", count: 12 })],
      folders: 1,
      files: 0,
    };
    vi.mocked(api.extensionChooseIn).mockResolvedValue(top);
    const { container } = render(<ExtensionChooser />);
    const { answer } = await opened(() => chooser.chooseFolder({ ...FIELD, field: "folder", label: "Folder" }, ""));
    expect(screen.getByRole("dialog", { name: "Choose a folder" })).toBeTruthy();
    const path = screen.getByRole("navigation", { name: "Where you are" });
    expect(path.textContent).toContain("Library");
    expect(path.textContent).toContain("1 folder");
    expect(screen.getByRole("textbox", { name: "Find in the library" })).toBeTruthy();
    expect(container.ownerDocument.querySelector(".ap-chooser__note")).toBeNull();
    expect(confirm().disabled).toBe(true);
    fireEvent.click(screen.getByRole("button", { name: /Refs/ }));
    fireEvent.click(confirm());
    expect(await answer).toBe("Refs");
  });

  it("says a read that failed in the app's words, and cancels with nothing chosen", async () => {
    const refusal = new Error("gone", { cause: { code: "not_found", reason: "folder_unknown", message: "no" } });
    vi.mocked(api.extensionChooseIn).mockRejectedValue(refusal);
    render(<ExtensionChooser />);
    const { answer } = await opened(() => chooser.chooseFile(FIELD, 7));
    expect(screen.getByRole("alert").textContent).toContain("Could not read this folder");
    expect(screen.getByRole("alert").textContent).toContain("This folder is no longer known");
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(await answer).toBeNull();
  });
});
