// The dialog of an update that is ready (board 120, 7): a refused Restart
// and install is told in the dialog, where it was pressed.

import { fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import { updateStatusOf } from "../test/fakeApi";
import * as up from "../updates";
import { UpdateDialogs } from "./UpdateDialogs";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** A version downloaded and checked. */
function ready(): api.UpdateStatus {
  const st = updateStatusOf({
    on: true,
    found: {
      version: "1.1.0",
      name: "",
      notes: "",
      pageUrl: "https://example.invalid",
      publishedMs: 0,
      size: 48,
      file: "setup-1.1.0.exe",
    },
  });
  return { ...st, download: { ...st.download, state: "ready" } };
}

const restart = (): HTMLElement => screen.getByRole("button", { name: "Restart and install" });

describe("the dialog of a ready update", () => {
  beforeEach(() => {
    up.status.value = ready();
    up.open("ready");
  });

  it("says why Restart and install was refused, and stays", async () => {
    vi.mocked(api.installUpdate).mockRejectedValueOnce(new Error("no"));
    render(<UpdateDialogs />);
    fireEvent.click(restart());
    expect((await screen.findByRole("alert")).textContent).toMatch(/^Something went wrong./);
    expect(up.dialog.value).toBe("ready");
    expect(restart().getAttribute("aria-busy")).toBeNull();
  });

  it("shows no refusal of an earlier step", () => {
    up.refused.value = { code: "internal", message: "earlier" };
    up.open("ready");
    render(<UpdateDialogs />);
    expect(screen.queryByRole("alert")).toBeNull();
  });
});
