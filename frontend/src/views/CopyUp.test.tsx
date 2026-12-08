// Copy files from subfolders as it is drawn (design board 55), over a fake
// API: the plan to confirm with the answer for taken names, nothing to copy,
// and the look shown only when it takes a while.

import { fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import * as cu from "../copyup";
import { controlsOf } from "../test/fakeApi";
import { CopyUpDialogs } from "./CopyUp";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const fake = controlsOf(api);
const button = (name: string): HTMLElement => screen.getByRole("button", { name });

beforeEach(() => {
  fake.reset();
  cu.now.value = null;
  cu.taken.value = "ask";
  cu.listen();
});

describe("copy files from subfolders", () => {
  it("shows the plan and copies with the answer chosen ahead", async () => {
    render(<CopyUpDialogs />);
    await cu.begin({ id: 7, name: "Shenhe" });
    expect(screen.getByText("Copy 10 files into Shenhe?")).toBeDefined();
    expect(screen.getByText("12 files in 3 subfolders, at every level")).toBeDefined();
    expect(screen.getByText("2 already in Shenhe: the same size and MD5")).toBeDefined();
    expect(screen.getByText("4 by other files")).toBeDefined();
    expect(screen.getByText("1 excluded subfolder")).toBeDefined();
    fireEvent.click(screen.getByRole("radio", { name: "Keep both" }));
    fireEvent.click(button("Copy 10 files"));
    await vi.waitFor(() => expect(api.copyUp).toHaveBeenCalledWith(1, "keep_both"));
    expect(cu.now.value).toBeNull();
    expect(cu.subfoldersOf(41)).toBe(3);
  });

  it("says when there is nothing to copy, and why", async () => {
    fake.fileWork.copyUp = { ...fake.fileWork.copyUp, copy: 0, found: 0, same: 0 };
    render(<CopyUpDialogs />);
    await cu.begin({ id: 7, name: "Poses" });
    expect(screen.getByText("Nothing to copy into Shenhe")).toBeDefined();
    expect(screen.getByText("Its subfolders hold no files, or only excluded and hidden ones.")).toBeDefined();
    fireEvent.click(button("Close"));
    expect(cu.now.value).toBeNull();
    expect(api.copyUp).not.toHaveBeenCalled();
  });

  it("shows the look only after a second, with its progress, and Stop asks Go to stop", async () => {
    vi.useFakeTimers();
    try {
      let answer: (p: api.CopyUpPlan) => void = () => undefined;
      vi.mocked(api.copyUpPlan).mockImplementationOnce(() => new Promise((ok) => (answer = ok)));
      render(<CopyUpDialogs />);
      const looking = cu.begin({ id: 7, name: "Shenhe" });
      fake.lookProgress({ rev: 1, done: 3, total: 12 });
      expect(screen.queryByText("Looking through Shenhe's subfolders")).toBeNull();
      await vi.advanceTimersByTimeAsync(cu.SHOW_AFTER_MS);
      expect(screen.getByText("Looking through Shenhe's subfolders")).toBeDefined();
      expect(screen.getByText("3 of 12 files")).toBeDefined();
      fireEvent.click(button("Stop"));
      expect(api.stopCopyUpPlan).toHaveBeenCalled();
      answer(fake.fileWork.copyUp);
      await looking;
    } finally {
      vi.useRealTimers();
    }
  });
});
