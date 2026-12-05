// Metadata as Go sends it, for the tests of the panel (board 31).

import type { FileMetadata, MetadataField, MetadataPlace } from "../api";

/** A file that gives no place. */
export const NO_PLACE: MetadataPlace = {
  hasPosition: false,
  lat: 0,
  lon: 0,
  hasAltitude: false,
  altitudeM: 0,
  sublocation: "",
  city: "",
  state: "",
  country: "",
};

/** The Eiffel Tower, as a file with every part of a place gives it. */
export const EIFFEL: MetadataPlace = {
  hasPosition: true,
  lat: 48.858306,
  lon: 2.2945,
  hasAltitude: true,
  altitudeM: 35.2,
  sublocation: "Champ de Mars",
  city: "Paris",
  state: "Île-de-France",
  country: "France",
};

/** A field as Go sends it, with what a test gives over the zero values. */
export function field(given: Partial<MetadataField>): MetadataField {
  return {
    code: "",
    origin: "exif",
    name: "",
    text: "",
    atMs: 0,
    exposure: { seconds: 0, fNumber: 0, iso: 0, focalMm: 0 },
    lat: 0,
    lon: 0,
    ...given,
  };
}

export const TAKEN_MS = Date.UTC(2024, 8, 3, 12, 22, 5);

/** A photograph with every part, as the board draws it. */
export const photo: FileMetadata = {
  state: "found",
  parts: [
    {
      code: "camera",
      fields: [
        field({ code: "camera", name: "Model", text: "Canon EOS R6" }),
        field({ code: "taken", name: "DateTimeOriginal", text: "2024:09:03 14:22:05", atMs: TAKEN_MS }),
        field({
          code: "exposure",
          name: "ExposureTime",
          exposure: { seconds: 0.004, fNumber: 4, iso: 400, focalMm: 50 },
        }),
        field({ code: "location", name: "GPSLatitude", lat: 48.14856, lon: -17.1077 }),
      ],
    },
    { code: "rights", fields: [field({ code: "creator", origin: "xmp", name: "dc:creator", text: "M. Ilves" })] },
  ],
  keywords: ["portrait", "studio light"],
  other: [field({ name: "Orientation", text: "1" })],
  place: NO_PLACE,
  photo: false,
};
