// The subtitles of a film in the viewer (board 258): the choice in the bar,
// the language kept for the next film, C, the words over the picture, and the
// panel's Files in this group.

import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { GroupFile, GroupRole } from "../api";
import { freshApi } from "../test/app";
import { layoutEachTest } from "../test/layout";
import { videoEachTest, videoShown } from "../test/video";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const part = (id: number, name: string, role: GroupRole, label = ""): GroupFile => ({
  id,
  name,
  kind: role === "lead" ? "video" : "other",
  size: 2048,
  role,
  label,
});
const film = [
  part(260, "film.mp4", "lead"),
  part(259, "film.en.srt", "subtitle", "en"),
  part(258, "film.cs.srt", "subtitle", "cs"),
];

/** The viewer drawn on the film 260 with these files in its group. */
async function opened(files: GroupFile[] = film, settings: Record<string, unknown> = {}) {
  const { api, fake } = await freshApi();
  fake.videos.set(260, { ms: 84_000, undrawn: "" });
  fake.fileGroups.groups = files.length > 1 ? [{ lead: 260, files }] : [];
  const boot = await import("../boot");
  const info = await api.boot();
  boot.info.value = { ...info, settings: { ...info.settings, ...settings } } as typeof info;
  const s = await import("../state");
  const v = await import("../viewer");
  const subtitles = await import("../subtitles");
  const { Viewer } = await import("./Viewer");
  const { Notice } = await import("./Notice");
  await s.openDir(5);
  v.open(260);
  render(
    <>
      <Viewer />
      <Notice />
    </>,
  );
  await screen.findByText("film_260.mp4", { selector: ".viewer__name" });
  if (files.length > 1) await screen.findByRole("region", { name: /^Files in this group/ });
  fireEvent.loadedMetadata(videoShown());
  return { api, v, subtitles };
}

const track = (): HTMLTrackElement | null => document.querySelector("track");
const key = (name: string): boolean => fireEvent.keyDown(document.body, { key: name });

describe("the subtitles of a film", () => {
  layoutEachTest();
  videoEachTest();

  it("start in the app's language, and another chosen is kept", async () => {
    const { api } = await opened();
    expect(track()?.getAttribute("src")).toBe("/subtitle/259?lang=en");
    fireEvent.click(screen.getByRole("button", { name: /^Subtitles/ }));
    const menu = await screen.findByRole("menu");
    expect(
      within(menu)
        .getAllByRole("menuitemradio")
        .map((x) => x.textContent),
    ).toEqual(["Off", "English", "Czech"]);
    fireEvent.click(within(menu).getByText("Czech"));
    expect(track()?.getAttribute("src")).toBe("/subtitle/258?lang=en");
    await waitFor(() =>
      expect(api.saveSettings).toHaveBeenCalledWith(
        expect.objectContaining({ subtitleLanguage: "cs", subtitlesOff: false }),
      ),
    );
  });

  it("start in the language chosen last, and not at all after Off or in no language known", async () => {
    await opened(film, { subtitleLanguage: "cs" });
    expect(track()?.getAttribute("src")).toContain("/subtitle/258");
    document.body.replaceChildren();
    await opened(film, { subtitleLanguage: "cs", subtitlesOff: true });
    expect(track()).toBeNull();
    document.body.replaceChildren();
    await opened(film, { subtitleLanguage: "de" });
    expect(track()).toBeNull();
  });

  it("go off and on again with C", async () => {
    await opened();
    key("c");
    expect(track()).toBeNull();
    key("c");
    expect(track()?.getAttribute("src")).toContain("/subtitle/259");
  });

  it("are called by the file's name where it says no language", async () => {
    const { subtitles } = await opened([part(260, "film.mp4", "lead"), part(259, "film.srt", "subtitle")]);
    expect(subtitles.list.value.map((s) => s.label)).toEqual(["film.srt"]);
    expect(track()).toBeNull();
    key("c");
    expect(track()).not.toBeNull();
  });

  it("have no button without any", async () => {
    await opened([part(260, "film.mp4", "lead"), part(259, "film.mp4.xmp", "sidecar")]);
    expect(screen.queryByRole("button", { name: /^Subtitles/ })).toBeNull();
  });

  it("show their words over the picture, and say when they cannot be read", async () => {
    const { subtitles } = await opened();
    act(() => void (subtitles.words.value = ["The boats come in."]));
    expect(screen.getByText("The boats come in.").closest(".viewer__words")).not.toBeNull();
    const at = track();
    if (!at) throw new Error("no track");
    fireEvent.error(at);
    expect(await screen.findByText('The subtitles "English" cannot be read')).toBeTruthy();
    expect(track()).toBeNull();
    expect(videoShown()).toBeTruthy(); // the film itself goes on
  });
});

describe("the words", () => {
  layoutEachTest();
  videoEachTest();

  it("follow the track, and go with it", async () => {
    // jsdom has no text tracks: the element is given one, as the web engine does.
    const tracks = new WeakMap<Element, EventTarget & { mode: string; activeCues: unknown[] }>();
    class Cue {
      constructor(readonly text: string) {}
      getCueAsHTML(): DocumentFragment {
        return document.createRange().createContextualFragment(this.text);
      }
    }
    vi.stubGlobal("VTTCue", Cue);
    Object.defineProperty(HTMLTrackElement.prototype, "track", {
      configurable: true,
      get(this: Element) {
        const now = tracks.get(this) ?? Object.assign(new EventTarget(), { mode: "disabled", activeCues: [] });
        tracks.set(this, now);
        return now;
      },
    });
    try {
      await opened();
      const el = track();
      const now = el && tracks.get(el);
      if (!now) throw new Error("no track");
      expect(now.mode).toBe("hidden");
      now.activeCues = [new Cue("<i>Hello</i> &amp; you")];
      act(() => void now.dispatchEvent(new Event("cuechange")));
      expect(document.querySelector(".viewer__words")?.textContent).toBe("Hello & you");
      key("c");
      await waitFor(() => expect(document.querySelector(".viewer__words")?.textContent ?? "").toBe(""));
    } finally {
      vi.unstubAllGlobals();
      Reflect.deleteProperty(HTMLTrackElement.prototype, "track");
    }
  });
});

describe("the names of languages", () => {
  it("come from a country's letters too", async () => {
    const { languageOf, partName } = await import("../grouptext");
    expect(["cz", "eng", "pob.forced", "sdh", "commentary"].map(languageOf)).toEqual(["cs", "en", "pt-br", "", ""]);
    expect(partName("cz.forced")).toBe("Czech forced");
  });
});

describe("Files in this group", () => {
  layoutEachTest();
  videoEachTest();

  it("lists them with what each is, opens one, and Ungroup takes them apart", async () => {
    const { api } = await opened();
    const region = within(screen.getByRole("region", { name: /^Files in this group/ }));
    expect(region.getByText("English")).toBeTruthy();
    fireEvent.click(region.getByText("film.cs.srt"));
    await waitFor(() => expect(api.openExternal).toHaveBeenCalledWith(258));
    fireEvent.click(region.getByRole("button", { name: "Ungroup" }));
    await waitFor(() => expect(api.ungroupFiles).toHaveBeenCalledWith([260]));
  });
});
