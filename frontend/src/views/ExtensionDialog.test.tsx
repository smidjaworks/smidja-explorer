import { act, fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import type { ExtensionActReply, ExtensionRan } from "../api";
import { dialogPlace, openDialog, openFrom } from "../extensiondialog";
import * as searchfield from "../searchfield";
import type { View } from "../ui/blocks/types";
import { ExtensionDialog } from "./ExtensionDialog";

vi.mock("../api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api")>();
  return {
    ...actual,
    rows: vi.fn(() => Promise.resolve([])),
    extensionDialog: vi.fn(),
    extensionAct: vi.fn(),
    closeExtensionDialog: vi.fn(() => Promise.resolve()),
  };
});
vi.mock("../notice", () => ({ say: vi.fn() }));
vi.mock("../searchfield", () => ({ typeText: vi.fn(), enter: vi.fn() }));

const VIEW: View = {
  id: "new-rule",
  title: "New rule",
  blocks: [
    { type: "form", id: "rule", fields: [{ name: "name", kind: "text", label: "Name" }] },
    { type: "section", id: "more", title: "More", open: false, blocks: [{ type: "text", text: "Inside." }] },
    { type: "notice", id: "preview", text: "Check the rule first." },
    {
      type: "actions",
      align: "end",
      items: [
        { id: "cancel", label: "Back" },
        { id: "save", label: "Save rule", variant: "primary" },
      ],
    },
  ],
};

const RAN: ExtensionRan = {
  run: "r1",
  extension: "rules",
  command: "new-rule",
  state: "done",
  done: 1,
  calls: 1,
  files: 0,
  failure: "",
  code: "",
  message: "",
  toast: "",
  openSearch: "",
  openFile: 0,
  hasView: true,
  dialog: "r1",
  written: { added: 0, removed: 0, files: 0, made: [], claims: 0, step: 0 },
  refused: [],
};

const reply = (over: Partial<ExtensionActReply>): ExtensionActReply => ({
  checks: {},
  failure: "",
  code: "",
  message: "",
  misfit: "",
  view: null,
  patch: [],
  close: false,
  errors: {},
  toast: "",
  openSearch: "",
  openFile: 0,
  knownTags: [],
  written: { added: 0, removed: 0, files: 0, made: [], claims: 0, step: 0 },
  refused: [],
  ...over,
});

describe("an extension's dialog", () => {
  beforeEach(async () => {
    vi.mocked(api.extensionDialog).mockResolvedValue({
      dialog: "r1",
      extension: "rules",
      command: "new-rule",
      view: VIEW,
    });
    await openFrom(RAN);
  });

  it("opens from the run's end with the foot as its buttons; a patch keeps the values typed and the folds", async () => {
    render(<ExtensionDialog />);
    expect(screen.getByRole("dialog", { name: "New rule" })).toBeTruthy();
    fireEvent.input(screen.getByLabelText("Name"), { target: { value: "anatomy" } });
    fireEvent.click(screen.getByRole("button", { name: /More/ }));
    expect(screen.getByText("Inside.")).toBeTruthy();
    vi.mocked(api.extensionAct).mockResolvedValue(
      reply({ patch: [{ id: "preview", block: { type: "text", id: "preview", text: "Would tag 2." } }] }),
    );
    await act(() => {
      fireEvent.click(screen.getByRole("button", { name: "Save rule" }));
    });
    expect(api.extensionAct).toHaveBeenCalledWith({
      dialog: "r1",
      view: "new-rule",
      action: "save",
      values: { "rule.name": "anatomy" },
    });
    await screen.findByText("Would tag 2.");
    expect(screen.getByLabelText<HTMLInputElement>("Name").value).toBe("anatomy");
    expect(screen.getByText("Inside.")).toBeTruthy();
  });

  it("closes on a reply's close; Escape closes and sends nothing", async () => {
    render(<ExtensionDialog />);
    vi.mocked(api.extensionAct).mockResolvedValue(reply({ close: true }));
    await act(() => {
      fireEvent.click(screen.getByRole("button", { name: "Back" }));
    });
    await vi.waitFor(() => expect(openDialog.value).toBeNull());
    await openFrom(RAN);
    await act(() => {
      fireEvent(screen.getByRole("dialog"), new Event("cancel", { cancelable: true }));
    });
    expect(openDialog.value).toBeNull();
    expect(api.closeExtensionDialog).toHaveBeenCalledWith("r1");
  });

  it("shows a failure over the foot with Try again", async () => {
    render(<ExtensionDialog />);
    vi.mocked(api.extensionAct).mockResolvedValue(reply({ failure: "timed_out" }));
    await act(() => {
      fireEvent.click(screen.getByRole("button", { name: "Save rule" }));
    });
    expect(await screen.findByText(/could not answer/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Try again" })).toBeTruthy();
  });

  it("counts the names the view's check found in the library as known tags", async () => {
    dialogPlace.show({ ...VIEW, blocks: [{ type: "tags", names: ["dog"] }, ...VIEW.blocks], knownTags: ["dog"] });
    render(<ExtensionDialog />);
    expect(await screen.findByRole("button", { name: /dog/ })).toBeTruthy();
  });

  it("keeps the same dialog open when a reply brings a view of another id, its blocks started over", async () => {
    render(<ExtensionDialog />);
    const before = screen.getByRole("dialog");
    fireEvent.click(screen.getByRole("button", { name: /More/ }));
    vi.mocked(api.extensionAct).mockResolvedValue(reply({ view: { ...VIEW, id: "step-2", title: "Step 2" } }));
    await act(() => {
      fireEvent.click(screen.getByRole("button", { name: "Save rule" }));
    });
    await screen.findByRole("dialog", { name: "Step 2" });
    expect(screen.getByRole("dialog")).toBe(before);
    expect(screen.queryByText("Inside.")).toBeNull();
  });

  it("closes before it opens the search a reply asks for", async () => {
    render(<ExtensionDialog />);
    let openWhenTyped: unknown = "not typed";
    vi.mocked(searchfield.typeText).mockImplementation(() => (openWhenTyped = openDialog.value));
    vi.mocked(api.extensionAct).mockResolvedValue(reply({ openSearch: "tag:dog" }));
    await act(() => {
      fireEvent.click(screen.getByRole("button", { name: "Save rule" }));
    });
    await vi.waitFor(() => expect(searchfield.typeText).toHaveBeenCalledWith("tag:dog"));
    expect(openWhenTyped).toBeNull();
    expect(api.closeExtensionDialog).toHaveBeenCalledWith("r1");
  });
});
