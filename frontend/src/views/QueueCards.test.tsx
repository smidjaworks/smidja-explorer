// The Queue's cards and summary strip (board 61) over a fake API: one card
// per kind in its group, Pause on a kind and a pressed Resume in its place, Run
// now on a held card, the models' one pause on their heading, "since" on
// paused and held cards, the question before overriding the battery or a
// full-screen program, and the four facts.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const since = new Date().setHours(9, 40, 0, 0);
const sent = [
  { kind: "scan", lastMs: 1 },
  { kind: "thumbnail", state: "working", done: 380, total: 2410, failed: 9 },
  {
    kind: "describe",
    model: "siglip2-so400m",
    role: "embedder:image",
    state: "held",
    reason: "gpu_busy",
    done: 41,
    total: 150,
    sinceMs: since,
  },
  { kind: "lookalike", lastMs: 1 },
  { kind: "check", lastMs: 1, reason: "passed" },
];

/** The strip, the queue and the toast, with the lines and the background work started, the Queue open. */
async function drawn() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  const fake = controlsOf(api);
  fake.reset();
  const s = await import("../state");
  const tabs = await import("../tabs");
  const jobs = await import("../jobs");
  s.start(tabs.start);
  jobs.start();
  (await import("../queuelines")).start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  await (await import("../modelnames")).load();
  const { WindowStrip } = await import("./WindowStrip");
  const { Queue } = await import("./Queue");
  const { Notice } = await import("./Notice");
  render(
    <>
      <WindowStrip />
      <Queue />
      <Notice />
    </>,
  );
  tabs.openQueue();
  fake.lines(1, sent);
  await screen.findByRole("region", { name: "Thumbnails and embedded metadata" });
  return { api, fake };
}

const card = (name: string): HTMLElement => screen.getByRole("region", { name });

