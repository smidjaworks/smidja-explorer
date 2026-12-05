// A photo's location (ADR 0067, board 149): the place the metadata of the
// file shown gives, for a picture that is a photo. The names are shown as
// the file has them, the position in degrees with its side, the altitude in
// metres. Nothing is looked up and nothing is sent: no map, no name found
// for a position. The data comes with the metadata (metadata.ts).

import type * as api from "./api";
import { formatNumber, t } from "./i18n";
import * as meta from "./metadata";

/** The places copied keep this many decimals: about a metre. */
const COPIED_PLACES = 5;

/** The place the part shows for the file: its metadata read, the picture a photo, a place in it; else null. */
export function placeOf(id: number): api.MetadataPlace | null {
  const now = meta.shown.value;
  if (now?.file !== id || now.data.state !== "found" || !now.data.photo || !meta.hasPlace(now.data)) return null;
  return now.data.place;
}

/** The position in words, "48.8583° N, 2.2945° E"; "" without one. */
export const positionText = (place: api.MetadataPlace): string =>
  place.hasPosition ? meta.positionText(place.lat, place.lon) : "";

/** The altitude in whole metres, "35 m" or "430 m below sea level"; "" without one. */
export function altitudeText(place: api.MetadataPlace): string {
  if (!place.hasAltitude) return "";
  const metres = Math.round(place.altitudeM);
  if (metres < 0) return t("location.altitude.below", { metres: formatNumber(-metres) });
  return t("location.altitude.above", { metres: formatNumber(metres) });
}

/** The position as other programs take it, plain degrees with a point: "48.85831, 2.29450". */
export const copiedText = (place: api.MetadataPlace): string =>
  `${place.lat.toFixed(COPIED_PLACES)}, ${place.lon.toFixed(COPIED_PLACES)}`;

/** Copy coordinates: the position of the place on the clipboard. */
export function copyPosition(place: api.MetadataPlace): void {
  if (place.hasPosition) meta.copy(copiedText(place));
}

/** A row of the part: what it is and its value. */
export interface PlaceRow {
  label: string;
  value: string;
}

/** The rows of the part, those the file gives: the names from the nearest out, the position, the altitude. */
export function rows(place: api.MetadataPlace): PlaceRow[] {
  const all: PlaceRow[] = [
    { label: t("location.sublocation"), value: place.sublocation },
    { label: t("location.city"), value: place.city },
    { label: t("location.state"), value: place.state },
    { label: t("location.country"), value: place.country },
    { label: t("location.position"), value: positionText(place) },
    { label: t("location.altitude"), value: altitudeText(place) },
  ];
  return all.filter((r) => r.value !== "");
}

/** The folded part on one line: the nearest name and the country, or the position. */
export function summary(place: api.MetadataPlace): string {
  const near = [place.city, place.sublocation, place.state].find((n) => n !== "") ?? "";
  if (near !== "" && place.country !== "") return t("location.summary.both", { place: near, country: place.country });
  if (near !== "" || place.country !== "") return near || place.country;
  return positionText(place);
}
