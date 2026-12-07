// Review while it holds still and when its find finds nothing (board 4,
// round C), over a fake API: the banner that says how many of the kind
// shown arrived since the list was read, once the count held still for 5
// seconds, and "Show them"; the empty filtered list's three texts, each with
// the button that clears what is to blame.

import { act, fireEvent, render, screen, within } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { reviewFiles, reviewGroup } from "../test/fakeReview";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

afterEach(() => {
  vi.useRealTimers();
});

const ids = (from: number, count: number): number[] => Array.from({ length: count }, (_, i) => from + i);

/** The app with "portrait" suggested on 5 files and the screen drawn, its tab open. */
async function opened() {
  const app = await startedApp();
  app.fake.review.groups.set("suggested", [reviewGroup("suggested", "30", { tags: [30], name: "portrait", files: 5 })]);
  app.fake.review.files.set("suggested:30", reviewFiles(ids(1000, 5)));
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const review = await import("../review");
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  review.listen();
  (await import("../liveevents")).listenToTopics();
  const { Sidebar } = await import("./Sidebar");
  const { Review } = await import("./Review");
  render(
    <>
      <Sidebar />
      <Review />
    </>,
  );
  fireEvent.click(await screen.findByRole("button", { name: /To review/ }));
  await screen.findByRole("button", { name: "Confirm 5 ticked" });
  return { ...app, review };
}

type Opened = Awaited<ReturnType<typeof opened>>;

/** The merge suggests "rim light" on `count` more files, and Go says so in counts.changed. */
function arrive(app: Opened, count: number): void {
  const list = app.fake.review.groups.get("suggested") ?? [];
  const rim = reviewGroup("suggested", "31", { tags: [31], name: "rim light", files: count });
  app.fake.review.groups.set("suggested", [...list.filter((g) => g.key !== "31"), rim]);
  app.fake.review.files.set("suggested:31", reviewFiles(ids(2000, count)));
  act(() => app.fake.reviewCount());
}

const banner = (): HTMLElement | null => screen.queryByText(/since this list was read/);

describe("what arrives while the list holds still", () => {
  it("says how many arrived once the count held still for 5 seconds, and grows in place after", async () => {
    const app = await opened();
    vi.useFakeTimers();
    arrive(app, 2);
    act(() => void vi.advanceTimersByTime(4000));
    arrive(app, 3); // the merge goes on: the wait starts again
    act(() => void vi.advanceTimersByTime(4000));
    expect(banner()).toBeNull();
    act(() => void vi.advanceTimersByTime(1000));
    expect(banner()?.textContent).toBe("3 new suggestions since this list was read.");
    expect(screen.queryByRole("row", { name: /rim light/ })).toBeNull();
    arrive(app, 4);
    expect(banner()?.textContent).toBe("4 new suggestions since this list was read.");
  });

  it("reads the list again on Show them, keeping the group shown, and the banner goes", async () => {
    const app = await opened();
    vi.useFakeTimers();
    arrive(app, 3);
    act(() => void vi.advanceTimersByTime(5000));
    vi.useRealTimers();
    const box = banner()?.closest(".ap-banner");
    if (!(box instanceof HTMLElement)) throw new Error("no banner");
    fireEvent.click(within(box).getByRole("button", { name: "Show them" }));
    await screen.findByRole("row", { name: /rim light/ });
    expect(banner()).toBeNull();
    expect(app.review.current()?.key).toBe("30");
  });

  it("ticks the files new to the group shown on Show them, as a fresh list, and leaves unticked what the owner unticked", async () => {
    const app = await opened();
    act(() => app.review.toggleTick(1001));
    await screen.findByRole("button", { name: "Confirm 4 ticked" });
    vi.useFakeTimers();
    app.fake.review.groups.set("suggested", [
      reviewGroup("suggested", "30", { tags: [30], name: "portrait", files: 8 }),
    ]);
    app.fake.review.files.set("suggested:30", reviewFiles(ids(1000, 8)));
    act(() => app.fake.reviewCount());
    act(() => void vi.advanceTimersByTime(5000));
    vi.useRealTimers();
    const box = banner()?.closest(".ap-banner");
    if (!(box instanceof HTMLElement)) throw new Error("no banner");
    fireEvent.click(within(box).getByRole("button", { name: "Show them" }));
    await screen.findByRole("button", { name: "Confirm 7 ticked" });
    expect(app.review.tickedFiles()).toEqual([1000, 1002, 1003, 1004, 1005, 1006, 1007]);
  });

  it("leaves the files new to the group unticked when it is read again for another reason", async () => {
    const app = await opened();
    app.fake.review.files.set("suggested:30", reviewFiles(ids(1000, 7)));
    await app.review.load();
    expect(app.review.tickedFiles()).toEqual(ids(1000, 5));
  });

  it("counts only the kind shown", async () => {
    const app = await opened();
    vi.useFakeTimers();
    app.fake.review.groups.set("unsure", [reviewGroup("unsure", "40", { tags: [40], name: "hat", files: 6 })]);
    act(() => app.fake.reviewCount());
    act(() => void vi.advanceTimersByTime(6000));
    expect(banner()).toBeNull();
  });
});

describe("the empty filtered list", () => {
  /** The empty state where the groups would be. */
  const empty = async (title: string): Promise<HTMLElement> => {
    const heading = await screen.findByText(title, { selector: ".ap-empty__title" });
    const box = heading.closest(".ap-empty");
    if (!(box instanceof HTMLElement)) throw new Error("no empty state");
    return box;
  };

  it("with the find only: what was looked for, what the find looks at, and Clear the find", async () => {
    const { review } = await opened();
    review.findText("miku");
    const box = await empty('No tag matches "miku"');
    expect(box.querySelector(".ap-empty__body")?.textContent).toBe(
      "The find looks at the names of the tags, their other names, and the series proposed.",
    );
    fireEvent.click(within(box).getByRole("button", { name: "Clear the find" }));
    await screen.findByRole("button", { name: "Confirm 5 ticked" });
  });

  it("with a filter only: the filter named by its button's words, and Clear the filters", async () => {
    const { review } = await opened();
    await review.setFilter("type", "character");
    const box = await empty("Nothing to review with these filters");
    expect(box.querySelector(".ap-empty__body")?.textContent).toBe('Filter on: Kind "Character".');
    fireEvent.click(within(box).getByRole("button", { name: "Clear the filters" }));
    await screen.findByRole("button", { name: "Confirm 5 ticked" });
    expect(review.filtersShown()).toEqual({ type: "", site: "", from: "" });
  });

  it("with both: the find's text, the filters still on, and Clear the find first", async () => {
    const { review } = await opened();
    await review.setFilter("type", "character");
    review.findText("miku");
    const box = await empty('No tag matches "miku"');
    expect(box.querySelector(".ap-empty__body")?.textContent).toBe(
      'The find looks at the names of the tags, their other names, and the series proposed. Filter still on: Kind "Character".',
    );
    fireEvent.click(within(box).getByRole("button", { name: "Clear the find" }));
    await empty("Nothing to review with these filters");
    expect(review.findShown()).toBe("");
    await review.clearFilters();
  });
});
