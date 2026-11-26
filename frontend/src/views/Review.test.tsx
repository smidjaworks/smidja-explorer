// The review screen as it is drawn (design board 4), over a fake API: the
// sidebar row that opens its tab, the box "All N" and the ticked buttons,
// the question before more than 100 files, the keys, and nothing to review.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { reviewFiles, reviewGroup } from "../test/fakeReview";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const ids = (from: number, count: number): number[] => Array.from({ length: count }, (_, i) => from + i);

/** The app with "portrait" suggested on `count` files, the sidebar, the screen and the toast drawn. */
async function started(count: number) {
  const app = await startedApp();
  if (count > 0) {
    app.fake.review.groups.set("suggested", [
      reviewGroup("suggested", "30", { tags: [30], name: "portrait", files: count }),
    ]);
    app.fake.review.files.set("suggested:30", reviewFiles(ids(1000, count)));
  }
  await vi.waitFor(() => expect(app.s.info.value).not.toBeNull());
  const review = await import("../review");
  const tabs = await import("../tabs");
  tabs.start(app.s.info.value);
  review.listen();
  const { Sidebar } = await import("./Sidebar");
  const { Review } = await import("./Review");
  const { Notice } = await import("./Notice");
  render(
    <>
      <Sidebar />
      <Review />
      <Notice />
    </>,
  );
  return { ...app, review, tabs };
}

/** Opens the tab from the sidebar and waits for the group. */
async function open(count: number): Promise<void> {
  fireEvent.click(await screen.findByRole("button", { name: /To review/ }));
  await screen.findByRole("button", { name: `Confirm ${count} ticked` });
}

describe("the review screen", () => {
  it("opens from the sidebar row with the count, every file ticked", async () => {
    await started(5);
    await open(5);
    const all = screen.getByRole("checkbox", { name: "All 5" });
    expect(all).toHaveProperty("checked", true);
  });

  it("makes All N mixed when a file is unticked, and says the unticked stay suggested", async () => {
    const { review } = await started(5);
    await open(5);
    review.toggleTick(1002);
    await screen.findByRole("button", { name: "Confirm 4 ticked" });
    expect(screen.getByRole("checkbox", { name: "All 5" }).getAttribute("aria-checked")).toBe("mixed");
    expect(screen.getByText("1 unticked stays suggested")).toBeTruthy();
  });

  it("confirms the ticked files with A and says so in a toast", async () => {
    const { api } = await started(5);
    await open(5);
    fireEvent.keyDown(window, { key: "a" });
    await screen.findByText("portrait confirmed on 5 files");
    expect(api.confirmTag).toHaveBeenCalledTimes(1);
  });

  it("asks before rejecting more than 100 files, and Cancel sends nothing", async () => {
    const { api } = await started(377);
    await open(377);
    fireEvent.click(screen.getByRole("button", { name: "Reject 377 ticked" }));
    await screen.findByText('Reject "portrait" on 377 files?');
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(api.rejectTag).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Reject 377 ticked" }));
    fireEvent.click(await screen.findByRole("button", { name: "Reject on 377 files" }));
    await vi.waitFor(() => expect(api.rejectTag).toHaveBeenCalledTimes(1));
  });

  it("shows the files in the subtitle, the group's percentage and where its files were found", async () => {
    const app = await started(0);
    const files = [
      ...reviewFiles(ids(1000, 3), 0.9, ["sidecar"]),
      ...reviewFiles([1003], 0.7, ["filename", "sidecar"]),
    ];
    app.fake.review.groups.set("suggested", [
      reviewGroup("suggested", "30", { tags: [30], name: "portrait", files: 4, score: 0.85 }),
    ]);
    app.fake.review.files.set("suggested:30", files);
    app.review.recount();
    await open(4);
    expect(screen.getByText("Tags found beside and inside 4 files in the library folders")).toBeTruthy();
    expect(screen.getByText("85%")).toBeTruthy();
    expect(screen.getByText(/Found from: sidecar on 4, file name on 1\./)).toBeTruthy();
  });

  it("lists new names with their kind and site", async () => {
    const app = await started(0);
    app.fake.review.groups.set("unresolved", [
      reviewGroup("unresolved", "neko", {
        name: "neko",
        type: "character",
        files: 2,
        site: "pixiv",
        siteName: "Pixiv",
      }),
      reviewGroup("unresolved", "inu", { name: "inu", files: 1 }),
    ]);
    app.fake.review.files.set("unresolved:neko", reviewFiles([7, 8]));
    app.fake.review.files.set("unresolved:inu", reviewFiles([9]));
    app.review.recount();
    fireEvent.click(await screen.findByRole("button", { name: /To review/ }));
    await app.review.setKind("unresolved");
    await screen.findByText("Name as found");
    expect(screen.getByText("Pixiv")).toBeTruthy();
    expect(screen.getByText("Not known")).toBeTruthy();
  });

  it("shows no sidebar row while nothing waits, and the empty state in the tab", async () => {
    const { tabs } = await started(0);
    expect(screen.queryByRole("button", { name: /To review/ })).toBeNull();
    tabs.openReview();
    await screen.findByText("Nothing to review");
  });
});