describe("the Queue's cards", () => {
  it("draws one card per kind in its group, with its state, count, bar and failures", async () => {
    await drawn();
    const thumbs = card("Thumbnails and embedded metadata");
    expect(within(thumbs).getByText("Working")).toBeTruthy();
    expect(within(thumbs).getByText("380 of 2,410")).toBeTruthy();
    expect(within(thumbs).getByRole("progressbar")).toBeTruthy();
    expect(within(thumbs).getByRole("button", { name: "9 failed" })).toBeTruthy();
    expect(thumbs.closest(".queue__cards")).toBeTruthy();
    // Folder scans and the library check have no pause of their own.
    expect(within(card("Folder scans")).queryByRole("button")).toBeNull();
  });

  it("pauses one kind from its card, which then says since when, and resumes it now with a toast", async () => {
    const { api, fake } = await drawn();
    const pause = within(card("Look-alike groups")).getByRole("button", { name: "Pause" });
    expect(within(card("Look-alike groups")).getByText("Up to date")).toBeTruthy();
    expect(pause.getAttribute("aria-pressed")).toBe("false");
    expect(pause.getAttribute("title")).toBe("Keeps new work of this kind from starting until you resume it");
    fireEvent.click(pause);
    expect(api.pauseKind).toHaveBeenCalledWith("lookalike");
    await vi.waitFor(() => expect(within(card("Look-alike groups")).getByText("Paused until you resume")).toBeTruthy());
    fake.lines(
      2,
      sent.map((l) => (l.kind === "lookalike" ? { ...l, sinceMs: since } : l)),
    );
    await vi.waitFor(() => expect(within(card("Look-alike groups")).getByText(/^since /)).toBeTruthy());
    const facts = screen.getByText("Paused by you", { selector: "dt" }).closest(".ap-fact");
    if (!(facts instanceof HTMLElement)) throw new Error("no fact");
    expect(within(facts).getByText("1 kind")).toBeTruthy();
    expect(within(facts).getByText("Look-alike groups")).toBeTruthy();
    fireEvent.click(within(card("Look-alike groups")).getByRole("button", { name: "Resume" }));
    await vi.waitFor(() => expect(api.resumeNow).toHaveBeenCalledWith("lookalike", false));
    expect(await screen.findByText("Look-alike groups resumed")).toBeTruthy();
  });

  it("toggles a working card's pause in one place: Pause with the pause icon, then a pressed Resume with the play icon, then Pause again", async () => {
    await drawn();
    const thumbs = card("Thumbnails and embedded metadata");
    const first = (): Element | null => thumbs.querySelector(".ap-job__actions > button");
    const pause = within(thumbs).getByRole("button", { name: "Pause" });
    expect(first()).toBe(pause);
    expect(pause.getAttribute("aria-pressed")).toBe("false");
    expect(pause.querySelector("path")?.getAttribute("d")).toBe("M5.5 3.5v9M10.5 3.5v9");
    fireEvent.click(pause);
    const resumes = await within(thumbs).findByRole("button", { name: "Resume" });
    expect(first()).toBe(resumes);
    expect(resumes.getAttribute("aria-pressed")).toBe("true");
    expect(resumes.className).toBe(pause.className);
    expect(resumes.querySelector("path")?.getAttribute("d")).toBe("M5.5 3.5v9L12 8z");
    expect(resumes.getAttribute("title")).toBe("Ends your pause: this kind of work starts again");
    fireEvent.click(resumes);
    const again = await within(thumbs).findByRole("button", { name: "Pause" });
    expect(again.getAttribute("aria-pressed")).toBe("false");
    expect(within(thumbs).queryByRole("button", { name: "Resume" })).toBeNull();
  });

  it("puts the models' one pause on their heading, and Run now on a held model's card", async () => {
    const { api } = await drawn();
    const similarity = card("Image similarity");
    expect(within(similarity).getByText(/^Held: another program/)).toBeTruthy();
    expect(within(similarity).getByText(/^since /)).toBeTruthy();
    expect(within(similarity).queryByRole("button", { name: "Pause" })).toBeNull();
    expect(within(similarity).queryByRole("button", { name: "Resume" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Run models only when I say" }));
    expect(api.pauseKind).toHaveBeenCalledWith("describe");
    fireEvent.click(await screen.findByRole("button", { name: "Run models without waiting for me" }));
    expect(api.resumeKind).toHaveBeenCalledWith("describe");
    fireEvent.click(within(similarity).getByRole("button", { name: "Run now" }));
    await vi.waitFor(() => expect(api.runNow).toHaveBeenCalled());
    expect(api.resumeNow).not.toHaveBeenCalled();
    expect(await screen.findByText(/^Running the models now, until /)).toBeTruthy();
  });

  it("asks before resuming a paused kind on battery, saying the models keep their holds, and sends the override on yes", async () => {
    const { api, fake } = await drawn();
    fake.governor("battery");
    fireEvent.click(within(card("Look-alike groups")).getByRole("button", { name: "Pause" }));
    const lookalike = card("Look-alike groups");
    fireEvent.click(await within(lookalike).findByRole("button", { name: "Resume" }));
    const ask = await screen.findByRole("dialog", { name: "Resume on battery?" });
    expect(within(ask).getByText(/not only "Look-alike groups", run on battery .* still wait for/)).toBeTruthy();
    expect(api.resumeNow).not.toHaveBeenCalled();
    fireEvent.click(within(ask).getByRole("button", { name: "Resume on battery" }));
    await vi.waitFor(() => expect(api.resumeNow).toHaveBeenCalledWith("lookalike", true));
    expect(api.runNow).not.toHaveBeenCalled();
    expect(api.runNowPastHolds).not.toHaveBeenCalled();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(await screen.findByText("Resumed, past the hold: the computer is on battery")).toBeTruthy(); // the override's fact
  });

  it("asks before running a held card now on battery, and runs past the holds on yes", async () => {
    const { api, fake } = await drawn();
    fake.governor("battery");
    fireEvent.click(within(card("Image similarity")).getByRole("button", { name: "Run now" }));
    const ask = await screen.findByRole("dialog", { name: "Run now on battery?" });
    expect(within(ask).getByText(/runs the models .* on battery .* the run-now limit\./)).toBeTruthy();
    fireEvent.click(within(ask).getByRole("button", { name: "Run on battery" }));
    await vi.waitFor(() => expect(api.runNowPastHolds).toHaveBeenCalled());
    expect(api.resumeNow).not.toHaveBeenCalled();
    expect(
      await screen.findByRole("button", { name: "Running past the hold: the computer is on battery" }),
    ).toBeTruthy(); // the pill
  });

  it("names the full-screen program in the override's fact, heading and pill after Resume past it", async () => {
    const { api, fake } = await drawn();
    fake.heavy({ light: "run", heavy: "paused", heavyReason: "game", override: "", untilMs: 0 });
    fireEvent.click(within(card("Look-alike groups")).getByRole("button", { name: "Pause" }));
    fireEvent.click(await within(card("Look-alike groups")).findByRole("button", { name: "Resume" }));
    const ask = await screen.findByRole("dialog", { name: "Resume while a full-screen program is in front?" });
    fireEvent.click(within(ask).getByRole("button", { name: "Resume now" }));
    await vi.waitFor(() => expect(api.resumeNow).toHaveBeenCalledWith("lookalike", true));
    const past = "a full-screen program is in front";
    expect(await screen.findByText(`Resumed, past the hold: ${past}`)).toBeTruthy(); // the fact
    expect(screen.queryByText(/on battery too/)).toBeNull();
    expect(screen.getByRole("heading", { level: 1 }).textContent).toBe(`Running past the hold: ${past}`);
    expect(screen.getByRole("button", { name: `Running past the hold: ${past}` })).toBeTruthy(); // the pill
  });

  it.each([
    ["battery", true, "Run now, past the hold: the computer is on battery"],
    ["game", true, "Run now, past the hold: a full-screen program is in front"],
    ["gpu_busy", false, "Run now, past the hold: another program is using the graphics card"],
    ["program:blender.exe", false, "Run now, past the hold: blender.exe is running"],
    ["schedule", false, /^Run now, past the hold: outside the set hours, until /],
    ["manual", false, "Run now, past the hold: waiting for you to say"],
    ["gpu_memory", false, "Run now, past the hold: not enough GPU memory free"],
    ["", true, "Run now, past the holds"],
    ["", false, "Run now"],
  ])("names the hold %s in the override's fact while Run now runs past it", async (reason, holds, text) => {
    const { fake } = await drawn();
    const untilMs = Date.now() + 60 * 60_000;
    fake.heavy({
      light: "run",
      heavy: "run",
      heavyReason: "",
      override: "run_now",
      untilMs,
      overrideHolds: holds,
      overriddenReason: reason,
    });
    const row = document.querySelector<HTMLElement>(".queue__facts-row");
    if (!row) throw new Error("no facts");
    expect(await within(row).findByText(text)).toBeTruthy();
  });

  it("words the question apart before a full-screen program, and Cancel leaves the work as it was", async () => {
    const { api, fake } = await drawn();
    fake.heavy({ light: "run", heavy: "paused", heavyReason: "game", override: "", untilMs: 0 });
    fireEvent.click(within(card("Image similarity")).getByRole("button", { name: "Run now" }));
    const ask = await screen.findByRole("dialog", { name: "Run now while a full-screen program is in front?" });
    expect(within(ask).getByText(/The program may run slower meanwhile\./)).toBeTruthy();
    fireEvent.click(within(ask).getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(api.runNow).not.toHaveBeenCalled();
    expect(api.runNowPastHolds).not.toHaveBeenCalled();
  });
  it("says in its heading which kinds you paused while the rest is up to date", async () => {
    const { fake } = await drawn();
    fake.lines(
      3,
      sent.map((l) => ({ ...l, state: "idle", reason: l.kind === "check" ? "passed" : "" })),
    );
    fireEvent.click(within(card("Look-alike groups")).getByRole("button", { name: "Pause" }));
    await vi.waitFor(() => expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("1 kind paused by you"));
    expect(
      screen.getByText("Look-alike groups waits until you resume it. Everything else is up to date."),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: /^Look-alike groups paused · \d+ waiting$/ })).toBeTruthy(); // the pill names the one kind
  });

  it("says the four facts of the background work", async () => {
    const { fake } = await drawn();
    fake.heavy({ light: "run", heavy: "paused", heavyReason: "gpu_busy", override: "", untilMs: 0 });
    const row = document.querySelector<HTMLElement>(".queue__facts-row");
    if (!row) throw new Error("no facts");
    const fact = (label: string): HTMLElement => {
      const box = within(row).getByText(label, { selector: "dt" }).closest(".ap-fact");
      if (!(box instanceof HTMLElement)) throw new Error(`no fact ${label}`);
      return box;
    };
    await vi.waitFor(() => expect(within(fact("Models")).getByText("Held")).toBeTruthy());
    expect(within(fact("Models")).getByText(/^another program is using the graphics card, since /)).toBeTruthy();
    expect(within(fact("Light work")).getByText("Running")).toBeTruthy();
    expect(within(fact("Paused by you")).getByText("None")).toBeTruthy();
    expect(within(fact("Your override")).getByText("None")).toBeTruthy();
  });
});

describe("the descriptions' cards (board 85)", () => {
  const captioner = { kind: "describe", model: "minicpm-v-4.6", role: "captioner:image" } as const;
  const text = { kind: "describe", model: "qwen3-embedding-0.6b-q8-v1", role: "embedder:text" } as const;

  it("draws Descriptions and Descriptions for search by meaning after Tags, each with its own state", async () => {
    const { fake } = await drawn();
    fake.lines(2, [
      ...sent,
      { ...captioner, state: "waiting", reason: "server_starts", total: 9 },
      { ...text, state: "idle", lastMs: 1 },
    ]);
    const described = await screen.findByRole("region", { name: "Descriptions" });
    expect(within(described).getByText("Waiting for the model server to start")).toBeTruthy();
    expect(card("Descriptions for search by meaning")).toBeTruthy();
    const names = [...document.querySelectorAll("section.ap-job")].map((c) => c.getAttribute("aria-label"));
    expect(names.indexOf("Descriptions")).toBeLessThan(names.indexOf("Descriptions for search by meaning"));
  });

  it("says the pictures picked go first, and how many are done", async () => {
    const { fake } = await drawn();
    fake.lines(2, [
      ...sent,
      {
        ...captioner,
        state: "working",
        done: 3,
        total: 12,
        now: { code: "picked", path: "", count: 12, done: 3, model: "" },
      },
    ]);
    const described = await screen.findByRole("region", { name: "Descriptions" });
    expect(within(described).getByText("Describing the 12 pictures you picked, 3 done; then the backlog")).toBeTruthy();
  });

  it("stops the card when the model server ended by itself twice, with Start again", async () => {
    const { api, fake } = await drawn();
    fake.lines(2, [...sent, { ...captioner, state: "waiting", reason: "ended_twice", total: 9 }]);
    const described = await screen.findByRole("region", { name: "Descriptions" });
    expect(within(described).getByText("Stopped: the model server ended by itself twice")).toBeTruthy();
    fireEvent.click(within(described).getByRole("button", { name: "Start again" }));
    await vi.waitFor(() => expect(api.startServerAgain).toHaveBeenCalled());
  });
});

describe("a model's card while model work rests (board 184)", () => {
  it("says Waiting and until when, with no Run now", async () => {
    const { fake } = await drawn();
    const { formatTime } = await import("../i18n");
    const until = Date.now() + 15 * 60_000;
    fake.modelsRest(until, 30 * 60_000);
    const reason = await screen.findByText(`model work rests until ${formatTime(until)}`, { selector: ".ap-job *" });
    const card = reason.closest<HTMLElement>("section.ap-job");
    if (!card) throw new Error("no card");
    expect(within(card).getByText("Waiting")).toBeTruthy();
    expect(within(card).queryByRole("button", { name: "Run now" })).toBeNull();
  });
});
