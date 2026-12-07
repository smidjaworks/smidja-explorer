// A photo's location (board 149) over a fake API: when the part has a
// place to show, and how its values are written.

import { describe, expect, it, vi } from "vitest";
import type { FileMetadata } from "./api";
import { freshApi } from "./test/app";
import { EIFFEL, NO_PLACE, photo } from "./test/metadata";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function started() {
  const { api, fake } = await freshApi();
  const m = await import("./metadata");
  const loc = await import("./location");
  const i18n = await import("./i18n");
  return { api, fake, m, loc, i18n };
}

describe("the place shown", () => {
  it("is the place of a photo, and nothing for a drawing, a file without a place or another file", async () => {
    const { fake, m, loc } = await started();
    const shows = async (id: number, data: FileMetadata): Promise<boolean> => {
      fake.metadata.set(id, data);
      m.read(id);
      await vi.waitFor(() => expect(m.shown.value?.file).toBe(id));
      return loc.placeOf(id) !== null;
    };
    expect(await shows(1, { ...photo, place: EIFFEL, photo: true })).toBe(true);
    expect(loc.placeOf(2)).toBeNull();
    expect(await shows(2, { ...photo, place: EIFFEL, photo: false })).toBe(false);
    expect(await shows(3, { ...photo, photo: true })).toBe(false);
    expect(await shows(4, { ...photo, place: { ...NO_PLACE, city: "Paris" }, photo: true })).toBe(true);
    expect(await shows(5, { ...photo, state: "not_read", place: EIFFEL, photo: true })).toBe(false);
  });
});

describe("its text", () => {
  it("lists the names as written, then the position and the altitude, only those given", async () => {
    const { loc } = await started();
    expect(loc.rows(EIFFEL)).toEqual([
      { label: "Place", value: "Champ de Mars" },
      { label: "City", value: "Paris" },
      { label: "State or province", value: "Île-de-France" },
      { label: "Country", value: "France" },
      { label: "Coordinates", value: "48.8583° N, 2.2945° E" },
      { label: "Altitude", value: "35 m" },
    ]);
    const bare = { ...NO_PLACE, hasPosition: true, lat: -33.85686, lon: 151.2151 };
    expect(loc.rows(bare)).toEqual([{ label: "Coordinates", value: "33.8569° S, 151.2151° E" }]);
    expect(loc.rows({ ...NO_PLACE, country: "France" })).toEqual([{ label: "Country", value: "France" }]);
  });

  it("writes an altitude in whole metres, below sea level in words", async () => {
    const { loc, i18n } = await started();
    expect(loc.altitudeText({ ...EIFFEL, altitudeM: -430.4 })).toBe("430 m below sea level");
    expect(loc.altitudeText({ ...EIFFEL, altitudeM: 0.2 })).toBe("0 m");
    expect(loc.altitudeText({ ...EIFFEL, altitudeM: 2469 })).toBe(`${i18n.formatNumber(2469)} m`);
    expect(loc.altitudeText({ ...EIFFEL, hasAltitude: false })).toBe("");
  });

  it("says the folded part in one line: the nearest name and the country, or the position", async () => {
    const { loc } = await started();
    expect(loc.summary(EIFFEL)).toBe("Paris, France");
    expect(loc.summary({ ...EIFFEL, city: "" })).toBe("Champ de Mars, France");
    expect(loc.summary({ ...EIFFEL, city: "", sublocation: "", state: "" })).toBe("France");
    expect(loc.summary({ ...EIFFEL, country: "" })).toBe("Paris");
    expect(loc.summary({ ...NO_PLACE, hasPosition: true, lat: 48.858306, lon: 2.2945 })).toBe("48.8583° N, 2.2945° E");
  });

  it("copies the position as plain degrees, whatever the language, and nothing without one", async () => {
    const { api, loc, i18n } = await started();
    i18n.setLanguage("cs");
    expect(loc.positionText(EIFFEL)).toBe("48,8583° s. š., 2,2945° v. d.");
    loc.copyPosition(EIFFEL);
    expect(api.copyText).toHaveBeenCalledWith("48.85831, 2.29450");
    loc.copyPosition({ ...EIFFEL, hasPosition: false });
    expect(api.copyText).toHaveBeenCalledTimes(1);
    i18n.setLanguage("en");
  });
});
